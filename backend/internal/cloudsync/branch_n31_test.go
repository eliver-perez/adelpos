package cloudsync

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
)

// Etapa N3.1 (especificación docs/etapas/ETAPA_N3_1_NUBE_BRANCH_ID.md §2 y §3; contrato 1.1.1, secciones 5 bis.3,
// 5 bis.5 a 5 bis.7 y 17.5): el destino de la conexión automática se confirma por el branch_id de la consulta, que se
// manda como expected_branch_id en los tres botones; con branch_mismatch no se vincula y hay que aceptar otra vez; con el
// mismo branch_id y otro nombre se vincula con el nombre nuevo; y con una nube 1.1.0 (sin branch_id) se usa la regla de
// la N3 por nombre. La nube simulada decide como la 1.1.1 (o como la 1.1.0, con SetWithoutBranchID).

// expectedBranchIDs es el expected_branch_id de cada POST /links/auto que recibió la nube, en orden (nil si no vino).
func (h *harness) expectedBranchIDs() []*string {
	h.t.Helper()
	var expected []*string
	for _, request := range h.cloud.Requests() {
		if request.Route != cloudtest.RouteAutoLink {
			continue
		}
		var body map[string]any
		if err := json.Unmarshal(request.Body, &body); err != nil {
			h.t.Fatalf("cuerpo de POST /links/auto: %v", err)
		}
		value, found := body["expected_branch_id"]
		if !found {
			expected = append(expected, nil)
			continue
		}
		text, _ := value.(string)
		expected = append(expected, &text)
	}
	return expected
}

// lastExpected es el expected_branch_id de la última POST /links/auto («sin» si no vino).
func (h *harness) lastExpected() string {
	h.t.Helper()
	expected := h.expectedBranchIDs()
	if len(expected) == 0 {
		h.t.Fatal("ninguna POST /links/auto llegó a la nube")
	}
	if last := expected[len(expected)-1]; last != nil {
		return *last
	}
	return "sin"
}

// §2.1 y §2.2: la consulta guarda link.branch_id y los tres botones («Aceptar y conectar», «Recuperar la conexión» y
// «Pedir el cambio») lo mandan como expected_branch_id. Ninguna POST /links/auto llega sin él.
func TestAutoLinkSendsTheBranchIDInTheThreeButtons(t *testing.T) {
	h := newAutoHarness(t)
	ctx := context.Background()
	serverID := h.manager.ServerID()
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	branchID := h.cloud.AutoBranchID()

	// «Aceptar y conectar».
	ready := h.autoCheck()
	if ready.State != AutoStateReady || ready.Target == nil || ready.Target.BranchID != branchID {
		t.Fatalf("la consulta debía guardar el branch_id de la sucursal (%s): %+v", branchID, ready.Target)
	}
	if stored := h.service.lastAutoAnswer(h.licenseSHA(), serverID); stored == nil || stored.view.Target.BranchID != branchID {
		t.Fatal("lo guardado de la consulta no trae el branch_id")
	}
	result, _, err := h.service.AutoLink(ctx, inputFrom(ready, AutoIntentConnect))
	if err != nil || result.BranchID != branchID || result.Target.BranchID != branchID || h.lastExpected() != branchID {
		t.Fatalf("aceptar y conectar: %+v %v (expected_branch_id %s)", result, err, h.lastExpected())
	}

	// «Recuperar la conexión»: desconectada solo aquí (la nube sigue vinculada), la consulta dice already_linked.
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteUnlink {
			return cloudtest.ErrorReply(503, client.CodeUnavailable, true, nil)
		}
		return nil
	})
	if _, err := h.service.Unlink(ctx, true); err != nil {
		t.Fatal(err)
	}
	h.cloud.SetHook(nil)
	recovered := h.autoCheck()
	if recovered.State != AutoStateAlreadyLinked || recovered.Target.BranchID != branchID {
		t.Fatalf("already_linked con el branch_id: %+v", recovered)
	}
	if _, _, err := h.service.AutoLink(ctx, inputFrom(recovered, AutoIntentRecover)); err != nil || h.lastExpected() != branchID {
		t.Fatalf("recuperar la conexión: %v (expected_branch_id %s)", err, h.lastExpected())
	}
	if _, err := h.service.Unlink(ctx, false); err != nil {
		t.Fatal(err)
	}

	// «Pedir el cambio»: otra computadora conectada; la nube guarda la solicitud (409) con el branch_id de la consulta.
	other := "4f0c0a6e-1a2b-4c3d-8e4f-5a6b7c8d9e0f"
	h.cloud.LinkOther(other)
	replace := h.autoCheck()
	if replace.State != AutoStateReplacementAvailable || replace.Target.BranchID != branchID {
		t.Fatalf("replacement_available con el branch_id: %+v", replace)
	}
	if _, _, err := h.service.AutoLink(ctx, inputFrom(replace, AutoIntentReplace)); client.AsAPIError(err) == nil ||
		client.AsAPIError(err).Code != client.CodeReplacementPendingApproval || h.lastExpected() != branchID {
		t.Fatalf("pedir el cambio: %v (expected_branch_id %s)", err, h.lastExpected())
	}
	if h.cloud.ReplacementStatus(serverID) != "pending" {
		t.Fatal("la nube no guardó la solicitud")
	}

	for index, value := range h.expectedBranchIDs() {
		if value == nil || *value != branchID {
			t.Fatalf("la vinculación %d llegó a la nube sin el branch_id de la consulta: %v", index+1, value)
		}
	}
	h.noFailures()
}

// §2.4: entre la consulta y el botón, el propietario movió la licencia a otra sucursal **con los mismos nombres** (la
// regla de la N3 por nombre la habría aceptado). La nube responde branch_mismatch: no se vincula ni se guarda nada, la
// consulta se olvida y el mismo botón no vuelve a llamar a la nube hasta consultar otra vez; la consulta nueva trae el
// otro branch_id, y lo aceptado antes (el branch_id viejo) ya no vincula. Solo la aceptación del destino nuevo vincula.
// Con «Pedir el cambio», branch_mismatch tampoco guarda la solicitud de reemplazo.
func TestAutoLinkBranchMismatchNeverLinks(t *testing.T) {
	h := newAutoHarness(t)
	ctx := context.Background()
	serverID := h.manager.ServerID()
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	accepted := h.autoCheck()
	oldBranch := accepted.Target.BranchID
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	newBranch := h.cloud.AutoBranchID()
	if newBranch == oldBranch {
		t.Fatal("la nube simulada no cambió de sucursal")
	}

	_, attempt, err := h.service.AutoLink(ctx, inputFrom(accepted, AutoIntentConnect))
	var changed *AutoTargetChangedError
	if !errors.As(err, &changed) || changed.Reason != AutoReasonBranchMismatch || changed.Cloud == nil ||
		changed.Cloud.Code != client.CodeBranchMismatch || client.AsAPIError(err) == nil {
		t.Fatalf("con branch_mismatch: %v", err)
	}
	if attempt.Target == nil || attempt.Target.BranchID != oldBranch || attempt.CloudPlace != nil || h.lastExpected() != oldBranch {
		t.Fatalf("el intento: %+v (expected_branch_id %s)", attempt, h.lastExpected())
	}
	if state, _ := h.engine.State(ctx); state.Linked || h.engine.Count("Link") != 0 || h.cloud.Linked(serverID) {
		t.Fatal("branch_mismatch vinculó")
	}
	if _, found := readLinkFile(h.linkFile); found {
		t.Fatal("branch_mismatch escribió el archivo de la vinculación")
	}
	if h.service.lastAutoAnswer(h.licenseSHA(), serverID) != nil {
		t.Fatal("branch_mismatch no olvidó la consulta")
	}
	// El mismo botón otra vez (sin consultar): no llega a la nube.
	links := h.cloud.Count(cloudtest.RouteAutoLink)
	if _, _, err := h.service.AutoLink(ctx, inputFrom(accepted, AutoIntentConnect)); !errors.As(err, &changed) ||
		changed.Reason != "no_check" || h.cloud.Count(cloudtest.RouteAutoLink) != links {
		t.Fatalf("el botón otra vez sin consultar: %v", err)
	}
	// La consulta nueva trae el destino nuevo; lo aceptado antes no vincula, solo el destino nuevo.
	again := h.autoCheck()
	if !again.Fresh || again.State != AutoStateReady || again.Target.BranchID != newBranch {
		t.Fatalf("la consulta después de branch_mismatch: %+v", again)
	}
	if _, _, err := h.service.AutoLink(ctx, inputFrom(accepted, AutoIntentConnect)); !errors.As(err, &changed) ||
		changed.Reason != "target" || h.cloud.Count(cloudtest.RouteAutoLink) != links {
		t.Fatalf("lo aceptado antes con el destino nuevo guardado: %v", err)
	}
	result, _, err := h.service.AutoLink(ctx, inputFrom(again, AutoIntentConnect))
	if err != nil || result.BranchID != newBranch || h.lastExpected() != newBranch || !h.cloud.Linked(serverID) {
		t.Fatalf("aceptar el destino nuevo: %+v %v", result, err)
	}
	if _, err := h.service.Unlink(ctx, false); err != nil {
		t.Fatal(err)
	}

	// «Pedir el cambio» con branch_mismatch: tampoco guarda la solicitud.
	other := "4f0c0a6e-1a2b-4c3d-8e4f-5a6b7c8d9e0f"
	h.cloud.LinkOther(other)
	replace := h.autoCheck()
	if replace.State != AutoStateReplacementAvailable {
		t.Fatalf("replacement_available: %+v", replace)
	}
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	if _, _, err := h.service.AutoLink(ctx, inputFrom(replace, AutoIntentReplace)); !errors.As(err, &changed) ||
		changed.Reason != AutoReasonBranchMismatch {
		t.Fatalf("pedir el cambio con branch_mismatch: %v", err)
	}
	if h.cloud.ReplacementStatus(serverID) != "" {
		t.Fatal("branch_mismatch guardó una solicitud de reemplazo")
	}
	h.noFailures()
}

// §2.3: con el mismo branch_id y otro nombre, es la misma sucursal renombrada: se vincula y queda con el nombre nuevo.
// Primero, renombrada entre la consulta y el botón (lo guardado tiene el nombre viejo); después, con lo guardado ya con
// el nombre nuevo (otra terminal volvió a consultar) y la pantalla todavía con el viejo.
func TestAutoLinkSameBranchIDOtherName(t *testing.T) {
	h := newAutoHarness(t)
	ctx := context.Background()
	serverID := h.manager.ServerID()
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	branchID := h.cloud.AutoBranchID()
	shown := h.autoCheck()
	h.cloud.RenameAutoBranch(autoAccount, "Centro Histórico")
	result, _, err := h.service.AutoLink(ctx, inputFrom(shown, AutoIntentConnect))
	if err != nil || result.Response.Link.BranchName != "Centro Histórico" || result.BranchID != branchID ||
		result.Target.BranchName != autoBranch || h.lastExpected() != branchID {
		t.Fatalf("renombrada entre la consulta y el botón: %+v %v", result, err)
	}
	if state, _ := h.engine.State(ctx); !state.Linked || state.Link.BranchName != "Centro Histórico" {
		t.Fatalf("el motor debía quedar con el nombre nuevo: %+v", state)
	}
	if !h.cloud.Linked(serverID) || h.cloud.Count(cloudtest.RouteUnlink) != 0 {
		t.Fatal("la vinculación de la sucursal renombrada no debía cerrarse")
	}
	if _, err := h.service.Unlink(ctx, false); err != nil {
		t.Fatal(err)
	}

	// Lo guardado ya con el nombre nuevo y la pantalla con el viejo: el mismo branch_id, se vincula.
	h.cloud.RenameAutoBranch("Restaurante Renombrado", "Sucursal Uno")
	shown = h.autoCheck()
	h.cloud.RenameAutoBranch("Restaurante Renombrado", "Sucursal Dos")
	h.clock.Advance(AutoCheckReuse)
	if stored := h.autoCheck(); !stored.Fresh || stored.Target.BranchID != branchID || stored.Target.BranchName != "Sucursal Dos" {
		t.Fatalf("la consulta de otra terminal: %+v", stored)
	}
	result, _, err = h.service.AutoLink(ctx, inputFrom(shown, AutoIntentConnect))
	if err != nil || result.Response.Link.BranchName != "Sucursal Dos" || result.Response.Link.AccountName != "Restaurante Renombrado" {
		t.Fatalf("con lo guardado renombrado: %+v %v", result, err)
	}
	h.noFailures()
}

// §2.6 y contrato 17.5: contra una nube 1.1.0 (la consulta sin branch_id) no se manda expected_branch_id y el destino se
// confirma por los nombres, como en la N3: otro nombre en la pantalla no llega a la nube, y un 200 con otro nombre no
// se adopta y se cierra. Si la consulta sí trajo el branch_id (1.1.1) y la vinculación la responde una 1.1.0 (sin
// branch_id en el 200), la nube no confirmó el destino: no se adopta.
func TestAutoLinkWithACloudWithoutBranchID(t *testing.T) {
	h := newAutoHarness(t)
	ctx := context.Background()
	serverID := h.manager.ServerID()
	h.cloud.SetWithoutBranchID(true)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	shown := h.autoCheck()
	if shown.State != AutoStateReady || shown.Target.BranchID != "" {
		t.Fatalf("la consulta de una nube 1.1.0: %+v", shown.Target)
	}
	var changed *AutoTargetChangedError
	otherName := inputFrom(shown, AutoIntentConnect)
	otherName.BranchName = "Norte"
	if _, _, err := h.service.AutoLink(ctx, otherName); !errors.As(err, &changed) || changed.Reason != "target" ||
		h.cloud.Count(cloudtest.RouteAutoLink) != 0 {
		t.Fatalf("otro nombre con una nube 1.1.0: %v", err)
	}
	withBranch := inputFrom(shown, AutoIntentConnect)
	withBranch.BranchID = "0f0f0f0f-0000-4000-8000-00000000b0b0"
	if _, _, err := h.service.AutoLink(ctx, withBranch); !errors.As(err, &changed) || changed.Reason != "target" {
		t.Fatalf("un branch_id que la consulta no trajo: %v", err)
	}
	result, _, err := h.service.AutoLink(ctx, inputFrom(shown, AutoIntentConnect))
	if err != nil || result.BranchID != "" || h.lastExpected() != "sin" || !h.cloud.Linked(serverID) {
		t.Fatalf("vincular con una nube 1.1.0: %+v %v (expected_branch_id %s)", result, err, h.lastExpected())
	}
	if _, err := h.service.Unlink(ctx, false); err != nil {
		t.Fatal(err)
	}

	// Renombrada entre la consulta y el botón: con la 1.1.0 no hay con qué saber que es la misma; la regla de la N3.
	shown = h.autoCheck()
	h.cloud.RenameAutoBranch(autoAccount, "Centro Histórico")
	if _, attempt, err := h.service.AutoLink(ctx, inputFrom(shown, AutoIntentConnect)); !errors.As(err, &changed) ||
		changed.Reason != "target" || attempt.CloudClosed == nil || !*attempt.CloudClosed || h.engine.Count("Link") != 1 {
		t.Fatalf("renombrada con una nube 1.1.0: %+v %v", attempt, err)
	}

	// La consulta de una 1.1.1 y la vinculación de una 1.1.0: el 200 sin branch_id no se adopta.
	h.cloud.SetWithoutBranchID(false)
	h.cloud.RenameAutoBranch(autoAccount, autoBranch)
	shown = h.autoCheck()
	if shown.Target.BranchID == "" {
		t.Fatalf("la consulta de la 1.1.1: %+v", shown.Target)
	}
	h.cloud.SetWithoutBranchID(true)
	if _, attempt, err := h.service.AutoLink(ctx, inputFrom(shown, AutoIntentConnect)); !errors.As(err, &changed) ||
		changed.Reason != "target" || attempt.CloudClosed == nil || h.lastExpected() != shown.Target.BranchID ||
		h.engine.Count("Link") != 1 {
		t.Fatalf("el 200 sin branch_id: %+v %v", attempt, err)
	}
	h.noFailures()
}

// Revisión R-1 con la 1.1.1: una nube que no hiciera la comprobación 6 bis (ignora expected_branch_id) y respondiera un
// 200 con otro branch_id, aunque con los mismos nombres. No se adopta, se cierra en la nube y el intento lleva los dos
// branch_id para la auditoría.
func TestAutoLinkRefusesAnotherBranchIDFromTheCloud(t *testing.T) {
	h := newAutoHarness(t)
	ctx := context.Background()
	serverID := h.manager.ServerID()
	h.cloud.SetIgnoreExpectedBranch(true)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	shown := h.autoCheck()
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	moved := h.cloud.AutoBranchID()
	_, attempt, err := h.service.AutoLink(ctx, inputFrom(shown, AutoIntentConnect))
	var changed *AutoTargetChangedError
	if !errors.As(err, &changed) || changed.Reason != "target" || attempt.CloudPlace == nil || attempt.CloudPlace.BranchID != moved ||
		attempt.Target == nil || attempt.Target.BranchID != shown.Target.BranchID || attempt.CloudClosed == nil || !*attempt.CloudClosed {
		t.Fatalf("otro branch_id en el 200: %+v %v", attempt, err)
	}
	if state, _ := h.engine.State(ctx); state.Linked || h.engine.Count("Link") != 0 || h.cloud.Linked(serverID) ||
		h.cloud.UnlinkReason(serverID) != "by_installation" {
		t.Fatal("se adoptó o no se cerró una vinculación con otro branch_id")
	}
	h.noFailures()
}
