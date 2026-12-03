package licensing

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"
	"time"
)

// signUnlockFixture firma un contenido como desbloqueo de hora (typ adelpos-unlock+jws) con una llave cualquiera.
func signUnlockFixture(kid string, private ed25519.PrivateKey, content []byte) string {
	kidJSON, _ := json.Marshal(kid)
	header := encodeBase64URL([]byte(`{"alg":"EdDSA","kid":` + string(kidJSON) + `,"typ":"` + UnlockJWSType + `"}`))
	body := encodeBase64URL(content)
	return header + "." + body + "." + encodeBase64URL(ed25519.Sign(private, []byte(header+"."+body)))
}

// Lo que producía la herramienta de soporte de la L1 (tools/soporte-desbloqueo) nunca pasa por un desbloqueo de la
// §9.3 (especificación de la L2, §2.2): ni el código de solicitud ni la respuesta firmada, aunque la respuesta use el
// mismo «typ». El contenido se arma aquí, sin el código de la L1, para que la prueba siga valiendo cuando la Fase B
// lo quite.
func TestVerifyUnlockRejectsTheL1SupportTool(t *testing.T) {
	loaded := loadFixtures(t)
	verifier := loaded.verifier("test", "installation-fixture-a")
	latest, err := verifier.Verify(loaded.license(t, "cloud-by-plan").JWS, nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 30, 18, 5, 0, 0, time.UTC)
	// El contenido de la respuesta de soporte de la L1 (SupportResponse, schema_version 1.0).
	oldResponse, _ := json.Marshal(map[string]string{
		"schema_version":   "1.0",
		"product_id":       ProductID,
		"environment":      "test",
		"installation_tag": "0123456789",
		"request_nonce":    "abcdef0123",
		"request_code":     "0123-4567-89AB-CDEF-GHJK-MNPQ",
		"new_trusted_time": "2026-11-30T18:00:00Z",
		"issued_at":        "2026-11-30T18:00:00Z",
	})
	_, supportKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name     string
		jws      string
		expected string
	}{
		// El código de solicitud que se dictaba por teléfono no es un JWS.
		{"código de solicitud", "0123-4567-89AB-CDEF-GHJK-MNPQ", ErrMalformed},
		// La respuesta firmada con la llave de soporte: su kid no es una llave de licencias.
		{"respuesta de soporte", signUnlockFixture("adelpos-soporte-development-20261123", supportKey, oldResponse), ErrUnknownKid},
		// Aunque alguien la firmara con una llave de licencias de confianza, su contenido no es el de la §9.3.
		{"respuesta con una llave de licencias", signUnlockFixture("adelpos-test-fixture-a", loaded.signingKeys["adelpos-test-fixture-a"], oldResponse), ErrInvalidContent},
	}
	for _, item := range cases {
		unlock, err := verifier.VerifyUnlock(item.jws, latest, nil, now)
		if unlock != nil || codeOf(err) != item.expected {
			t.Fatalf("%s: se esperaba %s y resultó %s", item.name, item.expected, codeOf(err))
		}
	}
}

// El desbloqueo válido de los archivos de prueba, con otra lista de usados o en otra instalación de producción, y
// una licencia donde se espera un desbloqueo: los rechazos que la Fase B convierte en mensajes.
func TestVerifyUnlockKeepsTheLicenseUntouched(t *testing.T) {
	loaded := loadFixtures(t)
	verifier := loaded.verifier("test", "installation-fixture-a")
	latest, err := verifier.Verify(loaded.license(t, "cloud-by-plan").JWS, nil)
	if err != nil {
		t.Fatal(err)
	}
	before := *latest
	valid := loaded.set.Unlocks[0]
	issuedAt, _ := time.Parse(time.RFC3339Nano, valid.Content.IssuedAt)
	unlock, err := verifier.VerifyUnlock(valid.JWS, latest, map[string]bool{"77777777-7777-4777-8777-777777777702": true}, issuedAt.Add(time.Hour))
	if err != nil || unlock.UnlockID != valid.Content.UnlockID {
		t.Fatalf("desbloqueo válido: %+v %v", unlock, err)
	}
	// Verificar no cambia la licencia aceptada (ni su revisión ni sus funciones).
	if latest.LicenseRevision != before.LicenseRevision || latest.SHA256 != before.SHA256 || !latest.Features[FeatureCloud] {
		t.Fatal("la verificación cambió la licencia")
	}
	// Una licencia presentada como desbloqueo se rechaza por el encabezado.
	if _, err := verifier.VerifyUnlock(loaded.license(t, "cloud-by-plan").JWS, latest, nil, issuedAt); codeOf(err) != ErrInvalidHeader {
		t.Fatalf("una licencia como desbloqueo: %s", codeOf(err))
	}
	// Un desbloqueo de pruebas en una versión de producción: su llave no es de confianza.
	production := Verifier{Environment: "production", Keys: loaded.trusted["production"], Installation: loaded.installations["installation-fixture-a"]}
	if _, err := production.VerifyUnlock(valid.JWS, latest, nil, issuedAt); codeOf(err) != ErrUnknownKid {
		t.Fatalf("en producción: %s", codeOf(err))
	}
}
