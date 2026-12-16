package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara255" || corpo["porta"] != float64(2550) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoEPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Kit jardinagem") {
		t.Fatalf("demo inesperada: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ARA 255") {
		t.Fatalf("página inesperada: %d", rec.Code)
	}
}

func TestPostAnalisar(t *testing.T) {
	corpo := `{"homenageado":"Vó Cida","orcamento_centavos":10000,` +
		`"participantes":[{"nome":"Lia","contribuicao_centavos":5000,"confirmado":true}],` +
		`"ideias":[{"titulo":"Flores","preco_centavos":4500,"votos":1}]}`
	rec := httptest.NewRecorder()
	pedido := httptest.NewRequest(http.MethodPost, "/api/analisar", strings.NewReader(corpo))
	novoMux().ServeHTTP(rec, pedido)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"sobra_apos_ideia_centavos": 500`) {
		t.Fatalf("POST inesperado: %d %s", rec.Code, rec.Body.String())
	}
}

func TestPostInvalido400(t *testing.T) {
	rec := httptest.NewRecorder()
	pedido := httptest.NewRequest(http.MethodPost, "/api/analisar", strings.NewReader("{}"))
	novoMux().ServeHTTP(rec, pedido)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperado 400, veio %d", rec.Code)
	}
}
