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

// La tabla de la §6 del contrato v1.1.1 contra la de AD-EL POS, operación por operación (las celdas de los seis estados
// las prueba licensing.TestOperationTableOfTheContract; aquí, la columna nueva «Hora no confiable», B4). En AD-EL POS ese
// estado es la protección de la hora (clock.blocked y 409 SYSTEM_CLOCK_INVALID, L2-D6 y D-5), que la puerta revisa
// primero en toda operación que registra con fecha (Dated): así tiene prioridad sobre los demás estados.
//
//   - «No» en crear pedidos, cobrar (también: B4), cancelar y descontar, abrir y cerrar turno y la administración: toda
//     operación de esas filas registra con fecha.
//   - «Sí» en reportes, historial y respaldos y en la licencia: ninguna registra con fecha. También «Importar un
//     desbloqueo de hora» (§9.3, fila nueva): toda ruta license/*, también la del .unlock de la Fase B, es la fila de la
//     licencia, se permite en todos los estados y pasa la puerta con la hora no confiable.
//   - «KDS: mostrar pedidos ya enviados»: «Sí» para mostrar (las lecturas, entrar a Preparación y conectar la pantalla
//     de cocina); marcar y avanzar registran con fecha y esperan a que se corrija la hora (L1-D14).
func TestUntrustedClockColumnOfTheContract(t *testing.T) {
	all := append(append(bridgeRoutes(t), contractRoutes(t)...), localRoutes...)
	blocked := map[licensing.Row]bool{
		licensing.RowCapture: true, licensing.RowCaptured: true, licensing.RowOpenShift: true, licensing.RowCloseShift: true,
		licensing.RowAdministration: true, licensing.RowUnknownWrite: true,
	}
	allowed := map[licensing.Row]bool{
		licensing.RowRecords: true, licensing.RowLicense: true, licensing.RowAlways: true, licensing.RowStartup: true,
	}
	for _, item := range all {
		operation := licensing.ClassifyOperation(item.method, item.route)
		key := item.method + " " + item.route + " (" + item.source + ")"
		switch {
		case blocked[operation.Row] && !operation.Dated:
			t.Errorf("%s es %s y pasaría con la hora no confiable", key, operation.Row)
		case allowed[operation.Row] && operation.Dated:
			t.Errorf("%s es %s y se bloquearía con la hora no confiable", key, operation.Row)
		case operation.Row == licensing.RowKitchen:
			shows := item.method == "GET" || item.route == "kitchen/display-mode" || item.route == "kitchen-display/connect"
			if shows == operation.Dated {
				t.Errorf("%s: mostrar sigue con la hora no confiable y marcar no (fecha: %v)", key, operation.Dated)
			}
		}
		if strings.HasPrefix(item.route, "license/") && (operation.Row != licensing.RowLicense || operation.Dated) {
			t.Errorf("%s debe pasar la puerta en todos los estados: %+v", key, operation)
		}
	}
	// Cobrar, con nombre propio: la regla firme de la v1.1 («salvo hora no confiable»).
	for _, route := range []string{"payments/accounts/" + sampleID + "/payments", "payments/accounts/" + sampleID + "/refunds"} {
		if operation := licensing.ClassifyOperation("POST", route); operation.Row != licensing.RowCaptured || !operation.Dated {
			t.Errorf("POST %s: %+v", route, operation)
		}
	}
	// Importar un desbloqueo de hora, con cualquier nombre que le dé la Fase B bajo license/: en todos los estados.
	for _, route := range []string{"license/unlock", "license/import-unlock"} {
		operation := licensing.ClassifyOperation("POST", route)
		for _, state := range []licensing.State{licensing.StateActive, licensing.StateGrace, licensing.StateExpired,
			licensing.StateRevoked, licensing.StateNotActivatedWithData, licensing.StateNotActivated} {
			if operation.Dated || operation.Row.Decide(state) != licensing.Allow {
				t.Errorf("POST %s en %s: %+v", route, state, operation)
			}
		}
	}
}
