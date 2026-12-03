//go:build !adelpos_production

package licensetest

import (
	"errors"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensing"
)

// IssueUnlock firma un .unlock que la verificación del contrato (§9.3) acepta para esa instalación y su licencia, y
// fabrica cada caso de rechazo con su motivo.
func TestIssueUnlockCases(t *testing.T) {
	fixtures := loadVectors(t)
	installation := fixtures.Installations["installation-fixture-a"]
	now := time.Date(2026, 12, 2, 18, 0, 0, 0, time.UTC)
	jws, err := fixtures.Issue(IssueOptions{ServerID: installation.ServerID, PublicKey: installation.PublicKey, IssuedAt: now.Add(-time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	license := verifyFor(t, fixtures, installation, jws)
	verifier := licensing.Verifier{
		Environment:  "test",
		Keys:         fixtures.Trust().Keys,
		Installation: licensing.Installation{ServerID: installation.ServerID, PublicKey: installation.PublicKey},
	}
	base := UnlockOptions{
		ServerID: installation.ServerID, PublicKey: installation.PublicKey, LicenseID: license.LicenseID,
		ActivationID: license.ActivationID, Now: now,
	}
	codeOf := func(err error) string {
		var rejected *licensing.VerifyError
		if err == nil {
			return "accepted"
		}
		if errors.As(err, &rejected) {
			return rejected.Code
		}
		return err.Error()
	}
	expected := map[string]string{
		UnlockValid:             "accepted",
		UnlockOtherInstallation: licensing.ErrOtherInstallation,
		UnlockOtherActivation:   licensing.ErrOtherActivation,
		UnlockExpired:           licensing.ErrUnlockExpired,
		UnlockUntrustedKey:      licensing.ErrUnknownKid,
		UnlockAltered:           licensing.ErrInvalidSignature,
		UnlockInvalidContent:    licensing.ErrInvalidContent,
	}
	if len(expected) != len(UnlockCases) {
		t.Fatal("falta un caso en la prueba")
	}
	for _, kase := range UnlockCases {
		options := base
		options.Case = kase
		issued, err := fixtures.IssueUnlock(options)
		if err != nil {
			t.Fatalf("%s: %v", kase, err)
		}
		_, verifyErr := verifier.VerifyUnlock(issued.JWS, license, nil, now)
		if code := codeOf(verifyErr); code != expected[kase] || issued.Expected != code {
			t.Fatalf("%s: la verificación dio %s y el emisor dijo %s (se esperaba %s)", kase, code, issued.Expected, expected[kase])
		}
	}

	// El válido: su contenido, su vigencia de 24 horas y, una vez usado, «ya se usó».
	options := base
	options.UnlockID = "77777777-7777-4777-8777-7777777777aa"
	valid, err := fixtures.IssueUnlock(options)
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := verifier.VerifyUnlock(valid.JWS, license, nil, now)
	if err != nil || unlock.UnlockID != options.UnlockID || !unlock.IssuedAt.Equal(now) || !unlock.ExpiresAt.Equal(now.Add(24*time.Hour)) ||
		!valid.IssuedAt.Equal(now) || unlock.Kid != DefaultKid {
		t.Fatalf("válido: %+v %v", unlock, err)
	}
	if _, err := verifier.VerifyUnlock(valid.JWS, license, map[string]bool{options.UnlockID: true}, now); codeOf(err) != licensing.ErrUnlockReused {
		t.Fatalf("repetido: %s", codeOf(err))
	}
	// Firmado para dentro de una hora: con la hora local de ahora todavía no vale.
	options.IssuedAt = now.Add(time.Hour)
	if early, err := fixtures.IssueUnlock(options); err != nil || early.Expected != licensing.ErrUnlockNotYetValid {
		t.Fatalf("antes de tiempo: %+v %v", early, err)
	}
	// Sin la licencia de la instalación no se firma nada, y un caso desconocido tampoco.
	if _, err := fixtures.IssueUnlock(UnlockOptions{ServerID: installation.ServerID, PublicKey: installation.PublicKey}); err == nil {
		t.Fatal("se firmó sin licencia")
	}
	options = base
	options.Case = "otro"
	if _, err := fixtures.IssueUnlock(options); err == nil {
		t.Fatal("se aceptó un caso desconocido")
	}
}
