//go:build integration

package engine

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// El recorrido completo sin escritores concurrentes: sin vincular no sale nada y la salida se vacía; al vincular, la
// carga inicial manda la base completa (con la identidad de soporte fuera) en lotes de varias páginas y live manda los
// cambios con su versión; el corte posterior a la carga sale después del 200 del último lote y cuenta los tipos leídos
// en varias páginas; desvincular descarta todo.
func TestEngineLinkLoadAndLive(t *testing.T) {
	pool := testDatabase(t)
	f := seed(t, pool)
	ctx := context.Background()
	records := &fakeRecords{}
	e := newEngine(t, records)
	e.limits.historyRecords = 7
	e.limits.maxRecords = 8
	for index := range 30 {
		if _, err := pool.Exec(ctx, "INSERT INTO app.catalog_categories(name, color) VALUES ($1, 'red')",
			fmt.Sprintf("Categoría %02d", index)); err != nil {
			t.Fatal(err)
		}
	}

	// Sin vincular: nada que armar, y la tabla de salida se vacía.
	if n, err := e.BuildLive(ctx, "servidor", true); err != nil || n != 0 {
		t.Fatalf("sin vincular: %d %v", n, err)
	}
	if built, err := e.BuildHistory(ctx); err != nil || built {
		t.Fatalf("sin vincular, la carga: %v %v", built, err)
	}
	if changed, err := e.CheckEpoch(ctx); err != nil || changed {
		t.Fatalf("sin vincular, la época: %v %v", changed, err)
	}
	if err := e.PurgeUnlinked(ctx); err != nil {
		t.Fatal(err)
	}
	state, err := e.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if state.Linked || state.OutboxRows != 0 || state.Epoch == "" || !contract.ValidDataEpoch(state.Epoch) {
		t.Fatalf("sin vincular: %+v", state)
	}

	sim := newCloudSim(t)
	link(t, e, nil)
	state, err = e.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Linked || state.Link.BranchName != "Centro" || state.EpochReason != ReasonLink || state.History.StartedAt.IsZero() ||
		state.LiveNextSequence != 1 || state.HistoryNextSequence != 1 || state.History.Complete {
		t.Fatalf("vinculada: %+v", state)
	}
	settle(t, e, sim)
	compareWithDatabase(t, pool, sim)
	if sim.historyHits[simKey{"users", ""}] != 0 {
		t.Fatal("imposible")
	}
	for key, hits := range sim.historyHits {
		if hits != 1 {
			t.Fatalf("%s %s llegó %d veces por history", key.recordType, key.id, hits)
		}
	}
	// La identidad de soporte no viaja.
	for key := range sim.records {
		if key.recordType == "users" || key.recordType == "roles" {
			var reserved bool
			if err := pool.QueryRow(ctx, `SELECT coalesce((SELECT support FROM app.users WHERE id::text = $1),
                    (SELECT reserved FROM app.roles WHERE id::text = $1))`, key.id).Scan(&reserved); err != nil || reserved {
				t.Fatalf("viajó la identidad de soporte: %s %v", key.recordType, err)
			}
		}
	}
	state, err = e.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !state.History.Complete || state.History.SentRecords != state.History.TotalRecords || state.PendingHistory != 0 ||
		!slices.Contains(state.History.MultiPage, "catalog_categories") || state.LastCheckpointAt.IsZero() ||
		state.LastAcceptedAt.IsZero() || state.OpenAccountsVersion != 1 {
		t.Fatalf("después de la carga: %+v", state)
	}
	// El corte posterior a la carga: uno solo, por live, después del cierre, con el conteo de los tipos leídos en más
	// de una página, y cuadra.
	if len(sim.checkpoints) != 1 || !sim.checkpoints[0].compared || len(sim.checkpoints[0].mismatch) > 0 ||
		!slices.Contains(sim.checkpoints[0].tables, "catalog_categories") {
		t.Fatalf("corte posterior a la carga: %+v", sim.checkpoints)
	}
	requested := records.requestedTypes()
	if len(requested) != 1 || !slices.Equal(requested[0], state.History.MultiPage) {
		t.Fatalf("tipos contados: %v contra %v", requested, state.History.MultiPage)
	}

	// Cambios: una columna que viaja, una que no, un borrado, un alta y la identidad de soporte.
	var category string
	if err := pool.QueryRow(ctx, "SELECT id::text FROM app.catalog_categories ORDER BY name LIMIT 1").Scan(&category); err != nil {
		t.Fatal(err)
	}
	statements := []string{
		"UPDATE app.catalog_categories SET name = 'Renombrada' WHERE id = '" + category + "'",
		"UPDATE app.catalog_categories SET color = 'green' WHERE name = 'Categoría 05'",
		"DELETE FROM app.catalog_categories WHERE name = 'Categoría 06'",
		"INSERT INTO app.catalog_categories(name, color) VALUES ('Nueva', 'red')",
		"UPDATE app.users SET display_name = 'Soporte cambiado' WHERE support",
		"UPDATE app.devices SET last_seen_at = now() + interval '1 minute'",
		"UPDATE app.inventory_stock SET quantity = 3",
	}
	for _, statement := range statements {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	// Una transacción deshecha nunca viaja.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := insertItem(ctx, tx, f, "deshecho"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	before := len(sim.sent)
	if n := cycle(t, e, sim, false); n != 1 {
		t.Fatalf("los cambios salen en un lote: %d", n)
	}
	var versions []string
	for _, sent := range sim.sent[before:] {
		versions = append(versions, fmt.Sprintf("%s/%d/%v", sent.record.Type, sent.record.Version, sent.record.Deleted))
		if sent.record.Type == "users" {
			t.Fatal("viajó un cambio de la identidad de soporte")
		}
		if sent.record.Type == "catalog_categories" && sent.record.Version < 2 {
			t.Fatalf("un cambio por live con versión %d", sent.record.Version)
		}
	}
	if len(sim.sent)-before != 3 {
		t.Fatalf("registros del cambio: %v", versions)
	}
	compareWithDatabase(t, pool, sim)
	var outbox int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM app.cloud_outbox").Scan(&outbox); err != nil || outbox != 0 {
		t.Fatalf("la tabla de salida quedó con %d renglones %v", outbox, err)
	}

	// Desvincular descarta todo; sin vinculación la salida se vacía en cada ciclo.
	if _, err := pool.Exec(ctx, "UPDATE app.catalog_categories SET name = 'Otra vez' WHERE id = $1", category); err != nil {
		t.Fatal(err)
	}
	if n, err := e.BuildLive(ctx, "servidor", false); err != nil || n != 1 {
		t.Fatalf("un lote pendiente: %d %v", n, err)
	}
	if err := e.Unlink(ctx); err != nil {
		t.Fatal(err)
	}
	if batch, err := e.Pending(ctx, contract.StreamLive); err != nil || batch != nil {
		t.Fatalf("pendientes después de desvincular: %v %v", batch, err)
	}
	if _, err := pool.Exec(ctx, "UPDATE app.catalog_categories SET name = 'Sin vincular' WHERE id = $1", category); err != nil {
		t.Fatal(err)
	}
	if err := e.PurgeUnlinked(ctx); err != nil {
		t.Fatal(err)
	}
	state, err = e.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if state.Linked || state.OutboxRows != 0 || state.PendingLive != 0 || !state.History.StartedAt.IsZero() {
		t.Fatalf("desvinculada: %+v", state)
	}
}
