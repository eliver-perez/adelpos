package cloudsync

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
)

// Etapa N3, revisión independiente: pruebas que demuestran los hallazgos R-1 a R-4 y R-7 de la revisión (fallaban con
// el código revisado, 858717a8; pasan con las correcciones). R-3 y R-4 se adaptaron a las decisiones del coordinador:
// con la espera de la vinculación, la consulta también responde la espera sin llamar a la nube (R-3), y un 200
// ilegible se presenta como unexpected_response, que la nube respondió (R-4). Lo que comprueban no cambió: dentro del
// Retry-After nada llega a la nube, y un 200 ilegible se reutiliza como una respuesta.

// R-1: la persona aceptó el aviso con un destino («Vas a conectar esta computadora a Cuenta — Centro»), pero entre la
// consulta y el botón el propietario registró ese license_id en otra sucursal (u otra cuenta). AutoLink compara lo que
// pide la pantalla con la consulta guardada (sin límite de antigüedad) y después adopta lo que responda el 200 sin
// compararlo con el destino aceptado: la sucursal queda vinculada a un destino que nadie aceptó.
func TestRevisionN3R1AutoLinkAdoptsAnotherDestination(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	ctx := context.Background()
	if view := h.autoCheck(); view.State != AutoStateReady || view.Target == nil || view.Target.BranchName != autoBranch {
		t.Fatalf("la consulta: %+v", view)
	}
	// La pantalla se queda abierta: seis horas después, el propietario ya movió la licencia a otra cuenta y sucursal.
	h.clock.Advance(6 * time.Hour)
	h.cloud.SetAutoBranch("Otra Cuenta, S.A. de C.V.", "Norte")
	result, _, err := h.service.AutoLink(ctx, AutoLinkInput{Intent: AutoIntentConnect, AccountName: autoAccount,
		BranchName: autoBranch})
	state, _ := h.engine.State(ctx)
	if err == nil || state.Linked {
		branch := ""
		if result != nil {
			branch = result.Response.Link.AccountName + " — " + result.Response.Link.BranchName
		}
		t.Fatalf("R-1: aceptó «%s — %s» y quedó vinculada a «%s» (motor: vinculada=%t, sucursal %q); se esperaba un "+
			"rechazo sin adoptar la vinculación", autoAccount, autoBranch, branch, state.Linked, state.Link.BranchName)
	}
}

// R-2: lo guardado de la consulta es una sola llave. Dos formas de escribir la misma nube (en producción,
// https://cloud.sicrat.com y https://cloud.sicrat.com:443, que firman el mismo host) se desalojan una a otra: cada
// llamada vuelve a la nube, aunque la nube haya pedido esperar 300 s (Retry-After) y aunque no haya pasado la
// reutilización de 2 minutos. Aquí, 127.0.0.1 y localhost con el mismo puerto.
func TestRevisionN3R2ReuseAndRetryAfterArePerAddress(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteHealth {
			limited := cloudtest.ErrorReply(429, client.CodeRateLimited, true, nil)
			limited.Header = cloudtest.RetryAfter(300)
			return limited
		}
		return nil
	})
	first := h.cloud.Address()
	second := strings.Replace(first, "127.0.0.1", "localhost", 1)
	for range 10 {
		for _, address := range []string{first, second} {
			view, err := h.service.AutoCheck(context.Background(), address)
			if err != nil || view.State != AutoStateFailed || view.RecheckWaitSeconds != 300 {
				t.Fatalf("la consulta con %s: %+v %v", address, view, err)
			}
		}
	}
	if got := h.cloud.Count(cloudtest.RouteHealth); got > 2 {
		t.Fatalf("R-2: 20 llamadas alternando dos direcciones de la misma nube dentro del Retry-After de 300 s llegaron "+
			"%d veces a la nube; se esperaban a lo más 2 (una por dirección)", got)
	}
}

// R-3: un 429 de POST /links/auto (vinculaciones por IP) olvida la consulta guardada y Go no guarda ninguna espera: la
// espera solo vive en la terminal que lo recibió (blockedUntil de CloudAutoLink). Otra terminal, o la misma al volver a
// abrir la pantalla, consulta de nuevo (la consulta ya no está guardada) y el botón vuelve a llegar a la nube dentro del
// Retry-After.
func TestRevisionN3R3LinkRetryAfterIsNotKeptInGo(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	ctx := context.Background()
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoLink {
			limited := cloudtest.ErrorReply(429, client.CodeRateLimited, true, nil)
			limited.Header = cloudtest.RetryAfter(600)
			return limited
		}
		return nil
	})
	input := AutoLinkInput{Intent: AutoIntentConnect, AccountName: autoAccount, BranchName: autoBranch}
	h.autoCheck()
	if _, _, err := h.service.AutoLink(ctx, input); client.AsAPIError(err) == nil ||
		client.AsAPIError(err).Code != client.CodeRateLimited {
		t.Fatalf("el primer intento: %v", err)
	}
	checks := h.cloud.Count(cloudtest.RouteAutoCheck)
	// Otra terminal abre la pantalla 10 s después: la consulta responde la espera del host (lo que falta), sin llamar a
	// la nube; y si presiona «Aceptar y conectar», lo mismo.
	h.clock.Advance(10 * time.Second)
	view := h.autoCheck()
	if apiError := client.AsAPIError(view.Problem); view.State != AutoStateFailed || view.Fresh || apiError == nil ||
		apiError.Code != client.CodeRateLimited || apiError.RetryAfter != 590*time.Second || view.RecheckWaitSeconds != 590 ||
		h.cloud.Count(cloudtest.RouteAutoCheck) != checks {
		t.Fatalf("R-3: la otra terminal dentro de la espera: %+v", view)
	}
	_, _, err := h.service.AutoLink(ctx, input)
	if got := h.cloud.Count(cloudtest.RouteAutoLink); got != 1 || client.AsAPIError(err) == nil ||
		client.AsAPIError(err).Code != client.CodeRateLimited || client.AsAPIError(err).RetryAfter != 590*time.Second {
		t.Fatalf("R-3: dentro del Retry-After de 600 s de POST /links/auto, el segundo botón llegó otra vez a la nube "+
			"(%d vinculaciones; resultado %v); se esperaba que Go respondiera CLOUD_BUSY sin llamar a la nube", got, err)
	}
	// Al terminar la espera, la consulta vuelve a la nube y el botón también.
	h.cloud.SetHook(nil)
	h.clock.Advance(590 * time.Second)
	if view := h.autoCheck(); view.State != AutoStateReady || !view.Fresh {
		t.Fatalf("después de la espera: %+v", view)
	}
	if _, _, err := h.service.AutoLink(ctx, input); err != nil || h.cloud.Count(cloudtest.RouteAutoLink) != 2 {
		t.Fatalf("vincular después de la espera: %v", err)
	}
	h.noFailures()
}

// R-4: un 200 de la consulta que el cliente no puede leer (por ejemplo, un «result» que esta versión no conoce, de una
// 1.x posterior) se trata como «sin respuesta»: se reutiliza 10 s, la pantalla dice que revise el internet con «Volver a
// revisar» encendido, y cada consulta llega a la nube y cuenta para las 60 por hora por IP.
func TestRevisionN3R4UnreadableAnswerIsReusedOnlyTenSeconds(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoCheck {
			return &cloudtest.Reply{Status: 200, Body: `{"result":"queued","link":null,"error":null,"cloud":null,` +
				`"server_time":"2026-12-07T18:00:00.000000Z"}`}
		}
		return nil
	})
	view := h.autoCheck()
	var transport *client.TransportError
	apiError := client.AsAPIError(view.Problem)
	if view.State != AutoStateFailed || errors.As(view.Problem, &transport) || apiError == nil ||
		apiError.Code != client.CodeUnexpectedResponse || apiError.Retryable {
		t.Fatalf("la respuesta ilegible debía ser unexpected_response (la nube contestó): %+v", view)
	}
	for range 6 {
		h.clock.Advance(10 * time.Second)
		h.autoCheck()
	}
	if got := h.cloud.Count(cloudtest.RouteAutoCheck); got != 1 || view.RecheckWaitSeconds < int(AutoCheckReuse/time.Second) {
		t.Fatalf("R-4: una respuesta 200 ilegible se reutilizó %d s y en un minuto llegaron %d consultas a la nube; se "+
			"esperaba reutilizarla como una respuesta (120 s) y 1 consulta", view.RecheckWaitSeconds, got)
	}
}

// R-7 (aviso): dos «Aceptar y conectar» a la vez (dos terminales con la pantalla abierta) pasan los dos la comparación
// con la consulta guardada, llegan los dos a POST /links/auto y completan los dos la vinculación local (adoptLink dos
// veces). La segunda vinculación del mismo par conserva la de la nube, pero aquí vuelve a guardar la vinculación (y, si
// el ciclo ya envió en la época de la primera, empieza otra época con su carga inicial completa).
func TestRevisionN3R7TwoAutoLinksAtOnce(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoLink {
			// Una nube lenta: las dos peticiones se cruzan.
			time.Sleep(300 * time.Millisecond)
		}
		return nil
	})
	h.autoCheck()
	input := AutoLinkInput{Intent: AutoIntentConnect, AccountName: autoAccount, BranchName: autoBranch}
	problems := make([]error, 2)
	done := make(chan int, 2)
	for index := range problems {
		go func() {
			_, _, problems[index] = h.service.AutoLink(context.Background(), input)
			done <- index
		}()
	}
	<-done
	<-done
	if links, adopted := h.cloud.Count(cloudtest.RouteAutoLink), h.engine.Count("Link"); links != 1 || adopted != 1 {
		t.Fatalf("R-7: dos botones a la vez hicieron %d POST /links/auto y %d vinculaciones locales (errores: %v); se "+
			"esperaba una sola", links, adopted, problems)
	}
}
