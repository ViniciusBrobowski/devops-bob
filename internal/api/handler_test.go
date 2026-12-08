package api_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ViniciusBrobowski/devops-bob/internal/api"
	"github.com/ViniciusBrobowski/devops-bob/internal/estoque"
)

// falso implementa Reservador sem banco de dados.
type falso struct {
	id  int64
	err error
	got estoque.PedidoReserva
}

func (f *falso) Reservar(_ context.Context, p estoque.PedidoReserva) (int64, error) {
	f.got = p
	return f.id, f.err
}

const corpoValido = `{"evento_id":"e1","produto_id":1,"quantidade":2,"canal":"canal-a"}`

func chamar(t *testing.T, svc *falso, auth, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	h := api.Novo(svc, "segredo-de-teste", func(context.Context) error { return nil })
	req := httptest.NewRequest(http.MethodPost, "/reservas", strings.NewReader(corpo))
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCriarReserva(t *testing.T) {
	tests := []struct {
		nome   string
		svc    *falso
		auth   string
		corpo  string
		status int
	}{
		{"sem token", &falso{}, "", corpoValido, http.StatusUnauthorized},
		{"token errado", &falso{}, "Bearer outro", corpoValido, http.StatusUnauthorized},
		{"sem prefixo Bearer", &falso{}, "segredo-de-teste", corpoValido, http.StatusUnauthorized},
		{"sucesso", &falso{id: 7}, "Bearer segredo-de-teste", corpoValido, http.StatusCreated},
		{"sem saldo", &falso{err: estoque.ErrSemSaldo}, "Bearer segredo-de-teste", corpoValido, http.StatusConflict},
		{"erro interno não vaza detalhe", &falso{err: errors.New("senha do banco: abc")}, "Bearer segredo-de-teste", corpoValido, http.StatusInternalServerError},
		{"json inválido", &falso{}, "Bearer segredo-de-teste", `{`, http.StatusBadRequest},
		{"campo desconhecido", &falso{}, "Bearer segredo-de-teste", `{"evento_id":"e1","produto_id":1,"quantidade":1,"canal":"c","x":1}`, http.StatusBadRequest},
		{"quantidade zero", &falso{}, "Bearer segredo-de-teste", `{"evento_id":"e1","produto_id":1,"quantidade":0,"canal":"c"}`, http.StatusBadRequest},
		{"quantidade enorme", &falso{}, "Bearer segredo-de-teste", `{"evento_id":"e1","produto_id":1,"quantidade":99999999,"canal":"c"}`, http.StatusBadRequest},
		{"evento_id vazio", &falso{}, "Bearer segredo-de-teste", `{"evento_id":"","produto_id":1,"quantidade":1,"canal":"c"}`, http.StatusBadRequest},
		{"corpo grande demais", &falso{}, "Bearer segredo-de-teste", `{"evento_id":"` + strings.Repeat("a", 70<<10) + `"}`, http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.nome, func(t *testing.T) {
			rec := chamar(t, tc.svc, tc.auth, tc.corpo)
			if rec.Code != tc.status {
				t.Fatalf("status = %d; esperava %d (corpo: %s)", rec.Code, tc.status, rec.Body)
			}
			if strings.Contains(rec.Body.String(), "senha") {
				t.Errorf("a resposta vazou detalhe interno: %s", rec.Body)
			}
		})
	}
}

func TestCriarReserva_RepassaOPedido(t *testing.T) {
	svc := &falso{id: 7}
	chamar(t, svc, "Bearer segredo-de-teste", corpoValido)
	want := estoque.PedidoReserva{EventoID: "e1", ProdutoID: 1, Quantidade: 2, Canal: "canal-a"}
	if svc.got != want {
		t.Errorf("pedido repassado = %+v; esperava %+v", svc.got, want)
	}
}

func TestSaude(t *testing.T) {
	ok := api.Novo(&falso{}, "t", func(context.Context) error { return nil })
	fora := api.Novo(&falso{}, "t", func(context.Context) error { return errors.New("banco fora") })

	for _, tc := range []struct {
		nome, caminho string
		h             http.Handler
		status        int
	}{
		{"healthz", "/healthz", ok, 200},
		{"readyz com banco", "/readyz", ok, 200},
		{"readyz sem banco", "/readyz", fora, 503},
	} {
		t.Run(tc.nome, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tc.h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.caminho, nil))
			if rec.Code != tc.status {
				t.Errorf("status = %d; esperava %d", rec.Code, tc.status)
			}
		})
	}
}

func TestMetodoNaoPermitido(t *testing.T) {
	h := api.Novo(&falso{}, "t", func(context.Context) error { return nil })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/reservas", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /reservas = %d; esperava 405", rec.Code)
	}
}
