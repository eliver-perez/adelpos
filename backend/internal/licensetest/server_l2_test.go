//go:build !adelpos_production

package licensetest

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensing"
)

// simulatorClient es un cliente HTTP mínimo del servidor simulado para las pruebas de la etapa L2: guarda el cuerpo
// tal como llegó, para comparar respuestas byte por byte.
type simulatorClient struct {
	t      *testing.T
	url    string
	client *http.Client
}

func newSimulatorClient(t *testing.T, server *Server) *simulatorClient {
	t.Helper()
	listener, roots := server.StartTLS()
	t.Cleanup(listener.Close)
	return &simulatorClient{t: t, url: listener.URL, client: &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}}}
}

func (client *simulatorClient) post(path string, body any) (int, []byte) {
	client.t.Helper()
	raw, _ := json.Marshal(body)
	request, _ := http.NewRequest(http.MethodPost, client.url+path, bytes.NewReader(raw))
	request.Header.Set("Content-Type", "application/json")
	response, err := client.client.Do(request)
	if err != nil {
		client.t.Fatal(err)
	}
	defer response.Body.Close()
	payload, _ := io.ReadAll(response.Body)
	return response.StatusCode, payload
}

func decodeBody(t *testing.T, payload []byte) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("respuesta ilegible: %s", payload)
	}
	return decoded
}

func errorOf(body map[string]any) (string, any) {
	inner, _ := body["error"].(map[string]any)
	code, _ := inner["code"].(string)
	return code, inner["request_id"]
}

// challenge pide un desafío de activate para la instalación.
func (client *simulatorClient) challenge(installation FixtureInstallation) map[string]any {
	client.t.Helper()
	status, payload := client.post("/v1/activations/challenge", map[string]any{
		"action": "activate", "product_id": "adel_pos", "server_id": installation.ServerID, "activation_id": nil,
	})
	if status != 200 {
		client.t.Fatalf("desafío: %d %s", status, payload)
	}
	return decodeBody(client.t, payload)
}

// activationRequest arma una petición de activate con el desafío y la prueba de posesión de la instalación.
func activationRequest(installation FixtureInstallation, requestID, key string, challenge map[string]any) map[string]any {
	id := challenge["challenge_id"].(string)
	message := licensing.ProofMessage("activate", id, challenge["nonce"].(string), "adel_pos", installation.ServerID, nil)
	return map[string]any{
		"request_id": requestID, "product_id": "adel_pos", "license_key": key, "server_id": installation.ServerID,
		"installation_public_key": installation.PublicKey, "challenge_id": id,
		"proof": licensing.SignProof(installation.PrivateKey, message), "app_version": "0.19.0",
	}
}

func loadVectors(t *testing.T) Fixtures {
	t.Helper()
	fixtures, err := LoadFixtures("../../../contracts/licencias/v1/fixtures/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	return fixtures
}

// verifyFor verifica una licencia del simulador para la instalación, con las llaves de prueba.
func verifyFor(t *testing.T, fixtures Fixtures, installation FixtureInstallation, jws string) *licensing.License {
	t.Helper()
	verifier := licensing.Verifier{
		Environment:  "test",
		Keys:         fixtures.Trust().Keys,
		Installation: licensing.Installation{ServerID: installation.ServerID, PublicKey: installation.PublicKey},
	}
	license, err := verifier.Verify(jws, nil)
	if err != nil {
		t.Fatalf("la licencia del simulador no verifica: %v", err)
	}
	return license
}

// §8.7 y caso 14 de la guía, paso por paso como request_conflicts de vectors.json: el mismo request_id con otro
// desafío recibe 409 REQUEST_CONFLICT antes de verificar la prueba y sin consumir el desafío nuevo; el reintento
// idéntico recibe la respuesta guardada byte por byte; con un request_id nuevo, el desafío nuevo funciona.
func TestSimulatedServerRequestConflict(t *testing.T) {
	fixtures := loadVectors(t)
	server := NewServer(fixtures)
	client := newSimulatorClient(t, server)
	installation := fixtures.Installations["installation-fixture-a"]
	requestID := NewUUID()

	// Paso 0: primera petición con el desafío 1.
	first := activationRequest(installation, requestID, "PRP-6666-6666-6666", client.challenge(installation))
	status, firstPayload := client.post("/v1/activations", first)
	if status != 200 {
		t.Fatalf("paso 0: %d %s", status, firstPayload)
	}
	license := verifyFor(t, fixtures, installation, decodeBody(t, firstPayload)["license_jws"].(string))
	if license.SchemaVersion != "1.1" || license.FeatureTerms == nil {
		t.Fatalf("el simulador no firma la 1.1: %+v", license)
	}

	// Paso 1: el mismo request_id con el desafío 2, bien firmado. Antes, el mismo request_id con una prueba inválida:
	// también 409 (no 401), porque el servidor compara el contenido sin verificar la prueba.
	challenge2 := client.challenge(installation)
	invalidProof := activationRequest(installation, requestID, "PRP-6666-6666-6666", challenge2)
	invalidProof["proof"] = first["proof"]
	for name, body := range map[string]map[string]any{
		"prueba inválida": invalidProof,
		"bien firmada":    activationRequest(installation, requestID, "PRP-6666-6666-6666", challenge2),
	} {
		status, payload := client.post("/v1/activations", body)
		code, echoed := errorOf(decodeBody(t, payload))
		if status != 409 || code != licensing.CodeRequestConflict || echoed != requestID {
			t.Fatalf("paso 1 (%s): %d %s", name, status, payload)
		}
	}

	// Paso 2: reintento idéntico a la primera petición, la misma respuesta byte por byte.
	status, again := client.post("/v1/activations", first)
	if status != 200 || !bytes.Equal(again, firstPayload) {
		t.Fatalf("paso 2: %d, otra respuesta", status)
	}

	// Paso 3: el desafío 2 sigue sin usar; con un request_id nuevo, la misma instalación recibe su revisión vigente.
	status, payload := client.post("/v1/activations", activationRequest(installation, NewUUID(), "PRP-6666-6666-6666", challenge2))
	if status != 200 || decodeBody(t, payload)["license_jws"] != decodeBody(t, firstPayload)["license_jws"] {
		t.Fatalf("paso 3: %d %s", status, payload)
	}

	// El registro de llamadas lo confirma: dos conflictos, un reintento guardado.
	conflicts, replayed := 0, 0
	for _, call := range server.Calls() {
		if call.Code == licensing.CodeRequestConflict {
			conflicts++
		}
		if call.Replayed {
			replayed++
		}
	}
	if conflicts != 2 || replayed != 1 {
		t.Fatalf("llamadas: %d conflictos, %d reintentos guardados", conflicts, replayed)
	}
}

// §8.1: el desafío trae server_time. Las pruebas lo desfasan, lo fijan o lo quitan (/_prueba/hora-desafio) sin mover
// la hora con que se firman las licencias ni el server_time de las demás respuestas.
func TestSimulatedServerChallengeServerTime(t *testing.T) {
	fixtures := loadVectors(t)
	server := NewServer(fixtures)
	now := time.Date(2026, 12, 2, 18, 0, 0, 0, time.UTC)
	server.Now = func() time.Time { return now }
	client := newSimulatorClient(t, server)
	installation := fixtures.Installations["installation-fixture-a"]
	serverTime := func(challenge map[string]any) any {
		return challenge["server_time"]
	}

	if got := serverTime(client.challenge(installation)); got != instant(now) {
		t.Fatalf("server_time por omisión: %v", got)
	}
	controls := []struct {
		body     map[string]any
		expected any
	}{
		{map[string]any{"desfase": "72h"}, instant(now.Add(72 * time.Hour))},
		{map[string]any{"instante": "2027-01-01T00:00:00Z"}, "2027-01-01T00:00:00.000000Z"},
		{map[string]any{"omitir": true}, nil},
		{map[string]any{}, instant(now)},
	}
	for _, control := range controls {
		if status, payload := client.post("/_prueba/hora-desafio", control.body); status != 200 {
			t.Fatalf("control %v: %d %s", control.body, status, payload)
		}
		if got := serverTime(client.challenge(installation)); got != control.expected {
			t.Fatalf("control %v: server_time %v", control.body, got)
		}
	}
	if status, _ := client.post("/_prueba/hora-desafio", map[string]any{"desfase": "mañana"}); status != 400 {
		t.Fatal("un desfase inválido se aceptó")
	}

	// Con el desafío en el futuro, la licencia y la respuesta siguen con la hora del servidor.
	server.SetChallengeTime(ChallengeTime{Offset: 72 * time.Hour})
	challenge := client.challenge(installation)
	status, payload := client.post("/v1/activations", activationRequest(installation, NewUUID(), "PRP-7777-7777-7777", challenge))
	body := decodeBody(t, payload)
	if status != 200 || body["server_time"] != instant(now) {
		t.Fatalf("activar con el desafío desfasado: %d %s", status, payload)
	}
	if license := verifyFor(t, fixtures, installation, body["license_jws"].(string)); !license.IssuedAt.Equal(now) {
		t.Fatalf("issued_at: %s", license.IssuedAt)
	}
	// El desafío sigue venciendo a los 5 minutos de la hora del servidor.
	if challenge["expires_at"] != instant(now.Add(5*time.Minute)) {
		t.Fatalf("expires_at del desafío: %v", challenge["expires_at"])
	}
}

// La función «cloud» como el panel (§11.5): agregarla por plan o por agregado, o quitarla, firma una revisión nueva
// que la computadora recibe al consultar.
func TestSimulatedServerCloud(t *testing.T) {
	fixtures := loadVectors(t)
	server := NewServer(fixtures)
	now := time.Date(2026, 12, 2, 18, 0, 0, 0, time.UTC)
	server.Now = func() time.Time { return now }
	client := newSimulatorClient(t, server)
	installation := fixtures.Installations["installation-fixture-a"]
	key := "MNS-8888-8888-8888"

	status, payload := client.post("/v1/activations", activationRequest(installation, NewUUID(), key, client.challenge(installation)))
	if status != 200 {
		t.Fatalf("activar: %d %s", status, payload)
	}
	activated := verifyFor(t, fixtures, installation, decodeBody(t, payload)["license_jws"].(string))
	if result := licensing.EvaluateFeature(activated, licensing.FeatureCloud, now); result.Active || result.Reason != licensing.FeatureNotInFeatures {
		t.Fatalf("sin la función: %+v", result)
	}
	current := func() *licensing.License {
		t.Helper()
		server.mutex.Lock()
		jws := server.licenses[key].current.jws
		server.mutex.Unlock()
		return verifyFor(t, fixtures, installation, jws)
	}

	// Por plan: until = expires_at de la licencia, con su tolerancia (5).
	if status, payload := client.post("/_prueba/nube", map[string]any{"license_key": key, "origen": "plan"}); status != 200 {
		t.Fatalf("nube por plan: %d %s", status, payload)
	}
	byPlan := current()
	term := byPlan.FeatureTerms[licensing.FeatureCloud]
	if byPlan.LicenseRevision != activated.LicenseRevision+1 || !term.WellFormed || term.Source != licensing.FeatureSourcePlan ||
		!term.Until.Equal(*byPlan.ExpiresAt) || term.GraceDays != 5 || !licensing.EvaluateFeature(byPlan, licensing.FeatureCloud, now).Active {
		t.Fatalf("por plan: r%d %+v", byPlan.LicenseRevision, term)
	}

	// Por agregado, con su «until» y su tolerancia.
	if status, payload := client.post("/_prueba/nube", map[string]any{"license_key": key, "origen": "addon", "hasta": "240h", "tolerancia": 3}); status != 200 {
		t.Fatalf("nube por agregado: %d %s", status, payload)
	}
	term = current().FeatureTerms[licensing.FeatureCloud]
	if term.Source != licensing.FeatureSourceAddon || !term.Until.Equal(now.Add(240*time.Hour)) || term.GraceDays != 3 {
		t.Fatalf("por agregado: %+v", term)
	}
	if snapshot := server.Snapshot(); len(snapshot.Licenses) != 1 || snapshot.Licenses[0].CloudSource != licensing.FeatureSourceAddon {
		t.Fatalf("estado: %+v", snapshot)
	}

	// Quitarla: una revisión sin la función y con feature_terms vacío.
	if status, payload := client.post("/_prueba/nube", map[string]any{"license_key": key}); status != 200 {
		t.Fatalf("quitar la nube: %d %s", status, payload)
	}
	removed := current()
	if removed.Features[licensing.FeatureCloud] || len(removed.FeatureTerms) != 0 {
		t.Fatalf("sin la función: %+v %+v", removed.Features, removed.FeatureTerms)
	}
	if status, _ := client.post("/_prueba/nube", map[string]any{"license_key": "PRP-9999-9999-9999", "origen": "plan"}); status != 400 {
		t.Fatal("una licencia desconocida se aceptó")
	}
}
