package administration

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensing"
)

// Revisión independiente de la etapa L2: el rechazo de un archivo de desbloqueo (LICENSE_UNLOCK_INVALID) no publica nada
// del archivo ni de la instalación. Aunque el gestor entregue el contenido firmado para la auditoría (por ejemplo, un
// archivo de otra computadora o ya usado), la respuesta solo lleva el motivo agrupado (L2-D8) y un mensaje en lenguaje
// sencillo, sin identificadores, horas, llaves ni el motivo exacto del verificador. Lo demás queda solo en la auditoría
// (license.time_unlock_rejected).
func TestReviewL2UnlockRejectionsLeakNothing(t *testing.T) {
	signed := &licensing.Unlock{
		SchemaVersion: "1.1", ProductID: licensing.ProductID, Environment: "test",
		UnlockID: "77777777-7777-4777-8777-000000000701", LicenseID: "10000000-0000-4000-8000-000000000101",
		ActivationID: "30000000-0000-4000-8000-000000000101", ServerID: "22222222-2222-4222-8222-222222222222",
		InstallationPublicKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
		IssuedAt:              time.Date(2026, 11, 30, 18, 0, 0, 0, time.UTC),
		ExpiresAt:             time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC),
		Kid:                   "adelpos-test-fixture-a", SHA256: strings.Repeat("ab", 32),
	}
	reasons := map[string]string{
		licensing.UnlockReasonAltered:           licensing.ErrInvalidSignature,
		licensing.UnlockReasonUntrustedKey:      licensing.ErrUnknownKid,
		licensing.UnlockReasonOtherInstallation: licensing.ErrOtherInstallation,
		licensing.UnlockReasonOtherLicense:      licensing.ErrOtherActivation,
		licensing.UnlockReasonNotActivated:      licensing.ErrOtherActivation,
		licensing.UnlockReasonNotYetValid:       licensing.ErrUnlockNotYetValid,
		licensing.UnlockReasonExpired:           licensing.ErrUnlockExpired,
		licensing.UnlockReasonUsed:              licensing.ErrUnlockReused,
	}
	identifiers := regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}|\d{4}-\d{2}-\d{2}|adelpos-|[0-9a-f]{16}`)
	for reason, code := range reasons {
		err := timeUnlockFault(&licensing.UnlockError{Code: code, Reason: reason, Unlock: signed})
		var fault *Fault
		if !errors.As(err, &fault) || fault.Status != 400 || fault.Code != timeUnlockInvalidCode {
			t.Fatalf("%s: %v", reason, err)
		}
		public, _ := json.Marshal(map[string]any{"code": fault.Code, "message": fault.Message, "details": fault.Details})
		var published struct {
			Message string         `json:"message"`
			Details map[string]any `json:"details"`
		}
		if err := json.Unmarshal(public, &published); err != nil {
			t.Fatal(err)
		}
		if len(published.Details) != 1 || published.Details["reason"] != reason {
			t.Fatalf("%s: solo el motivo agrupado: %s", reason, public)
		}
		if published.Message != timeUnlockMessages[reason] || identifiers.MatchString(string(public)) ||
			strings.Contains(string(public), code) && code != reason {
			t.Fatalf("%s: la respuesta publica datos del archivo o el motivo exacto: %s", reason, public)
		}
	}
	// Un motivo desconocido se publica como «alterado», nunca con su texto.
	err := timeUnlockFault(&licensing.UnlockError{Code: "otro", Reason: "otro", Unlock: signed})
	var fault *Fault
	if !errors.As(err, &fault) || fault.Message != timeUnlockMessages[licensing.UnlockReasonAltered] {
		t.Fatalf("motivo desconocido: %v", err)
	}
}
