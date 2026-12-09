// Package estoque contém as regras do hub: reservar saldo sem passar do
// disponível (I1), registrar tudo no ledger (I2) e tratar repetição (I3).
package estoque

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Erros de negócio. Em Go, erros são valores; quem chama compara com errors.Is.
var (
	ErrSemSaldo           = errors.New("saldo insuficiente")
	ErrQuantidadeInvalida = errors.New("quantidade deve ser maior que zero")
)

type Servico struct {
	db *pgxpool.Pool // pool de conexões com o PostgreSQL
}

func NovoServico(db *pgxpool.Pool) *Servico {
	return &Servico{db: db}
}

type PedidoReserva struct {
	EventoID   string // chave de idempotência (I3)
	ProdutoID  int64
	Quantidade int64
	Canal      string
}

// Reservar tenta reservar Quantidade do produto, tudo numa única transação.
// Repetir o mesmo EventoID devolve o mesmo desfecho, sem duplicar o efeito (I3).
func (s *Servico) Reservar(ctx context.Context, p PedidoReserva) (reservaID int64, err error) {
	if p.Quantidade <= 0 {
		return 0, ErrQuantidadeInvalida
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	// Se sairmos antes do Commit, desfaz tudo. Depois do Commit, não faz nada.
	defer tx.Rollback(ctx)

	// 1. Idempotência (I3). Tentamos registrar o evento; se já existe, 0 linhas.
	//    Se dois pedidos com o mesmo evento chegarem juntos, o segundo ESPERA o
	//    primeiro terminar (por causa do PRIMARY KEY) e então vê o resultado dele.
	tag, err := tx.Exec(ctx,
		`INSERT INTO evento_processado (evento_id, resultado)
		 VALUES ($1, '{"status":"em_andamento"}')
		 ON CONFLICT (evento_id) DO NOTHING`, p.EventoID)
	if err != nil {
		return 0, fmt.Errorf("registrar evento: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return desfechoAnterior(ctx, tx, p.EventoID)
	}

	// 2. Decisão atômica do saldo (I1): confere e desconta numa única instrução.
	//    RETURNING devolve o saldo já descontado; ele vai no aviso aos canais.
	var disponivel int64
	err = tx.QueryRow(ctx,
		`UPDATE saldo
		    SET disponivel = disponivel - $1, reservado = reservado + $1
		  WHERE produto_id = $2 AND disponivel >= $1
		  RETURNING disponivel`, p.Quantidade, p.ProdutoID).Scan(&disponivel)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("descontar saldo: %w", err)
	}
	if errors.Is(err, pgx.ErrNoRows) { // nenhuma linha atualizada = sem saldo
		// Sem saldo é um RESULTADO de negócio, não uma falha: grava a recusa e
		// confirma a transação, para uma repetição receber a mesma resposta.
		if _, err := tx.Exec(ctx,
			`UPDATE evento_processado SET resultado = '{"status":"recusada"}'
			  WHERE evento_id = $1`, p.EventoID); err != nil {
			return 0, fmt.Errorf("gravar recusa: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return 0, err
		}
		return 0, ErrSemSaldo
	}

	// 3. A reserva em si.
	err = tx.QueryRow(ctx,
		`INSERT INTO reserva (produto_id, quantidade, canal)
		 VALUES ($1, $2, $3) RETURNING id`,
		p.ProdutoID, p.Quantidade, p.Canal).Scan(&reservaID)
	if err != nil {
		return 0, fmt.Errorf("criar reserva: %w", err)
	}

	// 4. Ledger (histórico, I2) e outbox (aviso aos canais), na MESMA transação.
	//    O id do ledger é a "versão" do saldo: para o mesmo produto, a trava da
	//    linha em saldo faz os ids crescerem na ordem em que as reservas confirmam.
	var versao int64
	if err := tx.QueryRow(ctx,
		`INSERT INTO ledger (produto_id, tipo, quantidade, evento_id)
		 VALUES ($1, 'reserva', $2, $3) RETURNING id`,
		p.ProdutoID, p.Quantidade, p.EventoID).Scan(&versao); err != nil {
		return 0, fmt.Errorf("gravar ledger: %w", err)
	}

	// O aviso leva o saldo ABSOLUTO e a versão, e não "diminua N". Assim o canal
	// pode ignorar repetidas e fora de ordem sem estragar o estado.
	payload, err := json.Marshal(map[string]int64{
		"produto_id": p.ProdutoID,
		"reserva_id": reservaID,
		"disponivel": disponivel,
		"versao":     versao,
	})
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO outbox (tipo, payload) VALUES ('saldo_alterado', $1::jsonb)`,
		string(payload)); err != nil {
		return 0, fmt.Errorf("gravar outbox: %w", err)
	}

	// 5. Resultado final do evento e confirmação.
	if _, err := tx.Exec(ctx,
		`UPDATE evento_processado
		    SET resultado = jsonb_build_object('status','aceita','reserva_id',$2::bigint)
		  WHERE evento_id = $1`, p.EventoID, reservaID); err != nil {
		return 0, fmt.Errorf("gravar resultado: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return reservaID, nil
}

// desfechoAnterior lê o resultado de um evento já processado e o repete.
func desfechoAnterior(ctx context.Context, tx pgx.Tx, eventoID string) (int64, error) {
	var status string
	var reservaID int64
	err := tx.QueryRow(ctx,
		`SELECT resultado->>'status', COALESCE((resultado->>'reserva_id')::bigint, 0)
		   FROM evento_processado WHERE evento_id = $1`, eventoID).Scan(&status, &reservaID)
	if err != nil {
		return 0, fmt.Errorf("ler desfecho anterior: %w", err)
	}
	if status == "recusada" {
		return 0, ErrSemSaldo
	}
	return reservaID, nil
}
