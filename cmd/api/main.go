// Comando api: servidor HTTP do Duna Cloud.
//
// Configuração por variáveis de ambiente (nada de segredo no código):
//
//	DATABASE_URL  string de conexão do PostgreSQL (obrigatória)
//	API_TOKEN     segredo esperado no cabeçalho Authorization (obrigatória)
//	ADDR          endereço de escuta (padrão ":8080")
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ViniciusBrobowski/devops-bob/internal/api"
	"github.com/ViniciusBrobowski/devops-bob/internal/estoque"
)

func main() {
	if err := executar(); err != nil {
		slog.Error("encerrando com erro", "erro", err)
		os.Exit(1)
	}
}

func executar() error {
	dbURL, token := os.Getenv("DATABASE_URL"), os.Getenv("API_TOKEN")
	if dbURL == "" || token == "" {
		return errors.New("DATABASE_URL e API_TOKEN são obrigatórias")
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	// O Kubernetes pede o desligamento com SIGTERM; tratamos para terminar
	// as requisições em andamento em vez de cortá-las.
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	srv := &http.Server{
		Addr:              addr,
		Handler:           api.Novo(estoque.NovoServico(pool), token, pool.Ping),
		ReadHeaderTimeout: 5 * time.Second, // evita conexões lentas que seguram recursos (slowloris)
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	erros := make(chan error, 1)
	go func() { erros <- srv.ListenAndServe() }()
	slog.Info("api no ar", "addr", addr)

	select {
	case err := <-erros:
		return err
	case <-ctx.Done():
		slog.Info("desligando")
		fim, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()
		return srv.Shutdown(fim)
	}
}
