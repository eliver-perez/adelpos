package cloudsync

import (
	"context"
	"slices"
	"testing"

	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
)

// Etapa N1, correcciones de la revisión, con el motor simulado: la lista de lotes completos del historial anterior
// (observación O1 del revisor 1) y el recorrido por partes de una diferencia grande (hallazgo H1 del revisor 3).

const (
	legacyA = "11111111-1111-4111-8111-111111111111"
	legacyB = "22222222-2222-4222-8222-222222222222"
	legacyC = "33333333-3333-4333-8333-333333333333"
)

// data.legacy_batches_complete se guarda tal como llega en la respuesta de un lote, también vacía: un lote que la nube
// ya no tiene completo (porque se reemplazó) deja de omitirse en la carga inicial siguiente.
func TestEmptyLegacyListIsSaved(t *testing.T) {
	h := newHarness(t, 1)
	h.cloud.SetLegacyComplete([]string{legacyA})
	h.link()
	if got := h.engine.Legacy(); !slices.Equal(got, []string{legacyA}) {
		t.Fatalf("la lista de la vinculación: %v", got)
	}
	h.cloud.SetLegacyComplete([]string{})
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(context.Background())
	if got := h.engine.Legacy(); len(got) != 0 {
		t.Fatalf("la lista vacía no se guardó: %v", got)
	}
	h.noFailures()
}

// Antes de la carga inicial de cada época, la lista viene de la nube en esa misma época (guía 5): si la época cambió
// dentro del mismo proceso y ningún lote de la época nueva recibió todavía su 200, se consulta GET /status antes de
// armar el primer lote history; si un lote live de la época nueva ya trajo la lista, no hace falta.
func TestLegacyListConsultedBeforeEachLoad(t *testing.T) {
	h := newHarness(t, 2)
	ctx := context.Background()
	h.cloud.SetLegacyComplete([]string{legacyA})
	h.link()
	h.service.Cycle(ctx)
	if h.cloud.Count(cloudtest.RouteStatus) != 0 {
		t.Fatal("la carga de la época de la vinculación consultó otra vez el estado")
	}

	// La lista de la nube cambia y empieza otra época en este proceso (por indicación de soporte).
	h.cloud.SetLegacyComplete([]string{legacyB})
	if _, err := h.service.NewEpoch(ctx); err != nil {
		t.Fatal(err)
	}
	calls := len(h.engine.Calls())
	h.service.Cycle(ctx)
	if h.cloud.Count(cloudtest.RouteStatus) != 1 {
		t.Fatalf("antes de la carga de la época nueva se consultó el estado %d veces", h.cloud.Count(cloudtest.RouteStatus))
	}
	after := h.engine.Calls()[calls:]
	set, build := slices.Index(after, "SetLegacyComplete"), slices.Index(after, "BuildHistory")
	if set < 0 || build < 0 || set > build {
		t.Fatalf("la lista no se guardó antes de armar la carga: %v", after)
	}
	if got := h.engine.Legacy(); !slices.Equal(got, []string{legacyB}) {
		t.Fatalf("la lista de la época nueva: %v", got)
	}

	// Otra época cuyo primer 200 es de un lote live: la lista llega en su respuesta y no se consulta el estado.
	h.cloud.SetLegacyComplete([]string{legacyC})
	if _, err := h.service.NewEpoch(ctx); err != nil {
		t.Fatal(err)
	}
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(ctx)
	if h.cloud.Count(cloudtest.RouteStatus) != 1 {
		t.Fatalf("con la lista de un lote live se consultó otra vez el estado: %d", h.cloud.Count(cloudtest.RouteStatus))
	}
	if got := h.engine.Legacy(); !slices.Equal(got, []string{legacyC}) {
		t.Fatalf("la lista de la respuesta del lote: %v", got)
	}
	h.noFailures()
}

// A media recorrida de una diferencia grande (State.LiveBacklog), el trabajo arma la parte siguiente en cuanto salió la
// anterior, en el mismo ciclo; sin recorrido, live se arma una vez por ciclo, como siempre.
func TestLiveBacklogIsSentInTheSameCycle(t *testing.T) {
	h := newHarness(t, 0)
	ctx := context.Background()
	h.link()
	h.service.Cycle(ctx)
	h.engine.SetLiveParts(3, 2)
	builds, before := h.engine.Count("BuildLive"), len(h.cloud.Batches())
	if wait := h.service.Cycle(ctx); wait != DefaultInterval {
		t.Fatalf("espera después del recorrido: %s", wait)
	}
	if sent, built := len(h.cloud.Batches())-before, h.engine.Count("BuildLive")-builds; sent != 8 || built != 4 {
		t.Fatalf("el recorrido en un ciclo: %d lotes, %d armados", sent, built)
	}
	if state, _ := h.engine.State(ctx); state.LiveBacklog || state.PendingLive != 0 {
		t.Fatalf("después del recorrido: %+v", state)
	}
	h.engine.SetLiveToBuild(2)
	builds = h.engine.Count("BuildLive")
	h.service.Cycle(ctx)
	if built := h.engine.Count("BuildLive") - builds; built != 1 {
		t.Fatalf("sin recorrido, live se armó %d veces en un ciclo", built)
	}
	h.noFailures()
}
