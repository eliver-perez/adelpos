package administration

import (
	"strings"
	"testing"

	"local/ad-el-pos/server/internal/licensing"
)

// Etapa L2, Fase D: lo que la API de AD-EL POS hace con los cambios del contrato de licencias v1.1.1 (§6 y §8.7).

// 409 REQUEST_CONFLICT del servidor de licencias (§8.7, B9) llega a las terminales con el código y el texto propios de
// AD-EL POS (LICENSE_SERVER_ERROR, 502, con details.server_code), nunca con el message del servidor de licencias, que
// el cliente ni siquiera conserva. «Inténtalo de nuevo» es una operación nueva: otro desafío con otro request_id.
func TestRequestConflictKeepsItsOwnText(t *testing.T) {
	fault := licenseFault(&licensing.ServerError{Code: licensing.CodeRequestConflict, HTTPStatus: 409})
	if fault.Status != 502 || fault.Code != "LICENSE_SERVER_ERROR" {
		t.Fatalf("REQUEST_CONFLICT: %d %s", fault.Status, fault.Code)
	}
	details, ok := fault.Details.(map[string]string)
	if !ok || details["server_code"] != licensing.CodeRequestConflict || len(details) != 1 {
		t.Fatalf("details de REQUEST_CONFLICT: %#v", fault.Details)
	}
	if fault.Message != "El servidor de licencias rechazó la operación. Inténtalo de nuevo; si sigue igual, comunícate con soporte." ||
		strings.Contains(fault.Message, "request_id") {
		t.Fatalf("texto de REQUEST_CONFLICT: %q", fault.Message)
	}
}
