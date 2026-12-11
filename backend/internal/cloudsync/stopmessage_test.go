package cloudsync

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// Etapa N2: el texto de un envío detenido es el de la nube más «Contacta a soporte.», salvo que ya termine así (los
// mensajes del contrato para sequence_conflict, batch_id_conflict y epoch_superseded, en openapi.yaml): la pantalla no
// lo muestra dos veces.
func TestSupportMessageNeverRepeatsTheSuffix(t *testing.T) {
	for input, expected := range map[string]string{
		"":                      "Contacta a soporte.",
		"   ":                   "Contacta a soporte.",
		"Mensaje de la nube.":   "Mensaje de la nube. Contacta a soporte.",
		"Mensaje de la nube.  ": "Mensaje de la nube. Contacta a soporte.",
		"Mensaje de la nube. Contacta a soporte.":    "Mensaje de la nube. Contacta a soporte.",
		"Mensaje de la nube. Contacta a soporte. \n": "Mensaje de la nube. Contacta a soporte.",
		"Contacta a soporte.":                        "Contacta a soporte.",
		// Sin el punto final no es el texto del contrato: se agrega.
		"Mensaje. Contacta a soporte": "Mensaje. Contacta a soporte Contacta a soporte.",
	} {
		if got := supportMessage(input); got != expected {
			t.Errorf("%q: %q, se esperaba %q", input, got, expected)
		}
	}
}

// Con los mensajes exactos del contrato (openapi.yaml de contracts/nube/v1), cloud/status dice «Contacta a soporte.»
// una sola vez: un flujo detenido (sequence_conflict, batch_id_conflict) y todo el envío detenido (epoch_superseded).
func TestStoppedMessageWithTheContractText(t *testing.T) {
	for _, test := range []struct {
		code    string
		status  int
		message string
		scope   string
	}{
		{"sequence_conflict", 409, "ADEL POS Cloud ya recibió un envío distinto con este número. Puede haber una copia de esta computadora enviando datos. Contacta a soporte.", "live"},
		{"batch_id_conflict", 409, "ADEL POS Cloud ya recibió este envío con otro número. Contacta a soporte.", "live"},
		{"epoch_superseded", 409, "ADEL POS Cloud ya recibe datos de una base más reciente de esta sucursal. Contacta a soporte.", "all"},
	} {
		t.Run(test.code, func(t *testing.T) {
			h := newHarness(t, 0)
			h.link()
			h.engine.SetHistoryComplete(true)
			h.engine.SetLiveToBuild(1)
			body, err := json.Marshal(map[string]any{
				"error":       map[string]any{"code": test.code, "message": test.message, "retryable": false, "details": map[string]any{}},
				"server_time": contract.FormatInstant(time.Now()),
			})
			if err != nil {
				t.Fatal(err)
			}
			h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
				if request.Route == cloudtest.RouteBatches {
					return &cloudtest.Reply{Status: test.status, Body: string(body)}
				}
				return nil
			})
			h.service.Cycle(context.Background())
			view, err := h.service.Status(context.Background(), false)
			if err != nil || view.Stopped == nil || view.Stopped.Code != test.code || view.Stopped.Scope != test.scope {
				t.Fatalf("detenido: %+v %v", view.Stopped, err)
			}
			if view.Stopped.Message != test.message || strings.Count(view.Stopped.Message, MessageContactSupport) != 1 {
				t.Fatalf("texto: %q", view.Stopped.Message)
			}
		})
	}
}
