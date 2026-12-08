//go:build integration

package engine

import (
	"context"
	"slices"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// Con los registros propios de verdad (internal/cloudsync/records, Fase D): la carga inicial, la foto de las cuentas
// abiertas y el corte posterior a la carga (con el conteo de los tipos leídos en varias páginas) pasan la revisión de
// la nube y cuadran; después, con escritores concurrentes, live sigue exacto; el corte de arranque sale solo si el
// último tiene más de 24 horas, y cuadra.
func TestEngineWithRealRecords(t *testing.T) {
	pool := testDatabase(t)
	f := seed(t, pool)
	w := newWorkload(t, pool, f)
	w.preload(120, 60, 60, 30)
	e := newEngine(t, nil)
	e.limits.historyRecords = 29
	e.limits.maxRecords = 40
	sim := newCloudSim(t)
	sim.strict = true
	link(t, e, nil)
	ctx := context.Background()
	if _, err := e.BuildLive(ctx, "servidor-de-prueba", true); err != nil {
		t.Fatal(err)
	}
	settle(t, e, sim)
	state, err := e.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(sim.checkpoints) != 1 || !sim.checkpoints[0].compared || len(sim.checkpoints[0].mismatch) > 0 {
		t.Fatalf("el corte posterior a la carga: %+v", sim.checkpoints)
	}
	for _, name := range state.History.MultiPage {
		if !slices.Contains(sim.checkpoints[0].tables, name) {
			t.Fatalf("el corte posterior a la carga no cuenta %s: %v", name, sim.checkpoints[0].tables)
		}
	}
	if len(state.History.MultiPage) < 4 {
		t.Fatalf("tipos leídos en varias páginas: %v", state.History.MultiPage)
	}
	photo := sim.records[simKey{contract.TypeOpenAccounts, contract.OpenAccountsID}]
	if photo.version != 1 || photo.deleted || photo.data == "" {
		t.Fatalf("la foto de las cuentas abiertas: %+v", photo)
	}
	compareWithDatabase(t, pool, sim)

	runWhileWriting(t, e, sim, w, 6, 3*time.Second, time.Second, nil, nil)
	compareWithDatabase(t, pool, sim)
	for index, result := range sim.checkpoints {
		if len(result.mismatch) > 0 {
			t.Fatalf("el corte %d no cuadra: %v", index, result.mismatch)
		}
	}

	// Al arrancar con el último corte de hace más de 24 horas, sale el de arranque; sin arrancar, no.
	before := len(sim.checkpoints)
	e.now = func() time.Time { return time.Now().Add(25 * time.Hour) }
	if _, err := e.BuildLive(ctx, "servidor-de-prueba", true); err != nil {
		t.Fatal(err)
	}
	drain(t, e, sim)
	if len(sim.checkpoints) != before+1 || len(sim.checkpoints[before].mismatch) > 0 || !sim.checkpoints[before].compared {
		t.Fatalf("el corte de arranque: %+v", sim.checkpoints[before:])
	}
	state, err = e.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if e.startup || state.LastCheckpointAt.Before(time.Now().Add(24*time.Hour)) {
		t.Fatalf("el corte de arranque quedó registrado: %v %v", e.startup, state.LastCheckpointAt)
	}
}
