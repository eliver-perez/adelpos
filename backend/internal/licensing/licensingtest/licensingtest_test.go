package licensingtest

import (
	"errors"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensing"
)

// Las licencias de prueba son del contrato v1.1.1 (1.1 con «feature_terms», o 1.0) y los desbloqueos de SignUnlock
// pasan la verificación de la §9.3 para esa instalación, o se rechazan con el motivo de cada caso.
func TestFixtureSignsContractV11(t *testing.T) {
	fixture := New(t, nil)
	verifier := licensing.Verifier{Environment: "test", Keys: fixture.Trust.Keys, Installation: fixture.Installation}
	now := fixture.Clock.Now()
	verify := func(claims Claims) *licensing.License {
		t.Helper()
		license, err := verifier.Verify(fixture.Sign(claims), nil)
		if err != nil {
			t.Fatalf("%+v: %v", claims, err)
		}
		return license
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

	plain := verify(Perpetual(3, 3, 3))
	if plain.SchemaVersion != "1.1" || plain.FeatureTerms == nil || len(plain.FeatureTerms) != 0 {
		t.Fatalf("sin funciones: %+v", plain)
	}
	withCloud := Subscription(now.AddDate(0, 1, 0), 3, 3, 3)
	withCloud.Cloud = &Cloud{Source: licensing.FeatureSourceAddon, Until: now.Add(48 * time.Hour), GraceDays: 5}
	if result := licensing.EvaluateFeature(verify(withCloud), licensing.FeatureCloud, now); !result.Active || result.Reason != licensing.FeatureActive {
		t.Fatalf("con cloud: %+v", result)
	}
	legacy := withCloud
	legacy.SchemaVersion = "1.0"
	if result := licensing.EvaluateFeature(verify(legacy), licensing.FeatureCloud, now); result.Active || result.Reason != licensing.FeatureWithoutTerms {
		t.Fatalf("1.0 con cloud: %+v", result)
	}

	latest := verify(Perpetual(3, 3, 3))
	if latest.LicenseID != LicenseID || latest.ActivationID != ActivationID {
		t.Fatalf("licencia: %s %s", latest.LicenseID, latest.ActivationID)
	}
	cases := []struct {
		name     string
		claims   UnlockClaims
		expected string
	}{
		{"válido", UnlockClaims{}, "accepted"},
		{"otra computadora", UnlockClaims{ServerID: "66666666-6666-4666-8666-666666666666"}, licensing.ErrOtherInstallation},
		{"otra activación", UnlockClaims{ActivationID: "30000000-0000-4000-8000-0000000000c2"}, licensing.ErrOtherActivation},
		{"vencido", UnlockClaims{IssuedAt: now.Add(-25 * time.Hour)}, licensing.ErrUnlockExpired},
		{"llave no confiable", UnlockClaims{Untrusted: true}, licensing.ErrUnknownKid},
	}
	for _, item := range cases {
		unlock, err := verifier.VerifyUnlock(fixture.SignUnlock(item.claims), latest, nil, now)
		if codeOf(err) != item.expected {
			t.Fatalf("%s: se esperaba %s y resultó %s", item.name, item.expected, codeOf(err))
		}
		if unlock != nil && (!unlock.IssuedAt.Equal(now) || !unlock.ExpiresAt.Equal(now.Add(24*time.Hour))) {
			t.Fatalf("%s: fechas %s %s", item.name, unlock.IssuedAt, unlock.ExpiresAt)
		}
	}
	// Cada desbloqueo trae un unlock_id distinto, salvo que se pida uno.
	first, err := verifier.VerifyUnlock(fixture.SignUnlock(UnlockClaims{}), latest, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := verifier.VerifyUnlock(fixture.SignUnlock(UnlockClaims{}), latest, map[string]bool{first.UnlockID: true}, now)
	if err != nil || second.UnlockID == first.UnlockID {
		t.Fatalf("unlock_id repetido: %v", err)
	}
	fixed := UnlockClaims{UnlockID: first.UnlockID}
	if _, err := verifier.VerifyUnlock(fixture.SignUnlock(fixed), latest, map[string]bool{first.UnlockID: true}, now); codeOf(err) != licensing.ErrUnlockReused {
		t.Fatalf("repetido: %s", codeOf(err))
	}
}
