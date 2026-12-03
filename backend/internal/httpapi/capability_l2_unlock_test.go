package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"local/ad-el-pos/server/internal/database"
)

// Etapa L2, Fase B (D-11): el servidor anuncia license-unlock-v1, con la que el escritorio muestra «Importar archivo de
// desbloqueo» (POST license/time-unlock); sin ella, un escritorio nuevo con un servidor anterior no la muestra.
func TestLicenseUnlockCapability(t *testing.T) {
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
	if !found["license-unlock-v1"] || !found["license-v1"] {
		t.Fatalf("capacidades de la etapa L2 (Fase B): %v", capabilities)
	}
}
