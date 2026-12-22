// Package outbox entrega ao broker as mudanças gravadas na tabela outbox.
//
// Garantia: "pelo menos uma vez". Se o worker cair entre publicar e marcar a
// linha como enviada, a mensagem é publicada de novo. Por isso cada mensagem
// leva o id da linha (message_id) e o consumidor precisa ser idempotente (I3).
package outbox

import (
	"context"
	"fmt"
	"log/slog"
	// Falso positivo: o rand só espalha (jitter) as esperas de retry; não gera token,
	// chave nem nada que um atacante ganhe ao prever.
	"math/rand/v2" // nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Mensagem é o que sai do outbox rumo ao broker.
type Mensagem struct {
	ID      int64  // id da linha do outbox, usado como message_id
	Tipo    string // vira a routing key
	Payload []byte // JSON
}

// Publicador entrega uma mensagem e só retorna nil depois que o broker
// CONFIRMOU que a guardou.
type Publicador interface {
	Publicar(ctx context.Context, m Mensagem) error
}

type Config struct {
	Lote          int           // quantas linhas por rodada
	MaxTentativas int           // depois disso, desiste e registra
	Intervalo     time.Duration // espera entre rodadas sem trabalho
}

func (c Config) comPadroes() Config {
	if c.Lote <= 0 {
		c.Lote = 10
	}
	if c.MaxTentativas <= 0 {
		c.MaxTentativas = 8
	}
	if c.Intervalo <= 0 {
		c.Intervalo = time.Second
	}
	return c
}

type Worker struct {
	db  *pgxpool.Pool
	pub Publicador
	cfg Config
}

func NovoWorker(db *pgxpool.Pool, pub Publicador, cfg Config) *Worker {
	return &Worker{db: db, pub: pub, cfg: cfg.comPadroes()}
}

// Espera calcula quanto aguardar antes da próxima tentativa: dobra a cada
// falha (2s, 4s, 8s...), com teto de 5 minutos. variacao vai de -1 a 1 e
// aplica até 20% para mais ou para menos (jitter), para vários workers não
// tentarem todos no mesmo instante.
func Espera(tentativa int, variacao float64) time.Duration {
	const (
		base = 2 * time.Second
		teto = 5 * time.Minute
	)
	d := base
	for i := 1; i < tentativa && d < teto; i++ {
		d *= 2
	}
	if d > teto {
		d = teto
	}
	return time.Duration(float64(d) * (1 + 0.2*variacao))
}

// ProcessarLote pega até Lote linhas prontas, publica cada uma e registra o
// resultado, tudo numa transação. Devolve quantas foram ENVIADAS.
//
// FOR UPDATE SKIP LOCKED: o worker trava as linhas que leu, e outro worker
// pula as travadas em vez de esperar. Assim dois workers nunca pegam a mesma.
func (w *Worker) ProcessarLote(ctx context.Context) (enviadas int, err error) {
	tx, err := w.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx,
		`SELECT id, tipo, payload::text, tentativas
		   FROM outbox
		  WHERE enviado_em IS NULL
		    AND desistiu_em IS NULL
		    AND proxima_tentativa_em <= now()
		  ORDER BY id
		  LIMIT $1
		  FOR UPDATE SKIP LOCKED`, w.cfg.Lote)
	if err != nil {
		return 0, fmt.Errorf("ler outbox: %w", err)
	}
	type linha struct {
		m          Mensagem
		tentativas int
	}
	var lote []linha
	for rows.Next() {
		var l linha
		var payload string
		if err := rows.Scan(&l.m.ID, &l.m.Tipo, &payload, &l.tentativas); err != nil {
			rows.Close()
			return 0, err
		}
		l.m.Payload = []byte(payload)
		lote = append(lote, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	for _, l := range lote {
		if perr := w.pub.Publicar(ctx, l.m); perr != nil {
			if err := w.registrarFalha(ctx, tx, l.m.ID, l.tentativas+1, perr); err != nil {
				return enviadas, err
			}
			continue
		}
		// Só marcamos como enviada DEPOIS da confirmação do broker (I2).
		if _, err := tx.Exec(ctx,
			`UPDATE outbox SET enviado_em = now(), ultimo_erro = NULL WHERE id = $1`, l.m.ID); err != nil {
			return enviadas, fmt.Errorf("marcar enviada: %w", err)
		}
		enviadas++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return enviadas, nil
}

// registrarFalha agenda a próxima tentativa com espera, ou desiste ao atingir
// MaxTentativas. A linha desistida fica no banco, com o último erro, para
// investigação e alerta (é a nossa "fila de mensagens mortas").
func (w *Worker) registrarFalha(ctx context.Context, tx pgx.Tx, id int64, tentativas int, causa error) error {
	espera := Espera(tentativas, rand.Float64()*2-1)
	_, err := tx.Exec(ctx,
		`UPDATE outbox
		    SET tentativas = $2::int,
		        ultimo_erro = $3,
		        proxima_tentativa_em = now() + make_interval(secs => $4::float8),
		        desistiu_em = CASE WHEN $2::int >= $5::int THEN now() END
		  WHERE id = $1`,
		id, tentativas, causa.Error(), espera.Seconds(), w.cfg.MaxTentativas)
	if err != nil {
		return fmt.Errorf("registrar falha: %w", err)
	}
	if tentativas >= w.cfg.MaxTentativas {
		slog.Error("outbox: desistindo da mensagem", "id", id, "tentativas", tentativas, "erro", causa)
	} else {
		slog.Warn("outbox: falha ao publicar, vai tentar de novo", "id", id, "tentativas", tentativas, "espera", espera, "erro", causa)
	}
	return nil
}

// Executar roda ProcessarLote em laço até o contexto terminar.
func (w *Worker) Executar(ctx context.Context) error {
	for {
		n, err := w.ProcessarLote(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Error("falha ao processar lote do outbox", "erro", err)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil && n >= w.cfg.Lote {
			continue // lote cheio: provavelmente há mais trabalho
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.cfg.Intervalo):
		}
	}
}
