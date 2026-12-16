package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, "GET", "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara768" || corpo["porta"] != float64(7680) {
		t.Fatalf("health = %v", corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := pedir(t, "GET", "/api/demo", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"decisao": "pausar"`) {
		t.Fatalf("status %d corpo %s", rec.Code, rec.Body.String())
	}
}

func TestAvaliarAPI(t *testing.T) {
	rec := pedir(t, "POST", "/api/avaliar", string(canarioDemoJSON))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"decisao": "pausar"`) {
		t.Fatalf("status %d corpo %s", rec.Code, rec.Body.String())
	}
	if rec := pedir(t, "POST", "/api/avaliar", "{quebrado"); rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON quebrado: status %d", rec.Code)
	}
	if rec := pedir(t, "GET", "/api/avaliar", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET avaliar: status %d", rec.Code)
	}
}

func TestPaginaEMina(t *testing.T) {
	rec := pedir(t, "GET", "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	pagina := rec.Body.String()
	for _, trecho := range []string{"ARA 768", "OUVIR O CANÁRIO", "REGRA DA MINA", "busca", "gaiola"} {
		if !strings.Contains(pagina, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(pagina, "__CANARIO_DEMO__") {
		t.Fatal("placeholder da demo não substituído")
	}
	if rec := pedir(t, "GET", "/nada", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida: status %d", rec.Code)
	}
}
