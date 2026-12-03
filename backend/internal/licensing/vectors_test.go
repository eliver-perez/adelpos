package licensing

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Los casos de prueba del contrato (§13), copiados sin cambios de la etiqueta v1.1.1 en
// contracts/licencias/v1 (contracts/licencias/ORIGEN.md). Si un caso no coincide, el error está en la
// integración: estos archivos no se editan.
const fixturesDirectory = "../../../contracts/licencias/v1/fixtures"

type fixtureSigningKey struct {
	Kid         string `json:"kid"`
	Environment string `json:"environment"`
	SeedHex     string `json:"seed_hex"`
	PublicKey   string `json:"public_key"`
}

type fixtureInstallation struct {
	Name      string `json:"name"`
	ServerID  string `json:"server_id"`
	SeedHex   string `json:"seed_hex"`
	PublicKey string `json:"public_key"`
}

type fixtureLicense struct {
	Name         string          `json:"name"`
	Kid          string          `json:"kid"`
	Installation string          `json:"installation"`
	Content      json.RawMessage `json:"content"`
	JWS          string          `json:"jws"`
	SHA256       string          `json:"sha256"`
}

type fixtureVerifier struct {
	Environment  string `json:"environment"`
	Installation string `json:"installation"`
}

type fixtureNegative struct {
	Name          string          `json:"name"`
	JWS           string          `json:"jws"`
	Verifier      fixtureVerifier `json:"verifier"`
	ExpectedError string          `json:"expected_error"`
}

type fixtureAccepted struct {
	LicenseID string `json:"license_id"`
	Revision  int64  `json:"license_revision"`
	SHA256    string `json:"sha256"`
}

type fixtureRevision struct {
	Name         string           `json:"name"`
	Installation string           `json:"installation"`
	Accepted     *fixtureAccepted `json:"accepted"`
	JWS          string           `json:"jws"`
	Expected     string           `json:"expected"`
}

type fixtureState struct {
	Name          string  `json:"name"`
	License       string  `json:"license"`
	LocalClock    string  `json:"local_clock"`
	LastTrusted   *string `json:"last_trusted_time"`
	ExpectedState string  `json:"expected_state"`
}

type fixtureProof struct {
	Action       string  `json:"action"`
	Installation string  `json:"installation"`
	ChallengeID  string  `json:"challenge_id"`
	Nonce        string  `json:"nonce"`
	ProductID    string  `json:"product_id"`
	ServerID     string  `json:"server_id"`
	ActivationID *string `json:"activation_id"`
	Message      string  `json:"message"`
	Proof        string  `json:"proof"`
}

type fixtureRequest struct {
	Action       string            `json:"action"`
	Installation string            `json:"installation"`
	Payload      map[string]string `json:"payload"`
	Message      string            `json:"message"`
	EnvelopeJSON string            `json:"envelope_json"`
}

// fixtureFeatureCase es la evaluación de una función en un instante exacto (§4.1).
type fixtureFeatureCase struct {
	Name           string `json:"name"`
	License        string `json:"license"`
	Feature        string `json:"feature"`
	Now            string `json:"now"`
	ExpectedActive bool   `json:"expected_active"`
	ExpectedReason string `json:"expected_reason"`
}

// fixtureLegacy es lo que también acepta, o rechaza por el mismo motivo, el verificador de la etiqueta v1.0.0: la
// versión de AD-EL POS que ya está instalada (L1) recibe las licencias 1.1 sin cambios.
type fixtureLegacy struct {
	Tag      string   `json:"tag"`
	Accepted []string `json:"accepted_licenses"`
	Rejected []struct {
		Name          string `json:"name"`
		JWS           string `json:"jws"`
		ExpectedError string `json:"expected_error"`
	} `json:"rejected_licenses"`
}

// fixtureUnlock es un desbloqueo de hora válido, tal como viaja en su archivo «.unlock» (§9.3).
type fixtureUnlock struct {
	Name         string `json:"name"`
	Kid          string `json:"kid"`
	Installation string `json:"installation"`
	License      string `json:"license"`
	Content      struct {
		SchemaVersion         string `json:"schema_version"`
		ProductID             string `json:"product_id"`
		Environment           string `json:"environment"`
		UnlockID              string `json:"unlock_id"`
		LicenseID             string `json:"license_id"`
		ActivationID          string `json:"activation_id"`
		ServerID              string `json:"server_id"`
		InstallationPublicKey string `json:"installation_public_key"`
		IssuedAt              string `json:"issued_at"`
		ExpiresAt             string `json:"expires_at"`
	} `json:"content"`
	JWS    string `json:"jws"`
	SHA256 string `json:"sha256"`
}

// fixtureUnlockCase es un desbloqueo presentado a una instalación, con lo que esa instalación ya tiene guardado.
// presented_as «license» es un desbloqueo que llega donde se espera una licencia.
type fixtureUnlockCase struct {
	Name                string          `json:"name"`
	PresentedAs         string          `json:"presented_as"`
	JWS                 string          `json:"jws"`
	Verifier            fixtureVerifier `json:"verifier"`
	LatestLicense       *string         `json:"latest_license"`
	UsedUnlockIDs       []string        `json:"used_unlock_ids"`
	LocalClock          *string         `json:"local_clock"`
	LastTrusted         *string         `json:"last_trusted_time"`
	Expected            string          `json:"expected"`
	ExpectedLastTrusted *string         `json:"expected_last_trusted_time"`
}

// fixtureConflictStep es un paso de un reintento (§8.7): el desafío, la petición y lo que responde el servidor.
type fixtureConflictStep struct {
	Challenge struct {
		ChallengeID string `json:"challenge_id"`
		Nonce       string `json:"nonce"`
		ExpiresAt   string `json:"expires_at"`
		ServerTime  string `json:"server_time"`
	} `json:"challenge"`
	ProofMessage string `json:"proof_message"`
	Request      struct {
		RequestID   string `json:"request_id"`
		ProductID   string `json:"product_id"`
		ServerID    string `json:"server_id"`
		ChallengeID string `json:"challenge_id"`
		Proof       string `json:"proof"`
	} `json:"request"`
	ExpectedStatus int `json:"expected_status"`
	ExpectedError  *struct {
		Code      string `json:"code"`
		RequestID string `json:"request_id"`
	} `json:"expected_error"`
}

type fixtureConflict struct {
	Name         string                `json:"name"`
	Action       string                `json:"action"`
	Installation string                `json:"installation"`
	Steps        []fixtureConflictStep `json:"steps"`
}

type fixtureSet struct {
	Version       string                `json:"fixture_version"`
	SigningKeys   []fixtureSigningKey   `json:"signing_keys"`
	Installations []fixtureInstallation `json:"installations"`
	Licenses      []fixtureLicense      `json:"licenses"`
	Negative      []fixtureNegative     `json:"negative_licenses"`
	Revisions     []fixtureRevision     `json:"revision_cases"`
	States        []fixtureState        `json:"temporal_states"`
	Proofs        []fixtureProof        `json:"proofs"`
	Requests      []fixtureRequest      `json:"offline_requests"`

	// Nuevas en la 1.1. Los cobros del agregado («cloud_charges»), igual que «dates» y «credits», los calcula solo el
	// servidor de licencias: aquí solo se cuentan.
	FeatureLicenses     []fixtureLicense     `json:"feature_licenses"`
	FeatureEdgeLicenses []fixtureLicense     `json:"feature_edge_licenses"`
	FeatureNegative     []fixtureNegative    `json:"feature_negative_licenses"`
	FeatureCases        []fixtureFeatureCase `json:"feature_cases"`
	Legacy              fixtureLegacy        `json:"legacy_compatibility"`
	Unlocks             []fixtureUnlock      `json:"unlocks"`
	UnlockCases         []fixtureUnlockCase  `json:"unlock_cases"`
	RequestConflicts    []fixtureConflict    `json:"request_conflicts"`
	CloudCharges        []json.RawMessage    `json:"cloud_charges"`
}

// validLicenses son todas las licencias que AD-EL POS acepta: las 20 de la 1.0, las 8 de la 1.1 con funciones y las
// 10 que el servidor nunca firma pero que un cliente 1.1 acepta (feature_edge_licenses).
func (set fixtureSet) validLicenses() []fixtureLicense {
	all := append([]fixtureLicense{}, set.Licenses...)
	all = append(all, set.FeatureLicenses...)
	return append(all, set.FeatureEdgeLicenses...)
}

// fixtures son los archivos de prueba ya leídos, con las llaves derivadas de sus semillas públicas.
type fixtures struct {
	set           fixtureSet
	installations map[string]Installation
	privateKeys   map[string]ed25519.PrivateKey
	signingKeys   map[string]ed25519.PrivateKey
	trusted       map[string]map[string]TrustedKey
}

func loadFixtures(t *testing.T) fixtures {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixturesDirectory, "vectors.json"))
	if err != nil {
		t.Fatalf("no se pudieron leer los archivos de prueba del contrato: %v", err)
	}
	var loaded fixtures
	if err := json.Unmarshal(raw, &loaded.set); err != nil || loaded.set.Version != "1.1" {
		t.Fatal("vectors.json no es la versión 1.1 de los archivos de prueba")
	}
	loaded.installations = map[string]Installation{}
	loaded.privateKeys = map[string]ed25519.PrivateKey{}
	for _, installation := range loaded.set.Installations {
		private := privateKeyFromSeed(t, installation.Name, installation.SeedHex, installation.PublicKey)
		loaded.installations[installation.Name] = Installation{ServerID: installation.ServerID, PublicKey: installation.PublicKey}
		loaded.privateKeys[installation.Name] = private
	}
	// Llaves de confianza de cada entorno: una versión de producción nunca incluye las de pruebas.
	loaded.trusted = map[string]map[string]TrustedKey{"test": {}, "production": {}}
	loaded.signingKeys = map[string]ed25519.PrivateKey{}
	for _, key := range loaded.set.SigningKeys {
		private := privateKeyFromSeed(t, key.Kid, key.SeedHex, key.PublicKey)
		loaded.signingKeys[key.Kid] = private
		loaded.trusted[key.Environment][key.Kid] = TrustedKey{
			Environment: key.Environment,
			PublicKey:   private.Public().(ed25519.PublicKey),
		}
	}
	return loaded
}

func (loaded fixtures) verifier(environment, installation string) Verifier {
	return Verifier{Environment: environment, Keys: loaded.trusted[environment], Installation: loaded.installations[installation]}
}

// testTrust son las llaves de prueba del entorno «test» de los archivos de prueba, para el gestor.
func (loaded fixtures) testTrust() *TrustSet {
	return &TrustSet{Environment: "test", Keys: loaded.trusted["test"]}
}

func (loaded fixtures) license(t *testing.T, name string) fixtureLicense {
	t.Helper()
	for _, item := range loaded.set.validLicenses() {
		if item.Name == name {
			return item
		}
	}
	t.Fatalf("no existe la licencia de prueba %s", name)
	return fixtureLicense{}
}

// sign firma un contenido con una llave de firma de los archivos de prueba (semillas públicas), con el
// encabezado exacto del contrato. Sirve para armar casos que vectors.json no trae.
func (loaded fixtures) sign(t *testing.T, kid string, content []byte) string {
	t.Helper()
	private, known := loaded.signingKeys[kid]
	if !known {
		t.Fatalf("no existe la llave de prueba %s", kid)
	}
	kidJSON, _ := json.Marshal(kid)
	header := encodeBase64URL([]byte(`{"alg":"EdDSA","kid":` + string(kidJSON) + `,"typ":"` + jwsType + `"}`))
	body := encodeBase64URL(content)
	return header + "." + body + "." + encodeBase64URL(ed25519.Sign(private, []byte(header+"."+body)))
}

// privateKeyFromSeed deriva la llave de una semilla pública de los archivos de prueba y comprueba que su
// pública sea la publicada. Nunca se muestra.
func privateKeyFromSeed(t *testing.T, name, seedHex, publicKey string) ed25519.PrivateKey {
	t.Helper()
	seed, err := hex.DecodeString(seedHex)
	if err != nil || len(seed) != ed25519.SeedSize {
		t.Fatalf("llave %s: semilla inválida", name)
	}
	private := ed25519.NewKeyFromSeed(seed)
	public, canonical := decodeBase64URL(publicKey)
	if !canonical || !private.Public().(ed25519.PublicKey).Equal(ed25519.PublicKey(public)) {
		t.Fatalf("llave %s: la pública no corresponde a su semilla", name)
	}
	return private
}

// codeOf convierte el resultado de una verificación en el texto que usan los archivos de prueba.
func codeOf(err error) string {
	if err == nil {
		return "accepted"
	}
	var rejected *VerifyError
	if errors.As(err, &rejected) {
		return rejected.Code
	}
	return "error"
}

// TestContractVectors recorre los casos de vectors.json (versión 1.1), igual que el verificador de referencia.
//
//   - De la 1.0 (67): 20 licencias válidas, 17 negativas, 10 de revisión, 13 estados temporales, 4 pruebas de
//     posesión y 3 `.licreq`.
//   - De la 1.1 (109): 8 licencias con funciones, 10 que solo evalúa el cliente, 6 negativas de funciones, 39
//     evaluaciones de funciones, 21 casos del verificador v1.0.0 (18 aceptadas y 3 rechazadas), 1 desbloqueo
//     válido, 23 casos de desbloqueo y 1 caso de reintento (4 pasos).
//   - Los 25 cobros del agregado (`cloud_charges`) son del servidor de licencias: solo se cuentan.
func TestContractVectors(t *testing.T) {
	loaded := loadFixtures(t)
	conflictSteps := 0
	for _, item := range loaded.set.RequestConflicts {
		conflictSteps += len(item.Steps)
	}
	counts := []struct {
		name     string
		got      int
		expected int
	}{
		{"licencias", len(loaded.set.Licenses), 20},
		{"casos negativos", len(loaded.set.Negative), 17},
		{"casos de revisión", len(loaded.set.Revisions), 10},
		{"estados temporales", len(loaded.set.States), 13},
		{"pruebas de posesión", len(loaded.set.Proofs), 4},
		{"solicitudes .licreq", len(loaded.set.Requests), 3},
		{"licencias con funciones", len(loaded.set.FeatureLicenses), 8},
		{"licencias que solo evalúa el cliente", len(loaded.set.FeatureEdgeLicenses), 10},
		{"casos negativos de funciones", len(loaded.set.FeatureNegative), 6},
		{"evaluaciones de funciones", len(loaded.set.FeatureCases), 39},
		{"aceptadas por el verificador v1.0.0", len(loaded.set.Legacy.Accepted), 18},
		{"rechazadas por el verificador v1.0.0", len(loaded.set.Legacy.Rejected), 3},
		{"desbloqueos válidos", len(loaded.set.Unlocks), 1},
		{"casos de desbloqueo", len(loaded.set.UnlockCases), 23},
		{"casos de reintento", len(loaded.set.RequestConflicts), 1},
	}
	total := 0
	for _, count := range counts {
		if count.got != count.expected {
			t.Fatalf("%s: se esperaban %d y hay %d", count.name, count.expected, count.got)
		}
		total += count.got
	}
	if total != 67+109 {
		t.Fatalf("se esperaban %d casos y hay %d", 67+109, total)
	}
	if conflictSteps != 4 {
		t.Fatalf("pasos del caso de reintento: se esperaban 4 y hay %d", conflictSteps)
	}
	if len(loaded.set.CloudCharges) != 25 {
		t.Fatalf("cobros del agregado: se esperaban 25 y hay %d", len(loaded.set.CloudCharges))
	}

	accepted := map[string]*License{}
	t.Run("licencias", func(t *testing.T) {
		// Incluye las de la 1.1 con funciones y las que el servidor nunca firma pero un cliente 1.1 acepta.
		for _, item := range loaded.set.validLicenses() {
			t.Run(item.Name, func(t *testing.T) {
				// Cada licencia la verifica la instalación a la que va: después de una transferencia, la nueva.
				license, err := loaded.verifier("test", item.Installation).Verify(item.JWS, nil)
				if err != nil {
					t.Fatalf("se rechazó: %v", err)
				}
				accepted[item.Name] = license
				checkFixtureContent(t, item, license)
				file, err := os.ReadFile(filepath.Join(fixturesDirectory, "licenses", item.Name+".lic"))
				if err != nil || string(file) != item.JWS {
					t.Fatal("el archivo .lic no coincide")
				}
			})
		}
	})

	t.Run("negativos", func(t *testing.T) {
		// Los de las funciones también: «features.cloud» que no es true y «feature_terms» que falta, es null o es una
		// lista en una licencia 1.1 o posterior.
		negative := append(append([]fixtureNegative{}, loaded.set.Negative...), loaded.set.FeatureNegative...)
		for _, item := range negative {
			t.Run(item.Name, func(t *testing.T) {
				_, err := loaded.verifier(item.Verifier.Environment, item.Verifier.Installation).Verify(item.JWS, nil)
				if code := codeOf(err); code != item.ExpectedError {
					t.Fatalf("se esperaba %s y resultó %s", item.ExpectedError, code)
				}
			})
		}
		// Aunque una versión de producción incluyera por error una llave de pruebas, no la acepta: además de
		// conocer la llave, comprueba que sea de su propio entorno.
		mixed := Verifier{Environment: "production", Keys: loaded.trusted["test"], Installation: loaded.installations["installation-fixture-a"]}
		if _, err := mixed.Verify(loaded.set.Licenses[0].JWS, nil); codeOf(err) != ErrUnknownKid {
			t.Fatalf("una instalación de producción aceptó una llave de pruebas (%s)", codeOf(err))
		}
	})

	t.Run("revisiones", func(t *testing.T) {
		for _, item := range loaded.set.Revisions {
			t.Run(item.Name, func(t *testing.T) {
				var previous *Accepted
				if item.Accepted != nil {
					previous = &Accepted{LicenseID: item.Accepted.LicenseID, Revision: item.Accepted.Revision, SHA256: item.Accepted.SHA256}
				}
				_, err := loaded.verifier("test", item.Installation).Verify(item.JWS, previous)
				if code := codeOf(err); code != item.Expected {
					t.Fatalf("se esperaba %s y resultó %s", item.Expected, code)
				}
			})
		}
	})

	t.Run("estados temporales", func(t *testing.T) {
		for _, item := range loaded.set.States {
			t.Run(item.Name, func(t *testing.T) {
				license, known := accepted[item.License]
				clock, errClock := time.Parse(time.RFC3339Nano, item.LocalClock)
				if !known || errClock != nil {
					t.Fatal("caso mal formado")
				}
				var lastTrusted *time.Time
				if item.LastTrusted != nil {
					parsed, err := time.Parse(time.RFC3339Nano, *item.LastTrusted)
					if err != nil {
						t.Fatal("última hora confiable inválida")
					}
					lastTrusted = &parsed
				}
				if state := TemporalState(license, clock, lastTrusted); string(state) != item.ExpectedState {
					t.Fatalf("se esperaba %s y resultó %s", item.ExpectedState, state)
				}
			})
		}
	})

	t.Run("pruebas de posesión", func(t *testing.T) {
		for _, item := range loaded.set.Proofs {
			t.Run(item.Action, func(t *testing.T) {
				message := ProofMessage(item.Action, item.ChallengeID, item.Nonce, item.ProductID, item.ServerID, item.ActivationID)
				if message != item.Message {
					t.Fatal("el mensaje no coincide")
				}
				publicKey := loaded.installations[item.Installation].PublicKey
				if !VerifyProof(message, item.Proof, publicKey) {
					t.Fatal("la firma no verifica")
				}
				if VerifyProof(message+" ", item.Proof, publicKey) {
					t.Fatal("verifica con otro mensaje")
				}
				// Ed25519 es determinista: la firma de AD-EL POS es exactamente la publicada.
				if SignProof(loaded.privateKeys[item.Installation], message) != item.Proof {
					t.Fatal("la prueba firmada por AD-EL POS no es la publicada")
				}
			})
		}
	})

	t.Run("solicitudes sin internet", func(t *testing.T) {
		for _, item := range loaded.set.Requests {
			t.Run(item.Action, func(t *testing.T) {
				payload, err := VerifyOfflineRequest([]byte(item.EnvelopeJSON))
				if err != nil {
					t.Fatal(err)
				}
				if len(payload) != len(item.Payload) || payload["action"] != item.Action {
					t.Fatal("el contenido no coincide")
				}
				for field, value := range item.Payload {
					if payload[field] != value {
						t.Fatalf("el campo %s no coincide", field)
					}
				}
				file, err := os.ReadFile(filepath.Join(fixturesDirectory, "requests", item.Action+".licreq"))
				if err != nil || string(file) != item.EnvelopeJSON {
					t.Fatal("el archivo .licreq no coincide")
				}
				// Un sobre con la firma de otro contenido no verifica.
				var envelope map[string]string
				if err := json.Unmarshal(file, &envelope); err != nil {
					t.Fatal(err)
				}
				other := loaded.set.Requests[(indexOfRequest(loaded.set.Requests, item.Action)+1)%len(loaded.set.Requests)]
				var otherEnvelope map[string]string
				if err := json.Unmarshal([]byte(other.EnvelopeJSON), &otherEnvelope); err != nil {
					t.Fatal(err)
				}
				envelope["signature_b64u"] = otherEnvelope["signature_b64u"]
				tampered, _ := json.Marshal(envelope)
				if _, err := VerifyOfflineRequest(tampered); err == nil {
					t.Fatal("un .licreq con la firma de otro contenido verifica")
				}
			})
		}
	})

	t.Run("funciones", func(t *testing.T) {
		for _, item := range loaded.set.FeatureCases {
			t.Run(item.Name, func(t *testing.T) {
				license, known := accepted[item.License]
				now, err := time.Parse(time.RFC3339Nano, item.Now)
				if !known || err != nil {
					t.Fatal("caso mal formado")
				}
				result := EvaluateFeature(license, item.Feature, now)
				if result.Active != item.ExpectedActive || result.Reason != item.ExpectedReason {
					t.Fatalf("se esperaba %t (%s) y resultó %t (%s)", item.ExpectedActive, item.ExpectedReason, result.Active, result.Reason)
				}
			})
		}
	})

	t.Run("compatibilidad con la 1.0", func(t *testing.T) {
		// Las licencias 1.1 que acepta el verificador v1.0.0 (la L1 ya instalada) también las acepta este.
		if loaded.set.Legacy.Tag != "v1.0.0" {
			t.Fatalf("etiqueta del verificador anterior: %q", loaded.set.Legacy.Tag)
		}
		for _, name := range loaded.set.Legacy.Accepted {
			if accepted[name] == nil {
				t.Fatalf("%s no es una licencia aceptada", name)
			}
		}
		// Y rechaza las demás por el mismo motivo (incluido un desbloqueo presentado como licencia).
		current := loaded.verifier("test", "installation-fixture-a")
		for _, item := range loaded.set.Legacy.Rejected {
			if _, err := current.Verify(item.JWS, nil); codeOf(err) != item.ExpectedError {
				t.Fatalf("%s: se esperaba %s y resultó %s", item.Name, item.ExpectedError, codeOf(err))
			}
		}
	})

	t.Run("desbloqueos válidos", func(t *testing.T) {
		for _, item := range loaded.set.Unlocks {
			t.Run(item.Name, func(t *testing.T) {
				issuedAt, errIssued := time.Parse(time.RFC3339Nano, item.Content.IssuedAt)
				expiresAt, errExpires := time.Parse(time.RFC3339Nano, item.Content.ExpiresAt)
				if errIssued != nil || errExpires != nil || accepted[item.License] == nil {
					t.Fatal("caso mal formado")
				}
				unlock, err := loaded.verifier("test", item.Installation).VerifyUnlock(item.JWS, accepted[item.License], nil, issuedAt)
				if err != nil {
					t.Fatalf("se rechazó: %v", err)
				}
				// El contenido verificado es el publicado, campo por campo, con la llave que lo firmó.
				content := item.Content
				if unlock.SchemaVersion != content.SchemaVersion || unlock.ProductID != content.ProductID ||
					unlock.Environment != content.Environment || unlock.UnlockID != content.UnlockID ||
					unlock.LicenseID != content.LicenseID || unlock.ActivationID != content.ActivationID ||
					unlock.ServerID != content.ServerID || unlock.InstallationPublicKey != content.InstallationPublicKey ||
					!unlock.IssuedAt.Equal(issuedAt) || !unlock.ExpiresAt.Equal(expiresAt) || unlock.Kid != item.Kid ||
					unlock.SHA256 != item.SHA256 {
					t.Fatalf("el contenido verificado no es el publicado: %+v", unlock)
				}
				if !TrustedTimeAfterUnlock(unlock).Equal(issuedAt) {
					t.Fatal("la última hora confiable después del desbloqueo no es su issued_at")
				}
				file, err := os.ReadFile(filepath.Join(fixturesDirectory, "unlocks", item.Name+".unlock"))
				if err != nil || string(file) != item.JWS {
					t.Fatal("el archivo .unlock no coincide")
				}
			})
		}
	})

	t.Run("casos de desbloqueo", func(t *testing.T) {
		for _, item := range loaded.set.UnlockCases {
			t.Run(item.Name, func(t *testing.T) {
				verifier := loaded.verifier(item.Verifier.Environment, item.Verifier.Installation)
				// Un desbloqueo donde se espera una licencia lo revisa el verificador de licencias: el «typ» cruzado
				// se rechaza en los dos sentidos.
				if item.PresentedAs == "license" {
					if _, err := verifier.Verify(item.JWS, nil); codeOf(err) != item.Expected {
						t.Fatalf("se esperaba %s y resultó %s", item.Expected, codeOf(err))
					}
					return
				}
				if item.PresentedAs != "unlock" || item.LocalClock == nil || item.LastTrusted == nil || item.ExpectedLastTrusted == nil {
					t.Fatal("caso mal formado")
				}
				clock, errClock := time.Parse(time.RFC3339Nano, *item.LocalClock)
				trusted, errTrusted := time.Parse(time.RFC3339Nano, *item.LastTrusted)
				expectedTrusted, errExpected := time.Parse(time.RFC3339Nano, *item.ExpectedLastTrusted)
				if errClock != nil || errTrusted != nil || errExpected != nil {
					t.Fatal("caso mal formado")
				}
				// La licencia aceptada más reciente de la instalación, si tiene una.
				var latest *License
				if item.LatestLicense != nil {
					latest = accepted[*item.LatestLicense]
					if latest == nil {
						t.Fatalf("licencia desconocida %s", *item.LatestLicense)
					}
				}
				used := map[string]bool{}
				for _, id := range item.UsedUnlockIDs {
					used[id] = true
				}
				unlock, err := verifier.VerifyUnlock(item.JWS, latest, used, clock)
				if codeOf(err) != item.Expected {
					t.Fatalf("se esperaba %s y resultó %s", item.Expected, codeOf(err))
				}
				// Aceptado, la última hora confiable pasa a ser su issued_at, aunque sea menor. Rechazado, no cambia.
				after := trusted
				if unlock != nil {
					after = TrustedTimeAfterUnlock(unlock)
				}
				if !after.Equal(expectedTrusted) {
					t.Fatalf("la última hora confiable quedó en %s", after.Format(time.RFC3339Nano))
				}
			})
		}
	})

	t.Run("reintentos", func(t *testing.T) {
		// Los pasos de un reintento (§8.7): las pruebas de posesión son las que AD-EL POS firma y el mismo request_id
		// con otro desafío espera 409 REQUEST_CONFLICT. Lo que hace el servidor lo comprueba el simulador
		// (licensetest) y, en el cliente, la Fase D.
		for _, item := range loaded.set.RequestConflicts {
			t.Run(item.Name, func(t *testing.T) {
				first, second := item.Steps[0], item.Steps[1]
				if first.Request.RequestID != second.Request.RequestID || first.Challenge.ChallengeID == second.Challenge.ChallengeID {
					t.Fatal("los dos primeros pasos deben compartir request_id con otro desafío")
				}
				if second.ExpectedStatus != 409 || second.ExpectedError == nil || second.ExpectedError.Code != CodeRequestConflict ||
					second.ExpectedError.RequestID != second.Request.RequestID {
					t.Fatal("el segundo paso debe esperar 409 REQUEST_CONFLICT con su request_id")
				}
				installation := loaded.installations[item.Installation]
				for index, step := range item.Steps {
					request := step.Request
					message := ProofMessage(item.Action, request.ChallengeID, step.Challenge.Nonce, request.ProductID, request.ServerID, nil)
					if request.ChallengeID != step.Challenge.ChallengeID || message != step.ProofMessage {
						t.Fatalf("paso %d: el mensaje no coincide", index)
					}
					if !VerifyProof(message, request.Proof, installation.PublicKey) {
						t.Fatalf("paso %d: la prueba de posesión no verifica", index)
					}
					if SignProof(loaded.privateKeys[item.Installation], message) != request.Proof {
						t.Fatalf("paso %d: la prueba firmada por AD-EL POS no es la publicada", index)
					}
					// El desafío de la 1.1 trae server_time, en el formato de la §3.
					if _, err := time.Parse(time.RFC3339Nano, step.Challenge.ServerTime); err != nil || !instantPattern.MatchString(step.Challenge.ServerTime) {
						t.Fatalf("paso %d: server_time del desafío inválido", index)
					}
				}
			})
		}
	})
}

func indexOfRequest(requests []fixtureRequest, action string) int {
	for index, item := range requests {
		if item.Action == action {
			return index
		}
	}
	return -1
}

// checkFixtureContent compara la licencia verificada con el contenido publicado en los archivos de prueba.
func checkFixtureContent(t *testing.T, item fixtureLicense, license *License) {
	t.Helper()
	var expected struct {
		LicenseID       string  `json:"license_id"`
		LicenseType     string  `json:"license_type"`
		BillingPeriod   *string `json:"billing_period"`
		LicenseStatus   string  `json:"license_status"`
		StatusReason    *string `json:"status_reason"`
		LicenseRevision int64   `json:"license_revision"`
		ExpiresAt       *string `json:"expires_at"`
		GraceDays       int64   `json:"grace_days"`
		Plan            struct {
			PlanID string `json:"plan_id"`
			Custom bool   `json:"custom"`
		} `json:"plan"`
		Limits struct {
			CashRegisters   int `json:"cash_registers"`
			OrderTakers     int `json:"order_takers"`
			KitchenDisplays int `json:"kitchen_displays"`
		} `json:"limits"`
		SchemaVersion string                     `json:"schema_version"`
		Features      map[string]bool            `json:"features"`
		FeatureTerms  map[string]json.RawMessage `json:"feature_terms"`
	}
	if err := json.Unmarshal(item.Content, &expected); err != nil {
		t.Fatal("contenido publicado ilegible")
	}
	// En la 1.0, «feature_terms» se trata como vacío aunque llegue.
	expectedTerms := len(expected.FeatureTerms)
	if expected.SchemaVersion == "1.0" {
		expectedTerms = 0
	}
	same := expected.LicenseID == license.LicenseID &&
		expected.LicenseType == license.LicenseType &&
		equalText(expected.BillingPeriod, license.BillingPeriod) &&
		expected.LicenseStatus == license.LicenseStatus &&
		equalText(expected.StatusReason, license.StatusReason) &&
		expected.LicenseRevision == license.LicenseRevision &&
		expected.GraceDays == license.GraceDays &&
		expected.Plan.PlanID == license.Plan.PlanID &&
		expected.Plan.Custom == license.Plan.Custom &&
		expected.Limits.CashRegisters == license.Limits.CashRegisters &&
		expected.Limits.OrderTakers == license.Limits.OrderTakers &&
		expected.Limits.KitchenDisplays == license.Limits.KitchenDisplays &&
		len(expected.Features) == len(license.Features) &&
		expectedTerms == len(license.FeatureTerms) &&
		expected.SchemaVersion == license.SchemaVersion &&
		item.SHA256 == license.SHA256
	for feature := range expected.Features {
		same = same && license.Features[feature]
	}
	// Una condición bien formada conserva exactamente lo firmado (lo que mostrará «Reportes en línea»).
	for name, term := range license.FeatureTerms {
		if !term.WellFormed {
			continue
		}
		var signed struct {
			Source    string `json:"source"`
			Until     string `json:"until"`
			GraceDays int64  `json:"grace_days"`
		}
		until, err := time.Time{}, json.Unmarshal(expected.FeatureTerms[name], &signed)
		if err == nil {
			until, err = time.Parse(time.RFC3339Nano, signed.Until)
		}
		same = same && err == nil && term.Source == signed.Source && term.Until.Equal(until) && term.GraceDays == signed.GraceDays
	}
	if (expected.ExpiresAt == nil) != (license.ExpiresAt == nil) {
		same = false
	}
	if expected.ExpiresAt != nil && license.ExpiresAt != nil {
		parsed, err := time.Parse(time.RFC3339Nano, *expected.ExpiresAt)
		same = same && err == nil && parsed.Equal(*license.ExpiresAt)
	}
	if !same {
		t.Fatalf("el contenido verificado no es el publicado (%s r%d)", license.LicenseID, license.LicenseRevision)
	}
}

func equalText(left, right *string) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}
