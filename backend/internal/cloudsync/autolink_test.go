package cloudsync

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa N3 (Fase B; especificación §2 y §5; docs/ETAPA_N3_AVANCE.md, Fase 0 §4 y §6): la conexión automática con el
// motor simulado, el estado en memoria y la nube simulada (cloudtest), que verifica cada desafío y cada firma con el
// prefijo de cada ruta y decide como la nube 1.1.0. El reloj es el de la prueba: las reutilizaciones vencen
// adelantándolo, sin esperar.

const (
	autoAccount = "Restaurante de Pruebas, S.A. de C.V."
	autoBranch  = "Centro"
)

// cloudClaims es una perpetua con la función «cloud» activa por un año (cada Accept es otra revisión).
func cloudClaims(clock *licensingtest.Clock) licensingtest.Claims {
	claims := licensingtest.Perpetual(1, 1, 0)
	claims.Cloud = &licensingtest.Cloud{Source: "plan", Until: clock.Now().Add(365 * 24 * time.Hour), GraceDays: 5}
	return claims
}

// newAutoHarness es el arnés con una licencia con «cloud» aceptada **antes** de arrancar el envío (como al arrancar el
// servidor: sin ningún aviso en este proceso) y el envío con la nube simulada como dirección por omisión
// (ADEL_TEST_CLOUD_ADDRESS, N3-D14).
func newAutoHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t, 0)
	h.fixture.Accept(h.manager, cloudClaims(h.clock))
	h.service = h.autoService(0, 0)
	return h
}

// autoService es un envío nuevo (un arranque del servidor) con la nube simulada como dirección por omisión.
func (h *harness) autoService(reuse, interval time.Duration) *Service {
	return New(Options{Engine: h.engine, License: h.manager, LinkFile: h.linkFile, AppVersion: "0.20.0", TestMode: true,
		Now: h.clock.Now, RequestTimeout: 5 * time.Second, store: h.store, locker: h.locker,
		AutoCheckAddress: h.cloud.Address(), AutoCheckReuse: reuse, Interval: interval})
}

// autoCounts son las consultas, las vinculaciones automáticas, las saludes y los desafíos que recibió la nube.
func (h *harness) autoCounts() [4]int {
	return [4]int{h.cloud.Count(cloudtest.RouteAutoCheck), h.cloud.Count(cloudtest.RouteAutoLink),
		h.cloud.Count(cloudtest.RouteHealth), h.cloud.Challenges()}
}

// acceptCloudLicense acepta otra revisión con «cloud» (avisa a los oyentes de OnLicenseAccepted).
func (h *harness) acceptCloudLicense() string {
	h.t.Helper()
	h.fixture.Accept(h.manager, cloudClaims(h.clock))
	license, ok := h.manager.CloudLicense()
	if !ok {
		h.t.Fatal("sin licencia")
	}
	return license.SHA256
}

// autoInput es lo que manda la pantalla con la sucursal de ahora de la nube simulada (etapa N3.1): su branch_id (el que
// trae la consulta) y los dos nombres.
func (h *harness) autoInput(intent string) AutoLinkInput {
	return AutoLinkInput{Intent: intent, BranchID: h.cloud.AutoBranchID(), AccountName: autoAccount, BranchName: autoBranch}
}

// inputFrom es lo que manda la pantalla con el destino que mostró una consulta: su branch_id y sus dos nombres.
func inputFrom(view AutoCheckView, intent string) AutoLinkInput {
	return AutoLinkInput{Intent: intent, BranchID: view.Target.BranchID, AccountName: view.Target.AccountName,
		BranchName: view.Target.BranchName}
}

func (h *harness) autoCheck() AutoCheckView {
	h.t.Helper()
	view, err := h.service.AutoCheck(context.Background(), "")
	if err != nil {
		h.t.Fatalf("consulta: %v", err)
	}
	return view
}

// Especificación §5, «la consulta solo en los tres momentos y nunca al arrancar»: arrancar (New y Run, con muchos
// ciclos) con una licencia con «cloud» cuyo SHA-256 no está guardado no consulta; tampoco el estado ni lo guardado,
// por muchas veces que se pidan. La aceptación de una licencia nueva en este proceso hace una consulta en el ciclo; la
// ruta, otra (reutilizando la de fondo mientras no venza). Ningún ciclo llama a POST /links/auto, ni con «ready».
func TestAutoCheckOnlyInTheThreeMoments(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	ctx := context.Background()

	running := h.autoService(0, 5*time.Millisecond)
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		running.Run(runCtx)
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for h.locker.count() < 5 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	if h.locker.count() < 5 {
		t.Fatalf("Run no hizo sus ciclos: %d", h.locker.count())
	}
	for range 20 {
		if _, err := h.service.Status(ctx, true); err != nil {
			t.Fatal(err)
		}
		if view, err := h.service.AutoStatus(ctx); err != nil || view.Notice != nil || view.Check != nil || view.Linked {
			t.Fatalf("lo guardado al arrancar: %+v %v", view, err)
		}
	}
	if len(h.cloud.Requests()) != 0 || h.cloud.Challenges() != 0 {
		t.Fatalf("al arrancar se llamó a la nube: %v", h.autoCounts())
	}
	if stored, saves := h.store.getAuto(); saves != 0 || stored.LicenseSHA256 != "" {
		t.Fatalf("al arrancar se guardó la consulta de fondo: %+v", stored)
	}

	// Una licencia nueva aceptada en este proceso: una consulta en el ciclo, que se guarda.
	sha := h.acceptCloudLicense()
	h.service.Cycle(ctx)
	if counts := h.autoCounts(); counts != [4]int{1, 0, 1, 1} {
		t.Fatalf("la consulta de fondo: %v", counts)
	}
	stored, _ := h.store.getAuto()
	if stored.LicenseSHA256 != sha || !stored.Ready || stored.At == nil || !stored.At.Equal(h.clock.Now()) {
		t.Fatalf("lo guardado de la consulta de fondo: %+v", stored)
	}
	license, _ := h.manager.CloudLicense()
	view, err := h.service.AutoStatus(ctx)
	if err != nil || view.Notice == nil || view.Notice.LicenseID != license.LicenseID || view.Notice.LicenseRevision != license.Revision ||
		view.Check == nil || view.Check.State != AutoStateReady || view.Check.Fresh || view.ServerID == nil ||
		*view.ServerID != h.manager.ServerID() || view.DefaultAddress == nil || *view.DefaultAddress != h.cloud.Address() {
		t.Fatalf("el aviso de la pantalla principal: %+v %v", view, err)
	}
	for range 5 {
		h.service.Cycle(ctx)
	}
	if counts := h.autoCounts(); counts != [4]int{1, 0, 1, 1} {
		t.Fatalf("más ciclos con la misma licencia: %v", counts)
	}

	// La pantalla: dentro de los 2 minutos, la de fondo; después, otra.
	if check := h.autoCheck(); check.State != AutoStateReady || check.Fresh || h.autoCounts()[0] != 1 {
		t.Fatalf("la pantalla dentro de la reutilización: %+v", check)
	}
	h.clock.Advance(AutoCheckReuse)
	if check := h.autoCheck(); !check.Fresh || h.autoCounts()[0] != 2 {
		t.Fatalf("la pantalla después de la reutilización: %+v", check)
	}

	// Vincular (con la clave) apaga el aviso; desconectar no lo vuelve a encender.
	h.link()
	if view, err := h.service.AutoStatus(ctx); err != nil || !view.Linked || view.Notice != nil {
		t.Fatalf("vinculada: %+v %v", view, err)
	}
	if stored, _ := h.store.getAuto(); stored.Ready || stored.LicenseSHA256 != sha {
		t.Fatalf("vincular no apagó el aviso: %+v", stored)
	}
	if _, err := h.service.Unlink(ctx, false); err != nil {
		t.Fatal(err)
	}
	if view, err := h.service.AutoStatus(ctx); err != nil || view.Linked || view.Notice != nil {
		t.Fatalf("desconectada: %+v %v", view, err)
	}
	if h.autoCounts()[1] != 0 {
		t.Fatal("se llamó a POST /links/auto sin que nadie aceptara el aviso")
	}
	h.noFailures()
}

// Especificación §5, «una a la vez y reutilizada» (N3-D6): 16 llamadas a la vez hacen una salud, un desafío y una
// consulta, y todas reciben esa respuesta; dentro de los 2 minutos, la guardada (fresh falso, con lo que falta para
// «Volver a revisar»); al vencer, otra. Un error con Retry-After se reutiliza lo que pide; sin respuesta, 10 s.
func TestAutoCheckOneAtATimeAndReused(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	release := make(chan struct{})
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoCheck {
			<-release
		}
		return nil
	})
	views := make([]AutoCheckView, 16)
	problems := make([]error, len(views))
	var group sync.WaitGroup
	for index := range views {
		group.Go(func() {
			views[index], problems[index] = h.service.AutoCheck(context.Background(), "")
		})
	}
	deadline := time.Now().Add(10 * time.Second)
	for h.cloud.Count(cloudtest.RouteAutoCheck) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	group.Wait()
	h.cloud.SetHook(nil)
	for index, view := range views {
		if problems[index] != nil || view.State != AutoStateReady || !view.Fresh || view.CheckedAt != views[0].CheckedAt ||
			view.RecheckWaitSeconds != 120 || view.Target == nil || view.Target.BranchName != autoBranch {
			t.Fatalf("llamada %d a la vez: %+v %v", index, view, problems[index])
		}
	}
	if counts := h.autoCounts(); counts != [4]int{1, 0, 1, 1} {
		t.Fatalf("16 llamadas a la vez: %v", counts)
	}
	h.clock.Advance(AutoCheckReuse - time.Second)
	for range 10 {
		if view := h.autoCheck(); view.Fresh || view.RecheckWaitSeconds != 1 || view.CheckedAt != views[0].CheckedAt {
			t.Fatalf("dentro de la reutilización: %+v", view)
		}
	}
	h.clock.Advance(time.Second)
	if view := h.autoCheck(); !view.Fresh || h.autoCounts()[0] != 2 {
		t.Fatalf("al vencer: %+v %v", view, h.autoCounts())
	}

	// rate_limited con Retry-After de 5 minutos: «Volver a revisar» queda apagado ese tiempo.
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoCheck {
			limited := cloudtest.ErrorReply(429, client.CodeRateLimited, true, map[string]any{"retry_after": 300})
			limited.Header = cloudtest.RetryAfter(300)
			return limited
		}
		return nil
	})
	h.clock.Advance(AutoCheckReuse)
	limited := h.autoCheck()
	if apiError := client.AsAPIError(limited.Problem); limited.State != AutoStateFailed || apiError == nil ||
		apiError.Code != client.CodeRateLimited || limited.RecheckWaitSeconds != 300 || limited.LinkCode != true || limited.Intent != nil {
		t.Fatalf("rate_limited: %+v", limited)
	}
	h.clock.Advance(299 * time.Second)
	if view := h.autoCheck(); view.Fresh || h.autoCounts()[0] != 3 {
		t.Fatalf("durante el Retry-After: %+v", view)
	}
	h.clock.Advance(time.Second)
	h.cloud.SetHook(nil)
	if view := h.autoCheck(); !view.Fresh || view.State != AutoStateReady || h.autoCounts()[0] != 4 {
		t.Fatalf("después del Retry-After: %+v", view)
	}

	// Sin respuesta (nada escucha en esa dirección): 10 s.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := "http://" + listener.Addr().String()
	_ = listener.Close()
	unreachable, err := h.service.AutoCheck(context.Background(), closed)
	var transport *client.TransportError
	if err != nil || unreachable.State != AutoStateFailed || !errors.As(unreachable.Problem, &transport) ||
		unreachable.RecheckWaitSeconds != 10 || !unreachable.Fresh {
		t.Fatalf("sin respuesta: %+v %v", unreachable, err)
	}
	h.clock.Advance(9 * time.Second)
	if view, err := h.service.AutoCheck(context.Background(), closed); err != nil || view.Fresh || view.RecheckWaitSeconds != 1 {
		t.Fatalf("sin respuesta, dentro de los 10 s: %+v %v", view, err)
	}
	h.clock.Advance(time.Second)
	if view, err := h.service.AutoCheck(context.Background(), closed); err != nil || !view.Fresh {
		t.Fatalf("sin respuesta, después de los 10 s: %+v %v", view, err)
	}

	// ADEL_TEST_CLOUD_AUTO_REUSE (solo test_mode) acorta la reutilización.
	h.service = h.autoService(5*time.Second, 0)
	if view := h.autoCheck(); !view.Fresh || view.RecheckWaitSeconds != 5 {
		t.Fatalf("con la reutilización de prueba: %+v", view)
	}
	outside := New(Options{Engine: h.engine, License: h.manager, store: h.store, locker: h.locker, Now: h.clock.Now,
		AutoCheckAddress: h.cloud.Address(), AutoCheckReuse: 5 * time.Second})
	if outside.autoReuse() != AutoCheckReuse || outside.defaultAddress() != DefaultAddressValue() {
		t.Fatal("sin test_mode, las variables de prueba no deben actuar")
	}
	if h.autoCounts()[1] != 0 {
		t.Fatal("una consulta llamó a POST /links/auto")
	}
	h.noFailures()
}

// Especificación §5, «una vez por revisión de la licencia»: la misma licencia otra vez (sin revisión nueva) o un
// reinicio no consultan; una revisión nueva, sí. Un error que se reintenta no da por consultada la revisión: el ciclo
// lo intenta otra vez cuando vence la reutilización. Una respuesta que no es «ready» se guarda sin el aviso.
func TestAutoCheckOncePerRevision(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	ctx := context.Background()
	jws := h.fixture.Sign(cloudClaims(h.clock))
	if _, err := h.manager.Accept(jws); err != nil {
		t.Fatal(err)
	}
	h.service.Cycle(ctx)
	first, _ := h.store.getAuto()
	if h.autoCounts()[0] != 1 || first.LicenseSHA256 == "" || !first.Ready {
		t.Fatalf("la primera consulta: %v %+v", h.autoCounts(), first)
	}
	h.clock.Advance(3 * AutoCheckReuse)
	h.service.Cycle(ctx)
	// La misma licencia otra vez no avisa; aunque avisara, su SHA-256 ya está guardado.
	if _, err := h.manager.Accept(jws); err != nil {
		t.Fatal(err)
	}
	h.service.Cycle(ctx)
	h.service = h.autoService(0, 0)
	h.service.Cycle(ctx)
	if h.autoCounts()[0] != 1 {
		t.Fatalf("la misma revisión o un reinicio volvieron a consultar: %v", h.autoCounts())
	}
	second := h.acceptCloudLicense()
	h.service.Cycle(ctx)
	if stored, _ := h.store.getAuto(); h.autoCounts()[0] != 2 || stored.LicenseSHA256 != second {
		t.Fatalf("una revisión nueva: %v %+v", h.autoCounts(), stored)
	}

	// Un error que se reintenta (503): no se guarda, y el ciclo vuelve a intentar cuando vence la reutilización.
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoCheck {
			return cloudtest.ErrorReply(503, client.CodeUnavailable, true, nil)
		}
		return nil
	})
	third := h.acceptCloudLicense()
	h.service.Cycle(ctx)
	h.service.Cycle(ctx)
	if stored, _ := h.store.getAuto(); h.autoCounts()[0] != 3 || stored.LicenseSHA256 != second {
		t.Fatalf("con la nube fallando: %v %+v", h.autoCounts(), stored)
	}
	h.clock.Advance(AutoCheckReuse)
	h.service.Cycle(ctx)
	h.cloud.SetHook(nil)
	h.clock.Advance(AutoCheckReuse)
	h.service.Cycle(ctx)
	if stored, _ := h.store.getAuto(); h.autoCounts()[0] != 5 || stored.LicenseSHA256 != third || !stored.Ready {
		t.Fatalf("después de que la nube volvió: %v %+v", h.autoCounts(), stored)
	}

	// Una respuesta que no es «ready»: se da por consultada, sin el aviso.
	h.cloud.SetAutoLinkEnabled(false)
	fourth := h.acceptCloudLicense()
	h.service.Cycle(ctx)
	h.service.Cycle(ctx)
	stored, _ := h.store.getAuto()
	if h.autoCounts()[0] != 6 || stored.LicenseSHA256 != fourth || stored.Ready {
		t.Fatalf("con la bandera apagada: %v %+v", h.autoCounts(), stored)
	}
	if view, err := h.service.AutoStatus(ctx); err != nil || view.Notice != nil || view.Check == nil ||
		view.Check.State != AutoStateAutoLinkDisabled {
		t.Fatalf("sin aviso con la bandera apagada: %+v %v", view, err)
	}
	// Una licencia sin «cloud»: ni consulta de fondo ni aviso.
	h.fixture.Accept(h.manager, licensingtest.Perpetual(1, 1, 0))
	h.service.Cycle(ctx)
	if h.autoCounts()[0] != 6 {
		t.Fatalf("una licencia sin cloud consultó: %v", h.autoCounts())
	}
	if h.autoCounts()[1] != 0 {
		t.Fatal("la consulta de fondo llamó a POST /links/auto")
	}
	h.noFailures()
}

// La consulta de fondo también corre con la vinculación cerrada por la nube (installation_unlinked), y no corre con
// una dirección que test_mode no permite (la de la compilación, sin ADEL_TEST_CLOUD_ADDRESS).
func TestBackgroundCheckAfterTheCloudClosedTheLink(t *testing.T) {
	h := newAutoHarness(t)
	ctx := context.Background()
	h.link()
	h.service.Cycle(ctx)
	h.cloud.Unlink(h.manager.ServerID(), "by_owner")
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(ctx)
	if stored := h.store.get(); stored.StoppedCode != client.CodeInstallationUnlinked {
		t.Fatalf("la nube no cerró la vinculación: %+v", stored)
	}
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	h.acceptCloudLicense()
	h.service.Cycle(ctx)
	if stored, _ := h.store.getAuto(); h.autoCounts()[0] != 1 || stored.LicenseSHA256 == "" {
		t.Fatalf("con la vinculación cerrada por la nube: %v %+v", h.autoCounts(), stored)
	}
	if view, err := h.service.AutoStatus(ctx); err != nil || view.Linked || view.Check == nil {
		t.Fatalf("cerrada por la nube cuenta como sin vincular: %+v %v", view, err)
	}

	// Sin ADEL_TEST_CLOUD_ADDRESS, en test_mode la dirección de la compilación no está permitida: no se consulta.
	h.service = New(Options{Engine: h.engine, License: h.manager, LinkFile: h.linkFile, TestMode: true, Now: h.clock.Now,
		RequestTimeout: 5 * time.Second, store: h.store, locker: h.locker})
	h.acceptCloudLicense()
	h.service.Cycle(ctx)
	if h.autoCounts()[0] != 1 {
		t.Fatalf("en test_mode se consultó la dirección de la compilación: %v", h.autoCounts())
	}
	h.noFailures()
}

// Cada estado de la tabla de la Fase 0 §4, con su destino, su texto, la clave y la intención.
func TestAutoCheckStates(t *testing.T) {
	h := newAutoHarness(t)
	ctx := context.Background()
	serverID := h.manager.ServerID()
	expect := func(name, state string, linkCode bool, intent string, target bool) AutoCheckView {
		t.Helper()
		h.clock.Advance(AutoCheckReuse)
		view := h.autoCheck()
		if view.State != state || view.LinkCode != linkCode || (target != (view.Target != nil)) ||
			view.ServerID != serverID || view.Address != h.cloud.BaseURL() {
			t.Fatalf("%s: %+v", name, view)
		}
		if (intent == "") != (view.Intent == nil) || (intent != "" && *view.Intent != intent) {
			t.Fatalf("%s: la intención %v, se esperaba %q", name, view.Intent, intent)
		}
		return view
	}
	if view := expect("sin sucursal", AutoStateBranchNotReady, true, "", false); view.Message == "" || view.Cloud == nil || view.Replacement != nil {
		t.Fatalf("branch_not_ready: %+v", view)
	}
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	if view := expect("lista", AutoStateReady, true, AutoIntentConnect, true); view.Message != "" || view.Target.ReplacesInstallation ||
		view.Target.AccountName != autoAccount {
		t.Fatalf("ready: %+v", view)
	}
	h.cloud.SetBranchSuspended(true)
	expect("suspendida", AutoStateAccountSuspended, false, "", false)
	h.cloud.SetBranchSuspended(false)
	h.cloud.SetAutoLinkEnabled(false)
	expect("bandera apagada", AutoStateAutoLinkDisabled, true, "", false)
	h.cloud.SetAutoLinkEnabled(true)
	h.cloud.SetCloudActive(false)
	expect("función inactiva", AutoStateCloudInactive, true, "", false)
	h.cloud.SetCloudActive(true)

	// Otra computadora conectada: sin solicitud, pendiente, rechazada, aprobada y vencida.
	other := "4f0c0a6e-1a2b-4c3d-8e4f-5a6b7c8d9e0f"
	h.cloud.LinkOther(other)
	if view := expect("otra computadora", AutoStateReplacementAvailable, true, AutoIntentReplace, true); view.Replacement != nil ||
		!view.Target.ReplacesInstallation || view.Message == "" {
		t.Fatalf("replacement_available: %+v", view)
	}
	if _, _, err := h.service.AutoLink(ctx, h.autoInput(AutoIntentReplace)); client.AsAPIError(err) == nil || client.AsAPIError(err).Code != client.CodeReplacementPendingApproval {
		t.Fatalf("pedir el cambio: %v", err)
	}
	if view := expect("pendiente", AutoStateReplacementPending, true, "", true); view.Replacement == nil ||
		view.Replacement.Status != client.ReplacementPending || view.Replacement.DecidedAt != nil {
		t.Fatalf("replacement_pending: %+v", view)
	}
	h.cloud.DecideReplacement(serverID, false)
	if view := expect("rechazada", AutoStateReplacementRejected, true, AutoIntentReplace, true); view.Replacement.DecidedAt == nil {
		t.Fatalf("replacement_rejected: %+v", view)
	}
	if _, _, err := h.service.AutoLink(ctx, h.autoInput(AutoIntentReplace)); client.AsAPIError(err) == nil {
		t.Fatalf("pedirlo otra vez: %v", err)
	}
	h.cloud.DecideReplacement(serverID, true)
	if view := expect("aprobada", AutoStateReadyReplacing, true, AutoIntentConnect, true); !view.Target.ReplacesInstallation ||
		view.Replacement != nil {
		t.Fatalf("ready_replacing: %+v", view)
	}
	h.cloud.ExpireReplacement(serverID)
	expect("vencida", AutoStateReplacementExpired, true, AutoIntentReplace, true)
	// La otra computadora se desconecta antes: «Pedir el cambio» vincula en ese momento (contrato 5 bis.8).
	h.cloud.Unlink(other, "by_installation")
	if _, _, err := h.service.AutoLink(ctx, h.autoInput(AutoIntentReplace)); err != nil || !h.cloud.Linked(serverID) {
		t.Fatalf("pedir el cambio sin la otra computadora vincula (5 bis.8): %v", err)
	}
	if _, err := h.service.Unlink(ctx, false); err != nil {
		t.Fatal(err)
	}

	// Lo que da la nube por ganchos: license_invalid con su motivo, un código desconocido, un estado de la solicitud
	// desconocido, una nube anterior a la 1.1.0 y un error que se reintenta.
	reply := func(body string, status int) {
		h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
			if request.Route == cloudtest.RouteAutoCheck {
				return &cloudtest.Reply{Status: status, Body: body}
			}
			return nil
		})
	}
	reply(`{"result":"rejected","link":null,"error":{"code":"license_invalid","message":"No se pudo comprobar.","retryable":false,"details":{"reason":"stale_revision"}},"cloud":null,"server_time":"2026-12-07T18:00:00.000000Z"}`, 200)
	if view := expect("licencia inválida", AutoStateLicenseInvalid, false, "", false); view.LicenseReason == nil ||
		*view.LicenseReason != "stale_revision" || view.Message != "No se pudo comprobar." || view.Cloud != nil {
		t.Fatalf("license_invalid: %+v", view)
	}
	reply(`{"result":"rejected","link":null,"error":{"code":"otro_codigo","message":"Algo nuevo.","retryable":false,"details":{}},"cloud":null,"server_time":"2026-12-07T18:00:00.000000Z"}`, 200)
	expect("otro código", AutoStateRejectedOther, true, "", false)
	reply(`{"result":"rejected","link":{"account_name":"A","branch_name":"B","replaces_installation":true},"error":{"code":"replacement_pending_approval","message":"m","retryable":false,"details":{}},"cloud":null,"replacement":{"status":"otro","requested_at":"2026-12-07T18:00:00.000000Z","decided_at":null},"server_time":"2026-12-07T18:00:00.000000Z"}`, 200)
	if view := expect("solicitud desconocida", AutoStateRejectedOther, true, "", false); view.Replacement != nil {
		t.Fatalf("rejected_other: %+v", view)
	}
	reply(`{"error":{"code":"not_found","message":"No existe.","retryable":false,"details":{}}}`, 404)
	if view := expect("nube anterior", AutoStateUnsupported, true, "", false); view.Message != "" || view.Problem != nil {
		t.Fatalf("unsupported: %+v", view)
	}
	reply(`{"error":{"code":"internal_error","message":"Falla.","retryable":true,"details":{}}}`, 500)
	if view := expect("falla", AutoStateFailed, true, "", false); client.AsAPIError(view.Problem) == nil {
		t.Fatalf("failed: %+v", view)
	}
	h.cloud.SetHook(nil)

	// Otro entorno: failed, sin consultar.
	production := cloudtest.New(t, cloudtest.Options{Environment: contract.EnvironmentProduction})
	view, err := h.service.AutoCheck(ctx, production.Address())
	var environment *OtherEnvironmentError
	if err != nil || view.State != AutoStateFailed || !errors.As(view.Problem, &environment) || production.Count(cloudtest.RouteAutoCheck) != 0 ||
		view.RecheckWaitSeconds != 120 {
		t.Fatalf("otro entorno: %+v %v", view, err)
	}

	// La misma computadora ya vinculada a esa sucursal en la nube (un respaldo restaurado sin el archivo de la
	// vinculación): already_linked, recuperar, sin la clave.
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	pastLink := client.New(client.Options{BaseURL: h.cloud.Address(), Environment: "test", Signer: h.manager, TestMode: true})
	license, _ := h.manager.CloudLicense()
	if _, err := pastLink.AutoLink(ctx, license.JWS, ""); err != nil {
		t.Fatal(err)
	}
	if view := expect("ya vinculada", AutoStateAlreadyLinked, false, AutoIntentRecover, true); view.Message != "" {
		t.Fatalf("already_linked: %+v", view)
	}

	// Vinculada en otra sucursal: linked_elsewhere con la vinculación de GET /status, sin la clave.
	h.cloud.SetAutoBranch("Otra cuenta", "Norte")
	if view := expect("en otra sucursal", AutoStateLinkedElsewhere, false, "", false); view.Elsewhere == nil ||
		view.Elsewhere.AccountName != autoAccount || view.Elsewhere.BranchName != autoBranch {
		t.Fatalf("linked_elsewhere: %+v", view)
	}

	// Sin la función «cloud»: not_applicable, sin consultar.
	before := h.autoCounts()
	h.fixture.Accept(h.manager, licensingtest.Perpetual(1, 1, 0))
	if view := h.autoCheck(); view.State != AutoStateNotApplicable || view.LinkCode != true || view.Intent != nil ||
		view.Fresh || h.autoCounts() != before {
		t.Fatalf("not_applicable: %+v", view)
	}
	h.noFailures()
}

// Lo que impide consultar, sin llamar a la nube: una vinculación vigente, la dirección, la firma negada y sin licencia.
func TestAutoCheckPreconditions(t *testing.T) {
	h := newAutoHarness(t)
	ctx := context.Background()
	if _, err := h.service.AutoCheck(ctx, "ftp://nube"); !errors.Is(err, client.ErrAddressInvalid) {
		t.Fatalf("dirección inválida: %v", err)
	}
	h.link()
	before := len(h.cloud.Requests())
	if _, err := h.service.AutoCheck(ctx, ""); !errors.Is(err, ErrAlreadyLinked) {
		t.Fatalf("vinculada: %v", err)
	}
	if _, _, err := h.service.AutoLink(ctx, AutoLinkInput{Intent: AutoIntentConnect, AccountName: "a", BranchName: "b"}); !errors.Is(err, ErrAlreadyLinked) {
		t.Fatalf("vincular ya vinculada: %v", err)
	}
	if _, err := h.service.UnlinkElsewhere(ctx, ""); err == nil {
		t.Fatal("desconectar en otra sucursal con una vinculación vigente")
	}
	if len(h.cloud.Requests()) != before {
		t.Fatal("con una vinculación vigente se llamó a la nube")
	}
	// Sin licencia vigente.
	fresh := licensingtest.New(t, nil)
	unlicensed := New(Options{Engine: h.engine, License: fresh.Start(), TestMode: true, store: &memoryStore{}, locker: h.locker,
		AutoCheckAddress: h.cloud.Address()})
	h.engine.Restore()
	if _, err := unlicensed.AutoCheck(ctx, ""); !errors.Is(err, ErrLicenseRequired) {
		t.Fatalf("sin licencia: %v", err)
	}
	// Una copia de la instalación no firma.
	h.fixture.SetMachine(licensingtest.OtherMachineID)
	copied := New(Options{Engine: h.engine, License: h.fixture.Start(), TestMode: true, store: &memoryStore{}, locker: h.locker,
		AutoCheckAddress: h.cloud.Address()})
	var signature *client.SignatureError
	if _, err := copied.AutoCheck(ctx, ""); !errors.As(err, &signature) {
		t.Fatalf("copiada: %v", err)
	}
	// Sin envío.
	if _, err := New(Options{}).AutoCheck(ctx, ""); !errors.Is(err, ErrDisabled) {
		t.Fatalf("sin motor: %v", err)
	}
	if view, err := New(Options{}).AutoStatus(ctx); err != nil || view.Available {
		t.Fatalf("lo guardado sin motor: %+v %v", view, err)
	}
	h.noFailures()
}

// AutoLink se compara con la última consulta (N3-D5) antes de tocar la nube y, con el 200, hace lo mismo que la clave:
// el archivo de la vinculación, el turno y adoptLink (la época y la carga inicial), y olvida la consulta.
func TestAutoLinkComparesAndUsesTheLinkPath(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	ctx := context.Background()
	input := h.autoInput(AutoIntentConnect)
	var changed *AutoTargetChangedError
	if _, _, err := h.service.AutoLink(ctx, input); !errors.As(err, &changed) || changed.Reason != "no_check" {
		t.Fatalf("sin consulta: %v", err)
	}
	h.autoCheck()
	wrongIntent := input
	wrongIntent.Intent = AutoIntentRecover
	if _, _, err := h.service.AutoLink(ctx, wrongIntent); !errors.As(err, &changed) || changed.Reason != "state" {
		t.Fatalf("otra intención: %v", err)
	}
	// Etapa N3.1: el destino es el branch_id de la consulta. Otro branch_id, o ninguno (una pantalla que no lo guardó),
	// es otro destino aunque los nombres sean los mismos.
	wrongTarget := input
	wrongTarget.BranchID = "0f0f0f0f-0000-4000-8000-00000000b0b0"
	if _, _, err := h.service.AutoLink(ctx, wrongTarget); !errors.As(err, &changed) || changed.Reason != "target" {
		t.Fatalf("otro destino: %v", err)
	}
	withoutBranch := input
	withoutBranch.BranchID = ""
	if _, _, err := h.service.AutoLink(ctx, withoutBranch); !errors.As(err, &changed) || changed.Reason != "target" {
		t.Fatalf("sin el branch_id de la consulta: %v", err)
	}
	otherAddress := input
	otherAddress.Address = "http://127.0.0.1:9"
	if _, _, err := h.service.AutoLink(ctx, otherAddress); !errors.As(err, &changed) || changed.Reason != "no_check" {
		t.Fatalf("otra dirección: %v", err)
	}
	if h.autoCounts()[1] != 0 {
		t.Fatal("una vinculación que no coincidía llegó a la nube")
	}
	result, attempt, err := h.service.AutoLink(ctx, input)
	if err != nil || result.Response.Link.BranchName != autoBranch || result.Target.AccountName != autoAccount ||
		result.ServerID != h.manager.ServerID() || attempt.BaseURL != h.cloud.BaseURL() || result.BaseURL != h.cloud.BaseURL() {
		t.Fatalf("vincular sin clave: %+v %+v %v", result, attempt, err)
	}
	if h.engine.Count("Link") != 1 || !h.cloud.Linked(h.manager.ServerID()) {
		t.Fatal("no se guardó la vinculación")
	}
	record, found := readLinkFile(h.linkFile)
	if !found || record.CloudURL != h.cloud.BaseURL() || record.LinkID != result.Response.Link.LinkID {
		t.Fatalf("archivo de la vinculación: %+v %v", record, found)
	}
	if state, err := h.engine.State(ctx); err != nil || !state.Linked || state.Link.BranchName != autoBranch {
		t.Fatalf("el motor: %+v %v", state, err)
	}
	if answer := h.service.lastAutoAnswer(h.licenseSHA(), h.manager.ServerID()); answer != nil {
		t.Fatal("vincular no olvidó la consulta")
	}
	license, _ := h.manager.CloudLicense()
	if h.store.get().LicenseDeliveredSHA256 != license.SHA256 {
		t.Fatal("la licencia presentada al vincular no quedó como entregada")
	}
	// Después, el ciclo envía como con la clave.
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(ctx)
	if len(h.cloud.Batches()) == 0 {
		t.Fatal("después de vincular sin clave el ciclo no envió")
	}
	h.noFailures()
}

func (h *harness) licenseSHA() string {
	license, _ := h.manager.CloudLicense()
	return license.SHA256
}

// UnlinkElsewhere (N3-D13): con linked_elsewhere, cierra en la nube la vinculación de este par en la otra sucursal sin
// tocar lo local ni adoptarla; sin esa consulta, no llama a la nube.
func TestUnlinkElsewhere(t *testing.T) {
	h := newAutoHarness(t)
	ctx := context.Background()
	var changed *AutoTargetChangedError
	if _, err := h.service.UnlinkElsewhere(ctx, ""); !errors.As(err, &changed) || changed.Reason != "no_check" {
		t.Fatalf("sin consulta: %v", err)
	}
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	h.autoCheck()
	if _, err := h.service.UnlinkElsewhere(ctx, ""); !errors.As(err, &changed) || changed.Reason != "state" {
		t.Fatalf("con ready: %v", err)
	}
	if h.cloud.Count(cloudtest.RouteUnlink) != 0 {
		t.Fatal("se desconectó sin linked_elsewhere")
	}
	// Este par vinculado con clave en «Centro» (fuera de esta base) y la sucursal de la conexión automática es otra.
	license, _ := h.manager.CloudLicense()
	direct := client.New(client.Options{BaseURL: h.cloud.Address(), Environment: "test", Signer: h.manager, TestMode: true})
	if _, err := direct.Link(ctx, "CLD-7K9M-2XQ4-HT6B", license.JWS); err != nil {
		t.Fatal(err)
	}
	h.cloud.SetAutoBranch("Otra cuenta", "Norte")
	h.clock.Advance(AutoCheckReuse)
	if view := h.autoCheck(); view.State != AutoStateLinkedElsewhere {
		t.Fatalf("en otra sucursal: %+v", view)
	}
	result, err := h.service.UnlinkElsewhere(ctx, "")
	if err != nil || !result.CloudUnlinked || result.AlreadyUnlinked || result.Elsewhere == nil ||
		result.Elsewhere.BranchName != autoBranch || h.cloud.Linked(h.manager.ServerID()) {
		t.Fatalf("desconectar en la otra sucursal: %+v %v", result, err)
	}
	if h.engine.Count("Link") != 0 || h.engine.Count("Unlink") != 0 {
		t.Fatal("desconectar en la otra sucursal tocó lo local")
	}
	if _, found := readLinkFile(h.linkFile); found {
		t.Fatal("se adoptó la vinculación de la otra sucursal")
	}
	// La consulta se olvidó: la siguiente consulta va a la nube y ya dice ready (la bandera sigue encendida).
	if view := h.autoCheck(); !view.Fresh || view.State != AutoStateReady || view.Target.BranchName != "Norte" {
		t.Fatalf("después de desconectar en la otra sucursal: %+v", view)
	}
	h.noFailures()
}

// Revisión R-1 (corrección), con una nube 1.1.0 (etapa N3.1: sin branch_id en la consulta, la regla de la N3 por
// nombre, contrato 17.5): el 200 de POST /links/auto con otro destino que el aceptado no se adopta (ni el archivo de la
// vinculación ni el motor), se cierra en la nube (by_installation, la bandera sigue encendida) y la consulta se olvida;
// AutoLink responde CLOUD_AUTO_TARGET_CHANGED (target) con los dos destinos para la auditoría. Si el cierre falla,
// tampoco se adopta, y la consulta siguiente dice already_linked con el destino real. Con la 1.1.1, el mismo caso es un
// branch_mismatch (TestAutoLinkBranchMismatchNeverLinks) o, si la nube no hiciera la comprobación 6 bis, otro branch_id
// en el 200 (TestAutoLinkRefusesAnotherBranchIDFromTheCloud).
func TestAutoLinkRefusesAnotherDestinationFromTheCloud(t *testing.T) {
	h := newAutoHarness(t)
	ctx := context.Background()
	serverID := h.manager.ServerID()
	h.cloud.SetWithoutBranchID(true)
	input := AutoLinkInput{Intent: AutoIntentConnect, AccountName: autoAccount, BranchName: autoBranch}
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	if view := h.autoCheck(); view.Target == nil || view.Target.BranchID != "" {
		t.Fatalf("la nube 1.1.0 no trae branch_id: %+v", view.Target)
	}
	h.cloud.SetAutoBranch("Otra Cuenta, S.A. de C.V.", "Norte")
	_, attempt, err := h.service.AutoLink(ctx, input)
	var changed *AutoTargetChangedError
	if !errors.As(err, &changed) || changed.Reason != "target" || attempt.CloudPlace == nil ||
		attempt.CloudPlace.BranchName != "Norte" || attempt.CloudLinkID == "" || attempt.CloudClosed == nil || !*attempt.CloudClosed ||
		attempt.Target == nil || attempt.Target.BranchName != autoBranch {
		t.Fatalf("otro destino en el 200: %+v %v", attempt, err)
	}
	if expected := h.expectedBranchIDs(); len(expected) != 1 || expected[0] != nil {
		t.Fatalf("sin branch_id en la consulta no se manda expected_branch_id: %v", expected)
	}
	if state, _ := h.engine.State(ctx); state.Linked || h.engine.Count("Link") != 0 {
		t.Fatal("se adoptó una vinculación a un destino que nadie aceptó")
	}
	if _, found := readLinkFile(h.linkFile); found {
		t.Fatal("se escribió el archivo de una vinculación que nadie aceptó")
	}
	if h.cloud.Linked(serverID) || h.cloud.UnlinkReason(serverID) != "by_installation" {
		t.Fatalf("la vinculación de otro destino no se cerró en la nube: %q", h.cloud.UnlinkReason(serverID))
	}
	if h.service.lastAutoAnswer(h.licenseSHA(), serverID) != nil {
		t.Fatal("la consulta no se olvidó")
	}
	// La consulta siguiente dice el destino real (la bandera sigue encendida: ready con «Norte»).
	if view := h.autoCheck(); !view.Fresh || view.State != AutoStateReady || view.Target.BranchName != "Norte" {
		t.Fatalf("después del cierre: %+v", view)
	}

	// El cierre en la nube falla: tampoco se adopta; la consulta siguiente dice already_linked con el destino real.
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	h.clock.Advance(AutoCheckReuse)
	h.autoCheck()
	h.cloud.SetAutoBranch("Otra Cuenta, S.A. de C.V.", "Norte")
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteUnlink {
			return cloudtest.ErrorReply(503, client.CodeUnavailable, true, nil)
		}
		return nil
	})
	_, attempt, err = h.service.AutoLink(ctx, input)
	if !errors.As(err, &changed) || attempt.CloudClosed == nil || *attempt.CloudClosed || h.engine.Count("Link") != 0 {
		t.Fatalf("con el cierre fallido: %+v %v", attempt, err)
	}
	h.cloud.SetHook(nil)
	if view := h.autoCheck(); view.State != AutoStateAlreadyLinked || view.Target.BranchName != "Norte" || view.Intent == nil ||
		*view.Intent != AutoIntentRecover {
		t.Fatalf("después del cierre fallido: %+v", view)
	}
	h.noFailures()
}

// Revisión R-2 (corrección): una a la vez **por host**: con una consulta de una llave en curso, la de otra llave del
// mismo host (aquí, otra revisión de la licencia) espera a que termine; nunca hay dos a la vez contra la misma nube.
func TestAutoCheckOneAtATimePerHost(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	var mutex sync.Mutex
	inFlight, most := 0, 0
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoCheck {
			mutex.Lock()
			inFlight++
			most = max(most, inFlight)
			mutex.Unlock()
			time.Sleep(200 * time.Millisecond)
			mutex.Lock()
			inFlight--
			mutex.Unlock()
		}
		return nil
	})
	first := make(chan AutoCheckView, 1)
	go func() {
		view, _ := h.service.AutoCheck(context.Background(), "")
		first <- view
	}()
	deadline := time.Now().Add(10 * time.Second)
	for h.cloud.Count(cloudtest.RouteAutoCheck) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	h.acceptCloudLicense()
	second := h.autoCheck()
	firstView := <-first
	if most != 1 || h.cloud.Count(cloudtest.RouteAutoCheck) != 2 || firstView.State != AutoStateReady ||
		second.State != AutoStateReady || !second.Fresh {
		t.Fatalf("dos llaves del mismo host: %d a la vez, %d consultas; %+v %+v", most, h.cloud.Count(cloudtest.RouteAutoCheck),
			firstView, second)
	}
	h.noFailures()
}

// Revisión R-7 (corrección): dos vinculaciones con la clave a la vez: una llega a la nube y la otra ve la primera
// (CLOUD_ALREADY_LINKED), sin una segunda vinculación local.
func TestTwoKeyLinksAtOnce(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteLinks {
			time.Sleep(300 * time.Millisecond)
		}
		return nil
	})
	problems := make([]error, 2)
	var group sync.WaitGroup
	for index := range problems {
		group.Go(func() {
			_, problems[index] = h.service.Link(context.Background(), h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B")
		})
	}
	group.Wait()
	already := 0
	for _, problem := range problems {
		if errors.Is(problem, ErrAlreadyLinked) {
			already++
		} else if problem != nil {
			t.Fatalf("vincular a la vez: %v", problem)
		}
	}
	if h.cloud.Count(cloudtest.RouteLinks) != 1 || h.engine.Count("Link") != 1 || already != 1 {
		t.Fatalf("dos vinculaciones con clave a la vez: %d en la nube, %d locales, %d ya vinculadas", h.cloud.Count(cloudtest.RouteLinks),
			h.engine.Count("Link"), already)
	}
}

// Revisión R-8 (corrección): si la nube vinculó y lo local falla, el error lleva la vinculación que respondió la nube.
func TestAutoLinkLocalSaveErrorCarriesTheCloudLink(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	h.autoCheck()
	h.engine.SetLinkError(errors.New("disco lleno"))
	_, _, err := h.service.AutoLink(context.Background(), h.autoInput(AutoIntentConnect))
	var local *LocalSaveError
	if !errors.As(err, &local) || local.Link.LinkID == "" || local.Link.BranchName != autoBranch || local.Link.AccountName != autoAccount {
		t.Fatalf("el error de guardado local: %v", err)
	}
}

// recordingLicense registra el orden de los oyentes de OnLicenseAccepted.
type recordingLicense struct {
	LicenseSource
	listeners []func()
}

func (license *recordingLicense) OnLicenseAccepted(notify func()) {
	license.listeners = append(license.listeners, notify)
}

// Observación O-1 de la Fase D (corrección): el primer oyente enciende la bandera de la consulta de fondo y el segundo
// despierta al trabajo, así que el ciclo despertado ya la ve.
func TestLicenseAcceptedFlagBeforeWake(t *testing.T) {
	h := newAutoHarness(t)
	recording := &recordingLicense{LicenseSource: h.manager}
	service := New(Options{Engine: h.engine, License: recording, store: h.store, locker: h.locker})
	if len(recording.listeners) != 2 {
		t.Fatalf("oyentes: %d", len(recording.listeners))
	}
	recording.listeners[0]()
	if !service.autoPending.Load() || len(service.wake) != 0 {
		t.Fatal("el primer oyente debía encender la bandera, sin despertar todavía")
	}
	recording.listeners[1]()
	if len(service.wake) != 1 {
		t.Fatal("el segundo oyente debía despertar al trabajo")
	}
}

// Revisión R-12: una espera del host que vino de un 503 unavailable con Retry-After (no de rate_limited) también hace
// que la vinculación y la consulta respondan la espera (CLOUD_BUSY en las rutas) sin llamar a la nube.
func TestHostWaitFromAnUnavailableAnswer(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	ctx := context.Background()
	input := h.autoInput(AutoIntentConnect)
	h.autoCheck()
	h.clock.Advance(AutoCheckReuse)
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoCheck {
			unavailable := cloudtest.ErrorReply(503, client.CodeUnavailable, true, nil)
			unavailable.Header = cloudtest.RetryAfter(300)
			return unavailable
		}
		return nil
	})
	if view := h.autoCheck(); view.State != AutoStateFailed || view.RecheckWaitSeconds != 300 {
		t.Fatalf("503 con Retry-After: %+v", view)
	}
	h.cloud.SetHook(nil)
	h.clock.Advance(60 * time.Second)
	before := h.autoCounts()
	_, _, err := h.service.AutoLink(ctx, input)
	var busy *HostBusyError
	if !errors.As(err, &busy) || busy.RetryAfter != 240*time.Second || busy.Cloud.Code != client.CodeUnavailable {
		t.Fatalf("vincular durante la espera de un 503: %v", err)
	}
	view := h.autoCheck()
	if !errors.As(view.Problem, &busy) || busy.RetryAfter != 240*time.Second || view.RecheckWaitSeconds != 240 || view.Fresh {
		t.Fatalf("consultar durante la espera de un 503: %+v", view)
	}
	if h.autoCounts() != before {
		t.Fatalf("durante la espera se llamó a la nube: %v → %v", before, h.autoCounts())
	}
	h.clock.Advance(240 * time.Second)
	if view := h.autoCheck(); !view.Fresh || view.State != AutoStateReady {
		t.Fatalf("después de la espera: %+v", view)
	}
	h.noFailures()
}

// Revisión R-10: después de olvidar lo consultado con una consulta en curso, la llamada siguiente no se queda con la
// respuesta de antes de olvidar: espera a que termine la consulta en curso (nunca dos a la vez contra la misma nube) y
// después consulta otra vez.
func TestAutoCheckAfterForgetWaitsAndAsksAgain(t *testing.T) {
	h := newAutoHarness(t)
	var mutex sync.Mutex
	inFlight, most := 0, 0
	release := make(chan struct{})
	var once sync.Once
	opened := func() { once.Do(func() { close(release) }) }
	// Si la prueba falla antes de soltar la primera consulta, se suelta igual (la nube simulada espera sus peticiones
	// al cerrarse).
	t.Cleanup(opened)
	firstSeen := false
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route != cloudtest.RouteAutoCheck {
			return nil
		}
		mutex.Lock()
		inFlight++
		most = max(most, inFlight)
		first := !firstSeen
		firstSeen = true
		mutex.Unlock()
		defer func() {
			mutex.Lock()
			inFlight--
			mutex.Unlock()
		}()
		if first {
			// La primera consulta ve la nube de antes (sin la sucursal) y tarda.
			<-release
			return &cloudtest.Reply{Status: 200, Body: `{"result":"rejected","link":null,"error":{"code":"branch_not_ready",` +
				`"message":"Aún no.","retryable":false,"details":{}},"cloud":null,"server_time":"2026-12-07T18:00:00.000000Z"}`}
		}
		return nil
	})
	before := make(chan AutoCheckView, 1)
	go func() {
		view, _ := h.service.AutoCheck(context.Background(), "")
		before <- view
	}()
	deadline := time.Now().Add(10 * time.Second)
	for h.cloud.Count(cloudtest.RouteAutoCheck) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	// Mientras la primera consulta (sin sucursal) sigue en curso, el propietario crea la sucursal y algo olvida lo
	// consultado.
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	h.service.forgetAutoCheck()
	after := make(chan AutoCheckView, 1)
	go func() {
		view, _ := h.service.AutoCheck(context.Background(), "")
		after <- view
	}()
	time.Sleep(200 * time.Millisecond)
	if h.cloud.Count(cloudtest.RouteAutoCheck) != 1 {
		t.Fatal("con la consulta de antes de olvidar en curso, empezó otra")
	}
	opened()
	first, second := <-before, <-after
	if first.State != AutoStateBranchNotReady || second.State != AutoStateReady || !second.Fresh ||
		h.cloud.Count(cloudtest.RouteAutoCheck) != 2 || most != 1 {
		t.Fatalf("después de olvidar: %s, %s (fresh %t), %d consultas, %d a la vez", first.State, second.State, second.Fresh,
			h.cloud.Count(cloudtest.RouteAutoCheck), most)
	}
	h.noFailures()
}
