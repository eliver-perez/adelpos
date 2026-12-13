package cloudsync

import (
	"context"
	"errors"
	"slices"
	"testing"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
)

// Revisión independiente de la etapa N3.1, solo la regla de §2 de docs/etapas/ETAPA_N3_1_NUBE_BRANCH_ID.md: «nunca se
// vincula a una sucursal distinta de la que la persona aceptó». Cada prueba de este archivo demuestra un hallazgo del
// revisor (docs/ETAPA_N3_1_AVANCE.md, «Revisión independiente»): fallaba con el código revisado (3a4c7932) y pasa con la
// corrección (recoverLink solo adopta la vinculación del archivo).

// failRoutes es un gancho de la nube simulada que responde 503 unavailable en esas rutas (la nube falla un rato).
func failRoutes(routes ...string) func(cloudtest.Request) *cloudtest.Reply {
	return func(request cloudtest.Request) *cloudtest.Reply {
		if slices.Contains(routes, request.Route) {
			return cloudtest.ErrorReply(503, client.CodeUnavailable, true, nil)
		}
		return nil
	}
}

// R-1 (menor). recoverLink (operations.go) adopta lo que responda GET /status para el par, sin comparar su link_id con el
// del archivo de la vinculación (cloud-link.json). Si ese archivo quedó de una vinculación anterior (aquí: la nube
// vinculó, pero la parte local falló con CLOUD_LOCAL_SAVE_FAILED y GET /status no respondía; también pasa al restaurar
// un respaldo de antes de vincular) y después la conexión automática cae en el camino de la revisión R-1 de la N3 (el
// 200 es de otra sucursal y el cierre en la nube falla), el ciclo siguiente adopta esa otra sucursal, que nadie aceptó,
// y empieza a enviarle datos. El 200 de otra sucursal solo puede llegar con una nube 1.1.0 (la regla por nombre que §2.6
// conserva) o con una nube que no haga la comprobación 6 bis; con una 1.1.1 que la hace, la nube responde
// branch_mismatch y no hay nada que adoptar.
//
// Pasos (los dos casos): (1) la persona acepta «Centro»; la nube vincula (L1), pero aquí no se pudo guardar: queda el
// archivo con L1 y la base sin vincular. (2) La nube no responde GET /status: el ciclo no recupera L1 y el archivo se
// queda. (3) El propietario mueve la licencia a «Norte»: la consulta dice linked_elsewhere y la persona presiona
// «Desconectar» (UnlinkElsewhere cierra L1 en la nube y no toca el archivo). (4) La consulta dice ready «Norte» y la
// persona lo acepta; entre la consulta y el botón el propietario mueve la licencia a «Sur». La nube vincula a «Sur» (L3);
// Go no lo adopta y responde CLOUD_AUTO_TARGET_CHANGED, pero el cierre en la nube falla. (5) La nube vuelve a responder
// y corre un ciclo: recoverLink lee el archivo (L1), GET /status responde L3 («Sur») y se adopta.
//
// Corrección propuesta: en recoverLink, adoptar solo si response.Link.LinkID es el link_id del archivo; si no, borrar el
// archivo y no adoptar (la consulta dirá already_linked con el destino real y recuperarla pide aceptar el aviso).
func TestRevisionN31R1RecoverLinkAdoptsAnUnacceptedBranch(t *testing.T) {
	cases := []struct {
		name  string
		cloud func(h *harness)
	}{
		{"nube 1.1.0, regla de la N3 por nombre", func(h *harness) { h.cloud.SetWithoutBranchID(true) }},
		{"nube 1.1.1 sin la comprobación 6 bis", func(h *harness) { h.cloud.SetIgnoreExpectedBranch(true) }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			h := newAutoHarness(t)
			ctx := context.Background()
			serverID := h.manager.ServerID()
			test.cloud(h)
			var changed *AutoTargetChangedError

			// (1) «Centro», aceptada; la parte local falla después del 200.
			h.cloud.SetAutoBranch(autoAccount, "Centro")
			centro := h.autoCheck()
			if centro.State != AutoStateReady || centro.Target.BranchName != "Centro" {
				t.Fatalf("la consulta con Centro: %+v", centro)
			}
			h.engine.SetLinkError(errors.New("lock_timeout"))
			_, _, err := h.service.AutoLink(ctx, inputFrom(centro, AutoIntentConnect))
			var local *LocalSaveError
			if !errors.As(err, &local) {
				t.Fatalf("se esperaba CLOUD_LOCAL_SAVE_FAILED: %v", err)
			}
			h.engine.SetLinkError(nil)
			stale, found := readLinkFile(h.linkFile)
			if !found || stale.LinkID != local.Link.LinkID {
				t.Fatalf("el archivo de la vinculación aceptada: %+v %v", stale, found)
			}

			// (2) GET /status no responde: el ciclo no recupera y el archivo se queda.
			h.cloud.SetHook(failRoutes(cloudtest.RouteStatus))
			h.service.Cycle(ctx)
			if state, _ := h.engine.State(ctx); state.Linked {
				t.Fatal("el ciclo recuperó sin GET /status")
			}
			if _, found := readLinkFile(h.linkFile); !found {
				t.Fatal("el archivo debía quedarse mientras GET /status no responde")
			}

			// (3) La licencia pasa a «Norte»: linked_elsewhere y «Desconectar» la otra vinculación (solo en la nube).
			h.cloud.SetAutoBranch(autoAccount, "Norte")
			elsewhere := h.autoCheck()
			if elsewhere.State != AutoStateLinkedElsewhere {
				t.Fatalf("linked_elsewhere: %+v", elsewhere)
			}
			if _, err := h.service.UnlinkElsewhere(ctx, ""); err != nil {
				t.Fatalf("desconectar la otra vinculación: %v", err)
			}
			if _, found := readLinkFile(h.linkFile); !found {
				t.Fatal("UnlinkElsewhere no toca el archivo (así lo dice su comentario)")
			}

			// (4) La persona acepta «Norte»; la licencia pasa a «Sur» antes del botón y el cierre en la nube falla.
			norte := h.autoCheck()
			if norte.State != AutoStateReady || norte.Target.BranchName != "Norte" {
				t.Fatalf("la consulta con Norte: %+v", norte)
			}
			h.cloud.SetAutoBranch(autoAccount, "Sur")
			h.cloud.SetHook(failRoutes(cloudtest.RouteStatus, cloudtest.RouteUnlink))
			_, attempt, err := h.service.AutoLink(ctx, inputFrom(norte, AutoIntentConnect))
			if !errors.As(err, &changed) || changed.Reason != "target" || attempt.CloudClosed == nil ||
				*attempt.CloudClosed {
				t.Fatalf("el camino de R-1 de la N3 con el cierre fallido: %+v %v", attempt, err)
			}
			if state, _ := h.engine.State(ctx); state.Linked || !h.cloud.Linked(serverID) {
				t.Fatal("la preparación: nada adoptado aquí y la nube vinculada a «Sur»")
			}

			// (5) La nube vuelve a responder y corre el ciclo (con un lote de ventas por enviar).
			h.cloud.SetHook(nil)
			h.engine.SetLiveToBuild(1)
			h.service.Cycle(ctx)
			state, _ := h.engine.State(ctx)
			if state.Linked && state.Link.BranchName == "Sur" {
				t.Fatalf("recoverLink adoptó la vinculación a «%s — %s» (link_id %s), que nadie aceptó: la persona "+
					"aceptó «Norte» y el archivo de la vinculación era de otra (link_id %s, «Centro»); lotes que la "+
					"nube recibió después: %v", state.Link.AccountName, state.Link.BranchName, state.Link.LinkID,
					stale.LinkID, h.sent())
			}
			if state.Linked {
				t.Fatalf("se adoptó una vinculación que nadie aceptó: %+v", state.Link)
			}
		})
	}
}
