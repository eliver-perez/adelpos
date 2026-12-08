package cloudsync

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa N1, Fase E: el trabajo de envío con un motor simulado (fake_test.go), la nube simulada que verifica cada firma y
// el gestor de la licencia real de una instalación de prueba. Sin base de datos: el estado propio y el candado van en
// memoria (las pruebas de integración usan los de PostgreSQL).

// live primero, la carga inicial entre envíos, de uno en uno y en orden; el corte posterior a la carga sale por live
// después del 200 del lote con complete: true; con nada pendiente, el ciclo espera el intervalo.
func TestCycleSendsLiveFirstAndHistoryBetween(t *testing.T) {
	h := newHarness(t, 3)
	h.link()
	h.engine.SetLiveToBuild(2)
	if wait := h.service.Cycle(context.Background()); wait != DefaultInterval {
		t.Fatalf("espera después de enviar todo: %s", wait)
	}
	expected := []string{"live:1", "live:2", "history:1", "history:2", "history:3", "live:3"}
	if sent := h.sent(); !slices.Equal(sent, expected) {
		t.Fatalf("orden de envío: %v", sent)
	}
	if h.engine.PendingCount("live") != 0 || h.engine.PendingCount("history") != 0 {
		t.Fatal("quedaron lotes pendientes")
	}
	// El primer BuildLive desde que arrancó lleva el corte de arranque; los demás no.
	if !slices.Equal(h.engine.Startups(), []bool{true, false}) {
		t.Fatalf("corte de arranque: %v", h.engine.Startups())
	}
	state := h.store.get()
	if state.RetryAttempts != 0 || state.PausedUntil != nil || state.LastErrorCode != "" || state.LastContactAt == nil {
		t.Fatalf("estado después de enviar: %+v", state)
	}
	// La «Última sincronización» es la del motor (last_accepted_at), escrita con el 200.
	if view, err := h.service.Status(context.Background(), false); err != nil || view.LastAcceptedAt == nil {
		t.Fatalf("última sincronización: %+v %v", view, err)
	}
	// La licencia presentada al vincular ya la tiene la nube: no se entrega otra vez.
	if h.cloud.Count(cloudtest.RouteLicense) != 0 {
		t.Fatal("se entregó otra vez la licencia del vínculo")
	}
	// Un ciclo sin nada nuevo no envía nada.
	before := len(h.cloud.Batches())
	h.service.Cycle(context.Background())
	if len(h.cloud.Batches()) != before {
		t.Fatal("un ciclo sin cambios envió algo")
	}
	h.noFailures()
}

// Cada código de la tabla (contrato 7.2, guía 9): ningún error borra un lote (Accepted solo con 200) y cada uno deja la
// espera, la pausa o la parada que le toca.
func TestEveryErrorKeepsTheBatch(t *testing.T) {
	retryAfter := func(reply *cloudtest.Reply, seconds int) *cloudtest.Reply {
		reply.Header = cloudtest.RetryAfter(seconds)
		return reply
	}
	html := func(status int) *cloudtest.Reply {
		return &cloudtest.Reply{Status: status, Body: "<html></html>", Header: map[string]string{"Content-Type": "text/html"}}
	}
	for _, test := range []struct {
		name  string
		reply *cloudtest.Reply
		// wait es la espera que devuelve el ciclo; pause, el motivo guardado; stopped, la parada guardada de todo;
		// liveStop, la del flujo live; program, la parada del programa en este proceso («all» o «live»).
		wait     time.Duration
		pause    string
		stopped  string
		liveStop string
		program  string
	}{
		{name: "internal_error", reply: cloudtest.ErrorReply(500, "internal_error", true, nil), wait: 30 * time.Second, pause: "internal_error"},
		{name: "unavailable con Retry-After", reply: retryAfter(cloudtest.ErrorReply(503, "unavailable", true, map[string]any{"retry_after": 120}), 120),
			wait: 120 * time.Second, pause: "unavailable"},
		{name: "rate_limited", reply: retryAfter(cloudtest.ErrorReply(429, "rate_limited", true, map[string]any{"retry_after": 7}), 7),
			wait: 7 * time.Second, pause: "rate_limited"},
		{name: "cloud_inactive", reply: cloudtest.ErrorReply(403, "cloud_inactive", false, map[string]any{"reason": "not_in_features"}),
			wait: DefaultInterval, pause: "cloud_inactive"},
		{name: "account_suspended", reply: cloudtest.ErrorReply(403, "account_suspended", false, nil), wait: DefaultInterval, pause: "account_suspended"},
		{name: "sequence_conflict", reply: cloudtest.ErrorReply(409, "sequence_conflict", false, map[string]any{"stream": "live"}),
			wait: DefaultInterval, liveStop: "sequence_conflict"},
		{name: "batch_id_conflict", reply: cloudtest.ErrorReply(409, "batch_id_conflict", false, nil), wait: DefaultInterval, liveStop: "batch_id_conflict"},
		{name: "epoch_superseded", reply: cloudtest.ErrorReply(409, "epoch_superseded", false, map[string]any{"current_epoch": "otra"}),
			wait: DefaultInterval, stopped: "epoch_superseded"},
		{name: "installation_unlinked", reply: cloudtest.ErrorReply(403, "installation_unlinked", false, map[string]any{"reason": "by_owner"}),
			wait: DefaultInterval, stopped: "installation_unlinked"},
		{name: "installation_not_linked", reply: cloudtest.ErrorReply(403, "installation_not_linked", false, nil),
			wait: DefaultInterval, stopped: "installation_not_linked"},
		{name: "invalid_batch", reply: cloudtest.ErrorReply(422, "invalid_batch", false, map[string]any{"field": "records[0].id"}),
			wait: DefaultInterval, program: "live"},
		{name: "invalid_request", reply: cloudtest.ErrorReply(400, "invalid_request", false, nil), wait: DefaultInterval, program: "all"},
		{name: "signature_invalid", reply: cloudtest.ErrorReply(401, "signature_invalid", false, nil), wait: DefaultInterval, program: "all"},
		{name: "not_found", reply: cloudtest.ErrorReply(404, "not_found", false, nil), wait: DefaultInterval, program: "all"},
		{name: "unsupported_media_type", reply: cloudtest.ErrorReply(415, "unsupported_media_type", false, nil), wait: DefaultInterval, program: "all"},
		{name: "method_not_allowed", reply: cloudtest.ErrorReply(405, "method_not_allowed", false, nil), wait: DefaultInterval, program: "all"},
		{name: "un código nuevo con retryable", reply: cloudtest.ErrorReply(409, "future_code", true, nil), wait: 30 * time.Second, pause: "future_code"},
		{name: "un código nuevo sin retryable", reply: cloudtest.ErrorReply(409, "future_code", false, nil), wait: DefaultInterval, program: "live"},
		{name: "502 sin la forma del contrato", reply: html(502), wait: 30 * time.Second, pause: "unavailable"},
		{name: "404 sin la forma del contrato", reply: html(404), wait: DefaultInterval, program: "all"},
		{name: "nube caída (sin respuesta)", reply: nil, wait: 30 * time.Second, pause: "timeout"},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newHarness(t, 0)
			h.link()
			h.engine.SetHistoryComplete(true)
			h.engine.SetLiveToBuild(1)
			reply := test.reply
			if reply == nil {
				// La nube no contesta a tiempo: se agota el plazo de la petición.
				reply = &cloudtest.Reply{Status: 200, Body: "{}", Delay: time.Minute}
				h.service = New(Options{Engine: h.engine, License: h.manager, LinkFile: h.linkFile, TestMode: true,
					Now: h.clock.Now, RequestTimeout: 200 * time.Millisecond, store: h.store, locker: h.locker})
			}
			h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
				if request.Route == cloudtest.RouteBatches {
					return reply
				}
				return nil
			})
			wait := h.service.Cycle(context.Background())
			if wait != test.wait {
				t.Fatalf("espera: %s, se esperaba %s", wait, test.wait)
			}
			if h.engine.Count("Accepted") != 0 || h.engine.PendingCount("live") != 1 {
				t.Fatalf("un error borró el lote: %v", h.engine.Calls())
			}
			state := h.store.get()
			if state.PauseReason != test.pause || state.StoppedCode != test.stopped || state.LiveStoppedCode != test.liveStop {
				t.Fatalf("estado: pausa %q parada %q live %q", state.PauseReason, state.StoppedCode, state.LiveStoppedCode)
			}
			if test.pause != "" && (state.PausedUntil == nil || !state.PausedUntil.After(h.clock.Now())) {
				t.Fatalf("sin la espera guardada: %+v", state)
			}
			_, programStopped := h.service.programStopOf(test.program)
			if (test.program != "") != programStopped {
				t.Fatalf("parada del programa %q: %v", test.program, programStopped)
			}
			if state.LastErrorCode == "" || state.LastErrorMessage == "" {
				t.Fatalf("sin el último error: %+v", state)
			}
			// installation_unlinked y not_linked borran el archivo de fuera de la base: ya no sirve para recuperarla.
			if _, err := os.Stat(h.linkFile); (err == nil) == strings.HasPrefix(test.stopped, "installation_") {
				t.Fatalf("archivo de la vinculación: %v", err)
			}
			// El ciclo siguiente, sin mover el reloj, no envía nada otra vez (salvo lo que siga permitido).
			sent := len(h.cloud.Batches())
			h.service.Cycle(context.Background())
			if len(h.cloud.Batches()) != sent {
				t.Fatalf("el ciclo siguiente volvió a enviar (%d → %d)", sent, len(h.cloud.Batches()))
			}
			h.noFailures()
		})
	}
}

// La espera creciente: 30 s, 1 min, 2 min… hasta 30 min; y un 200 la reinicia. Mientras la espera no vence, el ciclo no
// llama a la nube.
func TestBackoffGrows(t *testing.T) {
	h := newHarness(t, 0)
	h.link()
	h.engine.SetHistoryComplete(true)
	h.engine.SetLiveToBuild(1)
	down := true
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && down {
			return cloudtest.ErrorReply(503, "unavailable", true, nil)
		}
		return nil
	})
	expected := []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute,
		16 * time.Minute, 30 * time.Minute, 30 * time.Minute}
	for attempt, want := range expected {
		attempts := len(h.cloud.Batches())
		wait := h.service.Cycle(context.Background())
		if wait != want || len(h.cloud.Batches()) != attempts+1 {
			t.Fatalf("intento %d: espera %s (se esperaba %s)", attempt+1, wait, want)
		}
		// Antes de que venza, el ciclo no envía (y espera como máximo el intervalo).
		h.clock.Advance(wait / 2)
		if again := h.service.Cycle(context.Background()); again > DefaultInterval || len(h.cloud.Batches()) != attempts+1 {
			t.Fatalf("intento %d: envió durante la espera", attempt+1)
		}
		h.clock.Advance(wait)
	}
	down = false
	if wait := h.service.Cycle(context.Background()); wait != DefaultInterval {
		t.Fatalf("después de que volvió: %s", wait)
	}
	if state := h.store.get(); state.RetryAttempts != 0 || state.PausedUntil != nil || h.engine.PendingCount("live") != 0 {
		t.Fatalf("un 200 no reinició la espera: %+v", state)
	}
	h.noFailures()
}

// sequence_gap: la cola manda siempre el pendiente más antiguo, así que el que falta ya no está: época nueva y la carga
// inicial otra vez. payload_too_large: el lote se divide en dos con esa secuencia y la siguiente, y se sigue.
func TestSequenceGapAndPayloadTooLarge(t *testing.T) {
	h := newHarness(t, 1)
	h.link()
	h.engine.SetLiveToBuild(1)
	gaps := 0
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && request.Batch.Stream == "live" && gaps == 0 {
			gaps++
			return cloudtest.ErrorReply(409, "sequence_gap", false, map[string]any{"stream": "live", "expected_sequence": 5})
		}
		return nil
	})
	// Una secuencia que la nube espera y no es anterior a la del lote no se arriesga: error del programa en ese flujo.
	h.service.Cycle(context.Background())
	if _, stopped := h.service.programStopOf("live"); !stopped || h.engine.Count("NewEpoch:sequence_gap") != 0 {
		t.Fatal("sequence_gap con una secuencia esperada que no es anterior")
	}

	// La nube espera la 1 y el lote es el 2 (el 1 ya no está en la cola): época nueva.
	h = newHarness(t, 1)
	h.link()
	h.engine.SetLiveToBuild(1)
	h.engine.SetLiveNextSequence(2)
	h.service.Cycle(context.Background())
	if h.engine.Count("NewEpoch:sequence_gap") != 1 {
		t.Fatalf("sequence_gap sin el lote que falta no empezó una época nueva: %v", h.engine.Calls())
	}
	// Después de la época nueva todo se vuelve a enviar desde 1, y la nube lo acepta.
	if sent := h.sent(); !slices.Contains(sent, "history:1") {
		t.Fatalf("no siguió después de la época nueva: %v", sent)
	}

	h = newHarness(t, 0)
	h.link()
	h.engine.SetHistoryComplete(true)
	h.engine.SetLiveToBuild(2)
	split := false
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && !split {
			split = true
			return &cloudtest.Reply{Status: 413, Body: "<html>Request Entity Too Large</html>"}
		}
		return nil
	})
	h.service.Cycle(context.Background())
	if h.engine.Count("Split") != 1 {
		t.Fatalf("payload_too_large no dividió el lote: %v", h.engine.Calls())
	}
	if sent := h.sent(); !slices.Equal(sent, []string{"live:1", "live:1", "live:2", "live:3"}) {
		t.Fatalf("después de dividir: %v", sent)
	}
	h.noFailures()
}

// Con el candado 7820148312 tomado por otro servidor, el ciclo no envía (ni lee el estado del motor).
func TestLockBusySkipsTheCycle(t *testing.T) {
	h := newHarness(t, 0)
	h.link()
	h.engine.SetLiveToBuild(1)
	h.locker.busy = true
	calls := len(h.engine.Calls())
	if wait := h.service.Cycle(context.Background()); wait != DefaultInterval {
		t.Fatalf("espera con el candado ocupado: %s", wait)
	}
	if len(h.engine.Calls()) != calls || len(h.cloud.Batches()) != 0 {
		t.Fatal("con el candado ocupado se trabajó")
	}
	h.locker.busy = false
	h.service.Cycle(context.Background())
	if len(h.cloud.Batches()) == 0 || h.locker.busy {
		t.Fatal("el candado libre no envió o no se soltó")
	}
}

// Sin vinculación, cada ciclo vacía la tabla de salida y no habla con la nube.
func TestUnlinkedPurgesEveryCycle(t *testing.T) {
	h := newHarness(t, 0)
	for range 3 {
		h.service.Cycle(context.Background())
	}
	if h.engine.Count("PurgeUnlinked") != 3 || len(h.cloud.Requests()) != 0 {
		t.Fatalf("sin vincular: %v", h.engine.Calls())
	}
}

// Si la firma se niega (instalación copiada), no se envía nada y el estado lo dice.
func TestSignatureRefusedPauses(t *testing.T) {
	h := newHarness(t, 0)
	h.link()
	h.engine.SetLiveToBuild(1)
	h.fixture.SetMachine(licensingtest.OtherMachineID)
	h.manager = h.fixture.Start()
	h.service = h.newService()
	requests := len(h.cloud.Requests())
	h.service.Cycle(context.Background())
	if len(h.cloud.Requests()) != requests || h.engine.Count("BuildLive") != 0 {
		t.Fatal("una instalación copiada envió")
	}
	view, err := h.service.Status(context.Background(), true)
	if err != nil || view.State != StateIdentity || view.Identity == nil || view.Identity.Reason != "copied" || view.Remote != nil {
		t.Fatalf("estado de una copia: %+v %v", view, err)
	}
}

// cloud_inactive pausa una hora sin perder nada; en cuanto llega una licencia nueva se entrega (el aviso solo despierta
// al trabajo) y, con la función activa otra vez, los lotes salen en el mismo ciclo.
func TestCloudInactiveDeliversTheNewLicense(t *testing.T) {
	h := newHarness(t, 0)
	h.link()
	h.engine.SetHistoryComplete(true)
	h.engine.SetLiveToBuild(1)
	h.cloud.SetCloudActive(false)
	h.service.Cycle(context.Background())
	if state := h.store.get(); state.PauseReason != client.CodeCloudInactive || h.engine.PendingCount("live") != 1 {
		t.Fatalf("cloud_inactive: %+v", state)
	}
	// Durante la pausa, sin licencia nueva, no se habla con la nube.
	requests := len(h.cloud.Requests())
	h.clock.Advance(10 * time.Minute)
	h.service.Cycle(context.Background())
	if len(h.cloud.Requests()) != requests {
		t.Fatal("durante la pausa de una hora se habló con la nube")
	}
	// La licencia nueva (con la función) llega: el aviso despierta al trabajo y nada más.
	h.cloud.SetCloudActive(true)
	h.fixture.Accept(h.manager, licensingtest.Perpetual(2, 2, 0))
	select {
	case <-h.service.wake:
	default:
		t.Fatal("la licencia nueva no despertó al trabajo")
	}
	if len(h.cloud.Requests()) != requests {
		t.Fatal("la licencia se entregó dentro de su aceptación")
	}
	h.service.Cycle(context.Background())
	current, _ := h.manager.CloudLicense()
	licenses := h.cloud.Licenses()
	if licenses[len(licenses)-1] != current.JWS || h.engine.PendingCount("live") != 0 {
		t.Fatalf("la licencia nueva no se entregó o el lote no salió: %d %d", len(licenses), h.engine.PendingCount("live"))
	}
	if state := h.store.get(); state.PausedUntil != nil || state.LicenseDeliveredSHA256 != current.SHA256 {
		t.Fatalf("estado después de entregar: %+v", state)
	}
	h.noFailures()
}

// license_rejected: se conserva la licencia, se registra y esa misma no se vuelve a intentar.
func TestLicenseRejectedKeepsTheLicense(t *testing.T) {
	h := newHarness(t, 0)
	h.link()
	h.engine.SetHistoryComplete(true)
	h.fixture.Accept(h.manager, licensingtest.Perpetual(2, 2, 0))
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteLicense {
			return cloudtest.ErrorReply(422, "license_rejected", false, map[string]any{"reason": "stale_revision"})
		}
		return nil
	})
	h.service.Cycle(context.Background())
	current, _ := h.manager.CloudLicense()
	state := h.store.get()
	if state.LicenseRejectedSHA256 != current.SHA256 || state.LicenseRejectedReason != "stale_revision" ||
		state.LastErrorCode != client.CodeLicenseRejected || h.manager.Status().Revision != 2 {
		t.Fatalf("license_rejected: %+v", state)
	}
	h.service.Cycle(context.Background())
	if h.cloud.Count(cloudtest.RouteLicense) != 1 {
		t.Fatalf("la licencia rechazada se volvió a intentar: %d", h.cloud.Count(cloudtest.RouteLicense))
	}
	view, _ := h.service.Status(context.Background(), false)
	if view.License.Delivered || view.License.RejectedReason == nil || *view.License.RejectedReason != "stale_revision" {
		t.Fatalf("estado de la licencia: %+v", view.License)
	}
}

// Al arrancar se consulta GET /status: si la nube tiene una revisión menor de la licencia, se vuelve a entregar.
func TestStartupRedeliversALicenseTheCloudLacks(t *testing.T) {
	h := newHarness(t, 0)
	h.link()
	h.engine.SetHistoryComplete(true)
	h.service.Cycle(context.Background())
	if h.cloud.Count(cloudtest.RouteLicense) != 0 || h.cloud.Count(cloudtest.RouteStatus) != 0 {
		t.Fatal("sin arrancar otra vez no se consulta el estado ni se entrega")
	}
	// Un arranque nuevo: la nube dice que tiene la revisión 0 (menor que la 1 de la instalación).
	h.cloud.SetLicenseRevision(licensingtest.LicenseID, 0)
	h.service = h.newService()
	h.service.Cycle(context.Background())
	if h.cloud.Count(cloudtest.RouteStatus) != 1 || h.cloud.Count(cloudtest.RouteLicense) != 1 {
		t.Fatalf("al arrancar: estado %d licencia %d", h.cloud.Count(cloudtest.RouteStatus), h.cloud.Count(cloudtest.RouteLicense))
	}
	if h.engine.Count("SetLegacyComplete") == 0 {
		t.Fatal("el estado de arranque no pasó legacy_batches_complete al motor")
	}
	// Con la misma revisión, otro arranque no la entrega.
	h.cloud.SetLicenseRevision(licensingtest.LicenseID, 1)
	h.service = h.newService()
	h.service.Cycle(context.Background())
	if h.cloud.Count(cloudtest.RouteLicense) != 1 {
		t.Fatal("se entregó una licencia que la nube ya tenía")
	}
	h.noFailures()
}

// Run se detiene al cancelar el contexto (el apagado) y la licencia nueva lo despierta antes de su espera.
func TestRunStopsAndWakes(t *testing.T) {
	h := newHarness(t, 0)
	h.link()
	h.engine.SetHistoryComplete(true)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.service.Run(ctx)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for h.locker.count() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	h.fixture.Accept(h.manager, licensingtest.Perpetual(3, 3, 0))
	for h.cloud.Count(cloudtest.RouteLicense) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if h.cloud.Count(cloudtest.RouteLicense) != 1 {
		t.Fatal("la licencia nueva no despertó al trabajo")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run no terminó al apagar")
	}
	// Sin motor, Run termina enseguida.
	disabled := New(Options{License: h.manager})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		disabled.Run(context.Background())
	}()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("sin motor, Run no terminó")
	}
}

// Un flujo detenido por un conflicto vuelve a enviar en cuanto la época es otra, la empiece quien la empiece (aquí, como
// la importación del historial: el motor cambia la época sin que CheckEpoch lo diga). Un lote de un solo registro con
// payload_too_large no se puede dividir: error del programa en ese flujo.
func TestStreamStopsEndWithTheEpoch(t *testing.T) {
	h := newHarness(t, 0)
	h.link()
	h.engine.SetHistoryComplete(true)
	h.engine.SetLiveToBuild(1)
	conflict := true
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && conflict {
			return cloudtest.ErrorReply(409, "sequence_conflict", false, map[string]any{"stream": "live"})
		}
		return nil
	})
	h.service.Cycle(context.Background())
	if stored := h.store.get(); stored.LiveStoppedCode != "sequence_conflict" || stored.StoppedEpoch == "" {
		t.Fatalf("parada del flujo: %+v", stored)
	}
	conflict = false
	if err := h.engine.NewEpoch(context.Background(), "legacy_import"); err != nil {
		t.Fatal(err)
	}
	h.engine.SetHistoryComplete(true)
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(context.Background())
	if stored := h.store.get(); stored.LiveStoppedCode != "" || h.engine.PendingCount("live") != 0 {
		t.Fatalf("con otra época el flujo sigue detenido: %+v", stored)
	}

	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches {
			return cloudtest.ErrorReply(413, "payload_too_large", false, map[string]any{"limit_bytes": 4194304})
		}
		return nil
	})
	h.engine.SetLiveToBuild(1)
	h.engine.SetSingleRecordBatches(true)
	h.service.Cycle(context.Background())
	if _, stopped := h.service.programStopOf("live"); !stopped || h.engine.Count("Split") != 0 || h.engine.PendingCount("live") != 1 {
		t.Fatalf("un registro demasiado grande: %v", h.engine.Calls())
	}
}
