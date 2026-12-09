package estoque_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ViniciusBrobowski/devops-bob/internal/estoque"
)

// Teste de integração: precisa de um PostgreSQL com a migração já aplicada.
// Sem DATABASE_URL, o teste é pulado (não falha o CI).
func novoServico(t *testing.T, saldoInicial int64) (*estoque.Servico, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL não definida; pulando teste de integração")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	// TRUNCATE não dispara o trigger de imutabilidade do ledger (que é por linha).
	if _, err := pool.Exec(ctx, `TRUNCATE ledger, reserva, outbox, evento_processado, saldo, produto RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO produto (sku) VALUES ('CAMISA-P')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO saldo (produto_id, disponivel) VALUES (1, $1)`, saldoInicial); err != nil {
		t.Fatal(err)
	}
	return estoque.NovoServico(pool), pool
}

func contar(t *testing.T, pool *pgxpool.Pool, tabela string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM "+tabela).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func disponivel(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	var n int64
	if err := pool.QueryRow(context.Background(), `SELECT disponivel FROM saldo WHERE produto_id = 1`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestReservar_Sucesso(t *testing.T) {
	svc, pool := novoServico(t, 5)
	id, err := svc.Reservar(context.Background(), estoque.PedidoReserva{EventoID: "e1", ProdutoID: 1, Quantidade: 2, Canal: "canal-a"})
	if err != nil || id == 0 {
		t.Fatalf("esperava reserva criada; id=%d err=%v", id, err)
	}
	if got := disponivel(t, pool); got != 3 {
		t.Errorf("disponivel = %d; esperava 3", got)
	}
	for _, tabela := range []string{"reserva", "ledger", "outbox", "evento_processado"} {
		if n := contar(t, pool, tabela); n != 1 {
			t.Errorf("%s tem %d linhas; esperava 1", tabela, n)
		}
	}
}

func TestReservar_SemSaldo_GravaARecusa(t *testing.T) {
	svc, pool := novoServico(t, 1)
	_, err := svc.Reservar(context.Background(), estoque.PedidoReserva{EventoID: "e1", ProdutoID: 1, Quantidade: 2, Canal: "canal-a"})
	if !errors.Is(err, estoque.ErrSemSaldo) {
		t.Fatalf("esperava ErrSemSaldo; err=%v", err)
	}
	if got := disponivel(t, pool); got != 1 {
		t.Errorf("saldo mudou: %d", got)
	}
	if n := contar(t, pool, "evento_processado"); n != 1 {
		t.Errorf("a recusa deveria ficar gravada; evento_processado=%d", n)
	}
	if n := contar(t, pool, "ledger"); n != 0 {
		t.Errorf("recusa não deve ir ao ledger; ledger=%d", n)
	}
}

func TestReservar_EventoRepetido_NaoDuplica(t *testing.T) {
	svc, pool := novoServico(t, 5)
	ped := estoque.PedidoReserva{EventoID: "e1", ProdutoID: 1, Quantidade: 2, Canal: "canal-a"}
	id1, err1 := svc.Reservar(context.Background(), ped)
	id2, err2 := svc.Reservar(context.Background(), ped)
	if err1 != nil || err2 != nil || id1 != id2 {
		t.Fatalf("esperava o mesmo desfecho; %d/%v e %d/%v", id1, err1, id2, err2)
	}
	if got := disponivel(t, pool); got != 3 {
		t.Errorf("repetição descontou de novo: disponivel=%d", got)
	}
	if n := contar(t, pool, "ledger"); n != 1 {
		t.Errorf("ledger=%d; esperava 1", n)
	}
}

func TestReservar_RecusaRepetida_ContinuaRecusada(t *testing.T) {
	svc, _ := novoServico(t, 1)
	ped := estoque.PedidoReserva{EventoID: "e1", ProdutoID: 1, Quantidade: 2, Canal: "canal-a"}
	_, err1 := svc.Reservar(context.Background(), ped)
	_, err2 := svc.Reservar(context.Background(), ped)
	if !errors.Is(err1, estoque.ErrSemSaldo) || !errors.Is(err2, estoque.ErrSemSaldo) {
		t.Fatalf("esperava ErrSemSaldo nas duas; %v e %v", err1, err2)
	}
}

// Teste obrigatório do projeto (CLAUDE.md, seção 4): vender o último item em
// paralelo. Não pode ser removido nem enfraquecido para o pipeline passar.
func TestReservar_UltimoItemEmParalelo(t *testing.T) {
	const tentativas = 50
	svc, pool := novoServico(t, 1)

	var wg sync.WaitGroup
	resultados := make(chan error, tentativas)
	for i := 0; i < tentativas; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := svc.Reservar(context.Background(), estoque.PedidoReserva{
				EventoID: fmt.Sprintf("e%d", i), ProdutoID: 1, Quantidade: 1, Canal: "canal-a",
			})
			resultados <- err
		}(i)
	}
	wg.Wait()
	close(resultados)

	ok, recusadas := 0, 0
	for err := range resultados {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, estoque.ErrSemSaldo):
			recusadas++
		default:
			t.Errorf("erro inesperado: %v", err)
		}
	}
	if ok != 1 || recusadas != tentativas-1 {
		t.Errorf("ok=%d recusadas=%d; esperava 1 e %d", ok, recusadas, tentativas-1)
	}
	if got := disponivel(t, pool); got != 0 {
		t.Errorf("disponivel = %d; esperava 0 (I1)", got)
	}
	if n := contar(t, pool, "reserva"); n != 1 {
		t.Errorf("reservas = %d; esperava 1", n)
	}
}

// O aviso aos canais leva o saldo absoluto e a versão (id do ledger).
func TestReservar_AvisoLevaSaldoAbsolutoEVersao(t *testing.T) {
	svc, pool := novoServico(t, 5)
	for i := 1; i <= 3; i++ {
		_, err := svc.Reservar(context.Background(), estoque.PedidoReserva{
			EventoID: fmt.Sprintf("e%d", i), ProdutoID: 1, Quantidade: 1, Canal: "canal-a",
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	rows, err := pool.Query(context.Background(),
		`SELECT (payload->>'disponivel')::bigint, (payload->>'versao')::bigint
		   FROM outbox ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	esperado := []int64{4, 3, 2} // saldo depois de cada reserva
	var ultimaVersao int64
	i := 0
	for rows.Next() {
		var disp, versao int64
		if err := rows.Scan(&disp, &versao); err != nil {
			t.Fatal(err)
		}
		if disp != esperado[i] {
			t.Errorf("aviso %d: disponivel = %d; esperava %d", i, disp, esperado[i])
		}
		if versao <= ultimaVersao {
			t.Errorf("aviso %d: versao %d não é maior que a anterior (%d)", i, versao, ultimaVersao)
		}
		ultimaVersao = versao
		i++
	}
	if i != 3 {
		t.Fatalf("avisos = %d; esperava 3", i)
	}
}

// Em paralelo, ordenando os avisos pela versão, o saldo tem de descer sem
// pular nem repetir: a ordem das versões é a ordem em que as reservas confirmaram.
// É isso que permite ao canal usar "aplica só se a versão for maior".
func TestReservar_VersaoSegueAOrdemDoSaldoEmParalelo(t *testing.T) {
	const total = 30
	svc, pool := novoServico(t, total)

	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := svc.Reservar(context.Background(), estoque.PedidoReserva{
				EventoID: fmt.Sprintf("p%d", i), ProdutoID: 1, Quantidade: 1, Canal: "canal-a",
			}); err != nil {
				t.Errorf("reserva %d: %v", i, err)
			}
		}(i)
	}
	wg.Wait()

	rows, err := pool.Query(context.Background(),
		`SELECT (payload->>'disponivel')::bigint
		   FROM outbox ORDER BY (payload->>'versao')::bigint`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	esperado := int64(total - 1)
	n := 0
	for rows.Next() {
		var disp int64
		if err := rows.Scan(&disp); err != nil {
			t.Fatal(err)
		}
		if disp != esperado {
			t.Fatalf("na posição %d (por versão) disponivel = %d; esperava %d", n, disp, esperado)
		}
		esperado--
		n++
	}
	if n != total {
		t.Errorf("avisos = %d; esperava %d", n, total)
	}
}
