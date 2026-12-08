// Package api expõe o serviço de estoque por HTTP.
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ViniciusBrobowski/devops-bob/internal/estoque"
)

const (
	limiteCorpo      = 64 << 10 // 64 KB: um pedido de reserva é minúsculo
	maxTamanhoEvento = 128
	maxTamanhoCanal  = 64
	maxQuantidade    = 1_000_000
)

// Reservador é o que a API precisa do serviço de estoque. Ser uma interface
// pequena permite testar a API sem banco de dados.
type Reservador interface {
	Reservar(ctx context.Context, p estoque.PedidoReserva) (int64, error)
}

type handler struct {
	svc    Reservador
	token  string
	pronto func(context.Context) error // checa dependências (ex.: banco)
}

// Novo monta as rotas. token é o segredo esperado no cabeçalho Authorization.
func Novo(svc Reservador, token string, pronto func(context.Context) error) http.Handler {
	h := &handler{svc: svc, token: token, pronto: pronto}
	mux := http.NewServeMux()
	// Os padrões "MÉTODO /caminho" são da biblioteca padrão (Go 1.22+).
	mux.HandleFunc("GET /healthz", h.healthz)
	mux.HandleFunc("GET /readyz", h.readyz)
	mux.Handle("POST /reservas", h.autenticar(http.HandlerFunc(h.criarReserva)))
	return mux
}

// healthz: o processo está vivo (liveness do Kubernetes).
func (h *handler) healthz(w http.ResponseWriter, _ *http.Request) {
	escrever(w, http.StatusOK, map[string]string{"status": "ok"})
}

// readyz: o processo consegue atender (readiness): o banco responde?
func (h *handler) readyz(w http.ResponseWriter, r *http.Request) {
	if err := h.pronto(r.Context()); err != nil {
		slog.Warn("readyz falhou", "erro", err)
		escrever(w, http.StatusServiceUnavailable, map[string]string{"status": "indisponivel"})
		return
	}
	escrever(w, http.StatusOK, map[string]string{"status": "pronto"})
}

// autenticar exige "Authorization: Bearer <token>". A comparação é em tempo
// constante para não vazar o token por diferença de tempo de resposta.
func (h *handler) autenticar(prox http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recebido, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || subtle.ConstantTimeCompare([]byte(recebido), []byte(h.token)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			escrever(w, http.StatusUnauthorized, map[string]string{"erro": "não autorizado"})
			return
		}
		prox.ServeHTTP(w, r)
	})
}

type pedidoJSON struct {
	EventoID   string `json:"evento_id"`
	ProdutoID  int64  `json:"produto_id"`
	Quantidade int64  `json:"quantidade"`
	Canal      string `json:"canal"`
}

func (p pedidoJSON) validar() string {
	switch {
	case p.EventoID == "" || len(p.EventoID) > maxTamanhoEvento:
		return "evento_id inválido"
	case p.Canal == "" || len(p.Canal) > maxTamanhoCanal:
		return "canal inválido"
	case p.ProdutoID <= 0:
		return "produto_id inválido"
	case p.Quantidade <= 0 || p.Quantidade > maxQuantidade:
		return "quantidade inválida"
	}
	return ""
}

func (h *handler) criarReserva(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, limiteCorpo)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // campo desconhecido = erro, não é ignorado em silêncio

	var p pedidoJSON
	if err := dec.Decode(&p); err != nil {
		escrever(w, http.StatusBadRequest, map[string]string{"erro": "corpo inválido"})
		return
	}
	if msg := p.validar(); msg != "" {
		escrever(w, http.StatusBadRequest, map[string]string{"erro": msg})
		return
	}

	id, err := h.svc.Reservar(r.Context(), estoque.PedidoReserva{
		EventoID: p.EventoID, ProdutoID: p.ProdutoID, Quantidade: p.Quantidade, Canal: p.Canal,
	})
	switch {
	case err == nil:
		// Uma repetição devolve exatamente a mesma resposta (I3).
		escrever(w, http.StatusCreated, map[string]int64{"reserva_id": id})
	case errors.Is(err, estoque.ErrSemSaldo):
		escrever(w, http.StatusConflict, map[string]string{"erro": "saldo insuficiente"})
	case errors.Is(err, estoque.ErrQuantidadeInvalida):
		escrever(w, http.StatusBadRequest, map[string]string{"erro": "quantidade inválida"})
	default:
		// O detalhe vai para o log; o cliente não recebe informação interna.
		slog.Error("falha ao reservar", "evento_id", p.EventoID, "erro", err)
		escrever(w, http.StatusInternalServerError, map[string]string{"erro": "erro interno"})
	}
}

func escrever(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo)
}
