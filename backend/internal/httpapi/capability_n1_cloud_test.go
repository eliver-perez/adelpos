package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"local/ad-el-pos/server/internal/database"
)

// Etapa N1, Fase E (N1-E-D5): el servidor anuncia cloud-link-v1, con la que el escritorio (N2) muestra «Reportes en
// línea» (GET cloud/status, POST cloud/link, POST cloud/unlink y POST cloud/new-epoch); sin ella, un escritorio nuevo con
// un servidor anterior no la muestra.
func TestCloudLinkCapability(t *testing.T) {
	h := handler(database.Health{Postgres: "available", Schema: "compatible"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/version", nil))
	version := map[string]any{}
	if err := json.Unmarshal(w.Body.Bytes(), &version); err != nil || w.Code != 200 {
		t.Fatalf("versión: %d %v", w.Code, err)
	}
	capabilities, _ := version["capabilities"].([]any)
	found := map[string]bool{}
	for _, capability := range capabilities {
		found[capability.(string)] = true
	}
	if !found["cloud-link-v1"] || !found["license-cloud-v1"] {
		t.Fatalf("capacidades de la etapa N1 (Fase E): %v", capabilities)
	}
}

// Etapa N3 (N3-D10): el servidor anuncia cloud-auto-link-v1, con la que el escritorio muestra la conexión automática
// (GET y POST cloud/auto-check, POST cloud/auto-link y «elsewhere» en POST cloud/unlink); sin ella, un escritorio nuevo
// con un servidor anterior muestra solo la clave de conexión.
func TestCloudAutoLinkCapability(t *testing.T) {
	h := handler(database.Health{Postgres: "available", Schema: "compatible"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/version", nil))
	version := map[string]any{}
	if err := json.Unmarshal(w.Body.Bytes(), &version); err != nil || w.Code != 200 {
		t.Fatalf("versión: %d %v", w.Code, err)
	}
	capabilities, _ := version["capabilities"].([]any)
	found := map[string]bool{}
	for _, capability := range capabilities {
		found[capability.(string)] = true
	}
	if !found["cloud-auto-link-v1"] || !found["cloud-link-v1"] {
		t.Fatalf("capacidades de la etapa N3 (Fase B): %v", capabilities)
	}
}
