package outbox_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ViniciusBrobowski/devops-bob/internal/outbox"
)

// Testes de integração: precisam de PostgreSQL (DATABASE_URL, com as migrações
// aplicadas) e, quando usam o broker, de RabbitMQ (RABBITMQ_URL).
// Rode com "go test -p 1": os pacotes dividem o mesmo banco e limpam tabelas.

func bancoLimpo(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL não definida; pulando teste de integração")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(context.Background(), `TRUNCATE outbox RESTART IDENTITY`); err != nil {
		t.Fatal(err)
	}
	return pool
}

func urlRabbit(t *testing.T) string {
	t.Helper()
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		t.Skip("RABBITMQ_URL não definida; pulando teste com broker")
	}
	return url
}

func inserir(t *testing.T, pool *pgxpool.Pool, tipo string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if _, err := pool.Exec(context.Background(),
			`INSERT INTO outbox (tipo, payload) VALUES ($1, $2::jsonb)`, tipo, fmt.Sprintf(`{"n":%d}`, i)); err != nil {
			t.Fatal(err)
		}
	}
}

// fila cria uma fila temporária ligada à exchange e devolve o canal de mensagens.
// Faz o papel de um "canal" consumidor.
func fila(t *testing.T, url, chave string) <-chan amqp.Delivery {
	t.Helper()
	conn, err := amqp.Dial(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	// A exchange já foi declarada pelo publicador (NovoRabbit).
	q, err := ch.QueueDeclare("", false, true, true, false, nil) // nome gerado, exclusiva, some ao fechar
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(q.Name, chave, outbox.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	msgs, err := ch.Consume(q.Name, "", true, true, false, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	return msgs
}

func receber(t *testing.T, msgs <-chan amqp.Delivery, n int) []amqp.Delivery {
	t.Helper()
	var got []amqp.Delivery
	limite := time.After(10 * time.Second)
	for len(got) < n {
		select {
		case m := <-msgs:
			got = append(got, m)
		case <-limite:
			t.Fatalf("recebi %d de %d mensagens antes do tempo", len(got), n)
		}
	}
	return got
}

func contarEnviadas(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM outbox WHERE enviado_em IS NOT NULL`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestWorker_PublicaNoRabbitEMarcaEnviada(t *testing.T) {
	pool, url := bancoLimpo(t), urlRabbit(t)
	pub, err := outbox.NovoRabbit(url)
	if err != nil {
		t.Fatal(err)
	}
	defer pub.Fechar()
	msgs := fila(t, url, "saldo_alterado")
	inserir(t, pool, "saldo_alterado", 3)

	n, err := outbox.NovoWorker(pool, pub, outbox.Config{}).ProcessarLote(context.Background())
	if err != nil || n != 3 {
		t.Fatalf("enviadas=%d err=%v; esperava 3", n, err)
	}
	ids := map[string]bool{}
	for _, m := range receber(t, msgs, 3) {
		ids[m.MessageId] = true
	}
	for _, esperado := range []string{"1", "2", "3"} {
		if !ids[esperado] {
			t.Errorf("faltou a mensagem com message_id=%s (recebi %v)", esperado, ids)
		}
	}
	if got := contarEnviadas(t, pool); got != 3 {
		t.Errorf("enviadas no banco = %d; esperava 3", got)
	}
}

// Sem fila ligada, o broker confirma mas ninguém recebe. Com mandatory, o worker
// percebe e NÃO marca como enviada (I2).
func TestWorker_SemDestino_NaoMarcaEnviada(t *testing.T) {
	pool, url := bancoLimpo(t), urlRabbit(t)
	pub, err := outbox.NovoRabbit(url)
	if err != nil {
		t.Fatal(err)
	}
	defer pub.Fechar()
	inserir(t, pool, "tipo_sem_fila", 1)
	w := outbox.NovoWorker(pool, pub, outbox.Config{})

	n, err := w.ProcessarLote(context.Background())
	if err != nil || n != 0 {
		t.Fatalf("enviadas=%d err=%v; esperava 0", n, err)
	}
	var tentativas int
	var erro *string
	var futura bool
	err = pool.QueryRow(context.Background(),
		`SELECT tentativas, ultimo_erro, proxima_tentativa_em > now() FROM outbox WHERE id = 1`).Scan(&tentativas, &erro, &futura)
	if err != nil {
		t.Fatal(err)
	}
	if tentativas != 1 || erro == nil || !futura {
		t.Errorf("tentativas=%d erro=%v proxima_no_futuro=%v", tentativas, erro, futura)
	}
	// Ainda dentro da espera: a próxima rodada não deve tentar de novo.
	if n, _ := w.ProcessarLote(context.Background()); n != 0 {
		t.Errorf("tentou de novo antes da espera")
	}
	pool.QueryRow(context.Background(), `SELECT tentativas FROM outbox WHERE id = 1`).Scan(&tentativas)
	if tentativas != 1 {
		t.Errorf("tentativas = %d; esperava continuar 1 durante a espera", tentativas)
	}
}

type publicadorQuebrado struct{}

func (publicadorQuebrado) Publicar(context.Context, outbox.Mensagem) error {
	return errors.New("broker fora do ar")
}

func TestWorker_DesisteAposMaxTentativas(t *testing.T) {
	pool := bancoLimpo(t)
	inserir(t, pool, "saldo_alterado", 1)
	w := outbox.NovoWorker(pool, publicadorQuebrado{}, outbox.Config{MaxTentativas: 2})
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		w.ProcessarLote(ctx)
		// Pula a espera para o teste não demorar.
		pool.Exec(ctx, `UPDATE outbox SET proxima_tentativa_em = now() - interval '1 second'`)
	}
	var tentativas int
	var desistiu bool
	pool.QueryRow(ctx, `SELECT tentativas, desistiu_em IS NOT NULL FROM outbox WHERE id = 1`).Scan(&tentativas, &desistiu)
	if tentativas != 2 || !desistiu {
		t.Fatalf("tentativas=%d desistiu=%v; esperava 2 e true", tentativas, desistiu)
	}
	w.ProcessarLote(ctx) // não deve mais mexer na linha
	pool.QueryRow(ctx, `SELECT tentativas FROM outbox WHERE id = 1`).Scan(&tentativas)
	if tentativas != 2 {
		t.Errorf("a linha desistida foi tentada de novo (tentativas=%d)", tentativas)
	}
}

func TestWorker_DoisWorkersNaoPegamAMesmaLinha(t *testing.T) {
	const total = 40
	pool, url := bancoLimpo(t), urlRabbit(t)
	msgs := func() <-chan amqp.Delivery {
		// A exchange precisa existir antes do bind: um publicador a declara.
		p, err := outbox.NovoRabbit(url)
		if err != nil {
			t.Fatal(err)
		}
		p.Fechar()
		return fila(t, url, "saldo_alterado")
	}()
	inserir(t, pool, "saldo_alterado", total)

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		pub, err := outbox.NovoRabbit(url)
		if err != nil {
			t.Fatal(err)
		}
		defer pub.Fechar()
		w := outbox.NovoWorker(pool, pub, outbox.Config{Lote: 5})
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				if n, _ := w.ProcessarLote(context.Background()); n == 0 {
					return
				}
			}
		}()
	}
	wg.Wait()

	vistos := map[string]int{}
	for _, m := range receber(t, msgs, total) {
		vistos[m.MessageId]++
	}
	select { // não pode haver nenhuma mensagem a mais (repetida)
	case m := <-msgs:
		t.Errorf("mensagem extra: message_id=%s", m.MessageId)
	case <-time.After(500 * time.Millisecond):
	}
	for id, c := range vistos {
		if c != 1 {
			t.Errorf("message_id=%s chegou %d vezes", id, c)
		}
	}
	if len(vistos) != total {
		t.Errorf("mensagens distintas = %d; esperava %d", len(vistos), total)
	}
	if got := contarEnviadas(t, pool); got != total {
		t.Errorf("enviadas no banco = %d; esperava %d", got, total)
	}
}

func TestEspera(t *testing.T) {
	tests := []struct {
		tentativa int
		variacao  float64
		want      time.Duration
	}{
		{1, 0, 2 * time.Second},
		{2, 0, 4 * time.Second},
		{3, 0, 8 * time.Second},
		{30, 0, 5 * time.Minute}, // teto
		{1, 1, 2400 * time.Millisecond},
		{1, -1, 1600 * time.Millisecond},
	}
	for _, tc := range tests {
		if got := outbox.Espera(tc.tentativa, tc.variacao); got != tc.want {
			t.Errorf("Espera(%d, %v) = %v; esperava %v", tc.tentativa, tc.variacao, got, tc.want)
		}
	}
}
