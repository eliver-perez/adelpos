//go:build !adelpos_production

package licensetest

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"local/ad-el-pos/server/internal/licensing"
)

// Emisor de desbloqueos de hora de prueba (contrato v1.1.1 §9.3, etapa L2): un archivo «.unlock» firmado con una llave
// de vectors.json para una instalación y su licencia aceptada más reciente, como el que genera el propietario en el
// panel de licencias. También fabrica los casos que AD-EL POS debe rechazar (UnlockCases). Nunca usa una llave real.

// Casos de un desbloqueo de prueba. El primero es válido; los demás se rechazan con el motivo indicado.
const (
	UnlockValid             = "valid"
	UnlockOtherInstallation = "other-installation" // otra computadora: other_installation
	UnlockOtherActivation   = "other-activation"   // otra activación de la licencia: other_activation
	UnlockExpired           = "expired"            // firmado hace 25 horas: unlock_expired
	UnlockUntrustedKey      = "untrusted-key"      // firmado con una llave que nadie conoce: unknown_kid
	UnlockAltered           = "altered"            // contenido cambiado después de firmar: invalid_signature
	UnlockInvalidContent    = "invalid-content"    // bien firmado, con un campo de más («motivo»): invalid_content
)

// UnlockCases son los casos que acepta IssueUnlock, en orden.
var UnlockCases = []string{
	UnlockValid, UnlockOtherInstallation, UnlockOtherActivation, UnlockExpired, UnlockUntrustedKey, UnlockAltered,
	UnlockInvalidContent,
}

// untrustedKid es el kid de la llave que ninguna instalación de prueba conoce.
const untrustedKid = "adelpos-test-no-confiable"

// UnlockOptions es el contenido del desbloqueo. Lo que queda en cero toma el valor por omisión.
type UnlockOptions struct {
	// Kid es la llave de firma de prueba (por omisión, adelpos-test-fixture-a).
	Kid string
	// ServerID y PublicKey son los de la instalación; LicenseID y ActivationID, los de su licencia aceptada más
	// reciente.
	ServerID     string
	PublicKey    string
	LicenseID    string
	ActivationID string
	// UnlockID (por omisión, uno nuevo).
	UnlockID string
	// IssuedAt es la hora del servidor al firmar (por omisión, Now; en el caso «expired», Now − 25 h). ExpiresAt, por
	// omisión, IssuedAt + 24 h.
	IssuedAt  time.Time
	ExpiresAt time.Time
	// Case es uno de UnlockCases (vacío: válido).
	Case string
	// Now es la hora local con que se calcula Expected (por omisión, time.Now).
	Now time.Time
}

// IssuedUnlock es un desbloqueo firmado.
type IssuedUnlock struct {
	// JWS es el contenido del archivo «.unlock».
	JWS       string
	UnlockID  string
	IssuedAt  time.Time
	ExpiresAt time.Time
	// Expected es lo que respondería la verificación de la §9.3 (licensing.VerifyUnlock) en esa instalación, con su
	// licencia y la hora local Now: «accepted» o el motivo del rechazo.
	Expected string
}

// unlockContent es el contenido de la §9.3, con los campos en su orden.
type unlockContent struct {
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
}

// IssueUnlock firma un desbloqueo de hora de prueba y calcula qué respondería la verificación del contrato.
func (fixtures Fixtures) IssueUnlock(options UnlockOptions) (IssuedUnlock, error) {
	if options.ServerID == "" || options.PublicKey == "" || options.LicenseID == "" || options.ActivationID == "" {
		return IssuedUnlock{}, errors.New("faltan la instalación (server_id y llave pública) o su licencia (license_id y activation_id)")
	}
	kase := options.Case
	if kase == "" {
		kase = UnlockValid
	}
	known := false
	for _, candidate := range UnlockCases {
		known = known || candidate == kase
	}
	if !known {
		return IssuedUnlock{}, errors.New("caso desconocido: usa " + strings.Join(UnlockCases, ", "))
	}
	now := options.Now
	if now.IsZero() {
		now = time.Now()
	}
	issued := options.IssuedAt
	if issued.IsZero() {
		issued = now
		if kase == UnlockExpired {
			issued = now.Add(-25 * time.Hour)
		}
	}
	expires := options.ExpiresAt
	if expires.IsZero() {
		expires = issued.Add(24 * time.Hour)
	}
	content := unlockContent{
		SchemaVersion:         "1.1",
		ProductID:             licensing.ProductID,
		Environment:           "test",
		UnlockID:              options.UnlockID,
		LicenseID:             options.LicenseID,
		ActivationID:          options.ActivationID,
		ServerID:              options.ServerID,
		InstallationPublicKey: options.PublicKey,
		IssuedAt:              instant(issued),
		ExpiresAt:             instant(expires),
	}
	if content.UnlockID == "" {
		content.UnlockID = NewUUID()
	}
	switch kase {
	case UnlockOtherInstallation:
		content.ServerID, content.InstallationPublicKey = NewUUID(), encode(randomPublicKey())
	case UnlockOtherActivation:
		content.ActivationID = NewUUID()
	}
	raw, err := json.Marshal(content)
	if err != nil {
		return IssuedUnlock{}, err
	}
	if kase == UnlockInvalidContent {
		// Un campo que el contrato no tiene (el archivo nunca trae el motivo, L2-D4): se rechaza aunque la firma valga.
		var fields map[string]any
		_ = json.Unmarshal(raw, &fields)
		fields["motivo"] = "Prueba de un campo de más"
		raw, _ = json.Marshal(fields)
	}
	kid := options.Kid
	if kid == "" {
		kid = DefaultKid
	}
	var jws string
	if kase == UnlockUntrustedKey {
		_, private, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return IssuedUnlock{}, err
		}
		jws = signCompact(private, untrustedKid, licensing.UnlockJWSType, raw)
	} else if jws, err = fixtures.SignUnlockJWS(kid, raw); err != nil {
		return IssuedUnlock{}, err
	}
	if kase == UnlockAltered {
		// Alguien cambió el vencimiento a mano para alargarlo: el contenido ya no es el firmado.
		changed := content
		changed.ExpiresAt = instant(expires.AddDate(0, 0, 30))
		alteredRaw, _ := json.Marshal(changed)
		segments := strings.Split(jws, ".")
		jws = segments[0] + "." + encode(alteredRaw) + "." + segments[2]
	}
	verifier := licensing.Verifier{
		Environment:  "test",
		Keys:         fixtures.trustedKeys(),
		Installation: licensing.Installation{ServerID: options.ServerID, PublicKey: options.PublicKey},
	}
	latest := &licensing.License{LicenseID: options.LicenseID, ActivationID: options.ActivationID}
	expected := "accepted"
	if _, err := verifier.VerifyUnlock(jws, latest, nil, now); err != nil {
		var rejected *licensing.VerifyError
		if !errors.As(err, &rejected) {
			return IssuedUnlock{}, err
		}
		expected = rejected.Code
	}
	// Un desbloqueo válido con sus fechas por omisión siempre pasa: si no, un dato de la instalación está mal (por
	// ejemplo, un license_id que no es un UUID en minúsculas).
	if kase == UnlockValid && expected != "accepted" && options.IssuedAt.IsZero() && options.ExpiresAt.IsZero() {
		return IssuedUnlock{}, errors.New("el desbloqueo no pasa la verificación del contrato: " + expected)
	}
	// Las fechas tal como se firmaron (seis decimales, §3).
	return IssuedUnlock{
		JWS:       jws,
		UnlockID:  content.UnlockID,
		IssuedAt:  issued.UTC().Truncate(time.Microsecond),
		ExpiresAt: expires.UTC().Truncate(time.Microsecond),
		Expected:  expected,
	}, nil
}
