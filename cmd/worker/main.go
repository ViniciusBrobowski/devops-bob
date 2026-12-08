// Comando worker: entrega o outbox ao RabbitMQ.
//
// Configuração por variáveis de ambiente (nada de segredo no código):
//
//	DATABASE_URL  string de conexão do PostgreSQL (obrigatória)
//	RABBITMQ_URL  URL AMQP do RabbitMQ (obrigatória)
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ViniciusBrobowski/devops-bob/internal/outbox"
)

func main() {
	if err := executar(); err != nil {
		slog.Error("encerrando com erro", "erro", err)
		os.Exit(1)
	}
}

func executar() error {
	dbURL, mqURL := os.Getenv("DATABASE_URL"), os.Getenv("RABBITMQ_URL")
	if dbURL == "" || mqURL == "" {
		return errors.New("DATABASE_URL e RABBITMQ_URL são obrigatórias")
	}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	pub, err := outbox.NovoRabbit(mqURL)
	if err != nil {
		return err
	}
	defer pub.Fechar()

	slog.Info("worker do outbox no ar")
	err = outbox.NovoWorker(pool, pub, outbox.Config{}).Executar(ctx)
	if errors.Is(err, context.Canceled) {
		slog.Info("desligando")
		return nil
	}
	return err
}
