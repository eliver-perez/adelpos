package administration

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync"
	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/licensing"
)

// Etapa N1, revisión G2-O2: una firma para la nube negada por el par o por el formato ya no responde
// 503 LICENSE_SERVER_UNAVAILABLE («No se pudo completar la operación de la licencia»): tiene su propio código CLOUD_*.
// Las negativas de la identidad siguen con los códigos de la licencia (los mismos que impiden usarla).
func TestCloudFaultForSignatureRefusals(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
		reason string
	}{
		{licensing.ErrCloudPairMismatch, 409, "CLOUD_IDENTITY_CHANGED", "pair_mismatch"},
		{licensing.ErrNotCloudMessage, 500, "CLOUD_SIGNATURE_FAILED", "not_cloud_message"},
		{errors.New("otra negativa de la firma"), 500, "CLOUD_SIGNATURE_FAILED", "unexpected"},
		{licensing.ErrCopiedInstallation, 409, "LICENSE_INSTALLATION_COPIED", ""},
		{licensing.ErrMachineUnverified, 503, "IDENTITY_UNAVAILABLE", "machine_unverified"},
		{licensing.ErrIdentityUnavailable, 503, "IDENTITY_UNAVAILABLE", "identity"},
	}
	for _, testCase := range cases {
		// Como llega a las rutas: envuelto por el cliente de la nube y, a veces, con más contexto.
		for _, err := range []error{
			&client.SignatureError{Err: testCase.err},
			fmt.Errorf("vincular: %w", &client.SignatureError{Err: testCase.err}),
		} {
			fault := cloudFault(err)
			if fault.Status != testCase.status || fault.Code != testCase.code {
				t.Errorf("%v: %d %s, se esperaba %d %s", testCase.err, fault.Status, fault.Code, testCase.status, testCase.code)
				continue
			}
			if fault.Code == "LICENSE_SERVER_UNAVAILABLE" || fault.Message == "" {
				t.Errorf("%v: %+v", testCase.err, fault)
			}
			reason := ""
			if details, ok := fault.Details.(map[string]string); ok {
				reason = details["reason"]
			}
			if reason != testCase.reason {
				t.Errorf("%v: details.reason %q, se esperaba %q", testCase.err, reason, testCase.reason)
			}
		}
	}
}

// Etapa N3, revisión R-12: durante una espera del host (la nube pidió esperar con Retry-After), la ruta responde
// siempre 429 CLOUD_BUSY con lo que falta, también si la espera vino de un 503 unavailable (cloud_code lo dice).
func TestCloudFaultForAHostBusyWait(t *testing.T) {
	for _, code := range []string{client.CodeRateLimited, client.CodeUnavailable, client.CodeInternalError} {
		cloud := &client.APIError{HTTPStatus: 503, Code: code, Message: "Texto de la nube.", Retryable: true,
			RetryAfter: 42 * time.Second}
		fault := cloudFault(fmt.Errorf("envuelto: %w", &cloudsync.HostBusyError{RetryAfter: 42 * time.Second, Cloud: cloud}))
		details, _ := fault.Details.(map[string]any)
		if fault.Status != 429 || fault.Code != "CLOUD_BUSY" || fault.Message != "Texto de la nube." ||
			details["retry_after_seconds"] != 42 || details["cloud_code"] != code {
			t.Errorf("%s: %+v", code, fault)
		}
	}
	// Sin la espera, un 503 sigue siendo CLOUD_UNAVAILABLE.
	if fault := cloudFault(&client.APIError{HTTPStatus: 503, Code: client.CodeUnavailable, Retryable: true}); fault.Code != "CLOUD_UNAVAILABLE" {
		t.Errorf("503 sin espera: %+v", fault)
	}
}
