package cloudsync

import (
	"context"
	"errors"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensing"
)

// Etapa N1, revisión G2-O2: una firma negada que no es de la identidad (licensing.ErrCloudPairMismatch, porque la
// identidad cambió a media operación, o licensing.ErrNotCloudMessage, un error del programa) no se presenta como «La
// identidad de esta computadora no está disponible»: el estado no pasa a «identity» y last_error y remote_error llevan
// su propio código (identity_changed o signature_failed), lo mismo que responden las rutas cloud/*. No sale ningún lote.

// refusingSigner es el gestor real con SignCloud negado: SigningProblem y CloudIdentity siguen bien, como cuando la
// identidad cambia entre pedir el desafío y firmar.
type refusingSigner struct {
	*licensing.Manager
	err error
}

func (signer refusingSigner) SignCloud([]byte) (licensing.CloudSignature, error) {
	return licensing.CloudSignature{}, signer.err
}

func TestSignatureRefusedForOtherReasons(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		code    string
		message string
	}{
		{"la identidad cambió", licensing.ErrCloudPairMismatch, "identity_changed", MessageIdentityChanged},
		{"no es un mensaje de la nube", licensing.ErrNotCloudMessage, "signature_failed", MessageSignatureFailed},
		{"otra negativa", errors.New("otra negativa de la firma"), "signature_failed", MessageSignatureFailed},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			h := newHarness(t, 0)
			h.link()
			h.engine.SetLiveToBuild(1)
			service := New(Options{Engine: h.engine, License: refusingSigner{Manager: h.manager, err: testCase.err},
				LinkFile: h.linkFile, AppVersion: "0.20.0", TestMode: true, Now: h.clock.Now,
				RequestTimeout: 5 * time.Second, store: h.store, locker: h.locker})
			service.Cycle(context.Background())
			if batches := h.cloud.Batches(); len(batches) != 0 {
				t.Fatalf("con la firma negada salieron lotes: %d", len(batches))
			}
			state := h.store.get()
			if state.LastErrorCode != testCase.code || state.LastErrorMessage != testCase.message {
				t.Fatalf("último error guardado: %q %q", state.LastErrorCode, state.LastErrorMessage)
			}
			view, err := service.Status(context.Background(), true)
			if err != nil {
				t.Fatal(err)
			}
			if view.State == StateIdentity || view.Identity != nil {
				t.Fatalf("se presentó como un problema de la identidad: %s %+v", view.State, view.Identity)
			}
			if view.LastError == nil || view.LastError.Code != testCase.code || view.LastError.Message != testCase.message {
				t.Fatalf("last_error: %+v", view.LastError)
			}
			if view.Remote != nil || view.RemoteError == nil || view.RemoteError.Code != testCase.code ||
				view.RemoteError.Message != testCase.message {
				t.Fatalf("remote_error: %+v (remote %v)", view.RemoteError, view.Remote != nil)
			}
		})
	}
}

// Las negativas de la identidad siguen siendo «identity», con el texto de identityView.
func TestSignatureProblemOfTheIdentity(t *testing.T) {
	for _, problem := range []error{licensing.ErrCopiedInstallation, licensing.ErrMachineUnverified, licensing.ErrIdentityUnavailable} {
		code, message := signatureProblem(problem)
		if code != "identity" || message != identityView(problem).Message {
			t.Errorf("%v: %s %q", problem, code, message)
		}
	}
}
