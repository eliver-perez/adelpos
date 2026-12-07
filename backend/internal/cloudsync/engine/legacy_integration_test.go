//go:build integration

package engine

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/epoch"
)

// legacyBatch escribe, como la importación (con adel.legacy_import y el lote en «importing» dentro de su
// transacción), un lote con n pagos del historial anterior que termina con status. during corre en esa misma
// transacción (para reemplazar el lote anterior).
func legacyBatch(t *testing.T, pool *pgxpool.Pool, status string, payments int, during func(tx pgx.Tx, id string)) string {
	t.Helper()
	id := newUUID()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT set_config('adel.legacy_import', $1, true)", id); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO app.legacy_import_batches(id, status, package_fingerprint, format_version,
            timezone, started_at) VALUES ($1, 'importing', repeat('ab', 32), 1, 'America/Mexico_City', now())`, id); err != nil {
		t.Fatal(err)
	}
	if during != nil {
		during(tx, id)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO app.legacy_payments(batch_id, legacy_id, legacy_sale_id, method, method_name,
            amount, paid_at, sale_status)
        SELECT $1, g, g, 'cash', 'Efectivo', g * 10.5, now() - g * interval '1 hour', 'paid' FROM generate_series(1, $2) AS g`,
		id, payments); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE app.legacy_import_batches SET status = $2, completed_at = now(), validation = '{}',
            replaced_at = CASE WHEN $2 = 'replaced' THEN now() END WHERE id = $1`, id, status); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return id
}

// sentInEpoch cuenta los registros de un tipo que llegaron en la época vigente de la nube simulada, por flujo.
func sentInEpoch(sim *cloudSim, recordType string, stream string) map[string]int {
	out := map[string]int{}
	for _, batch := range sim.applied {
		if batch.epoch != sim.epoch || batch.stream != stream {
			continue
		}
		for _, record := range batch.records {
			if record.Type == recordType {
				out[record.ID]++
			}
		}
	}
	return out
}

// lastHistoryBatch es el último lote history de la época vigente.
func lastHistoryBatch(t *testing.T, sim *cloudSim) appliedBatch {
	t.Helper()
	for index := len(sim.applied) - 1; index >= 0; index-- {
		if batch := sim.applied[index]; batch.epoch == sim.epoch && batch.stream == contract.StreamHistory {
			return batch
		}
	}
	t.Fatal("sin lotes history")
	return appliedBatch{}
}

// El historial del sistema anterior en la carga inicial (guía 5, paso 6; contrato 11.5 y 12.3): las filas de un lote
// que la nube ya tiene completo no se vuelven a mandar en una época nueva; los renglones de legacy_import_batches
// viajan siempre; el corte del historial va al final del último lote history; un reemplazo (lote nuevo, el anterior
// reemplazado y sus filas borradas, con la semilla nueva en la misma transacción) manda solo las filas del lote nuevo;
// y si conviven filas de un lote completo y de otro que no, se omiten solo las del completo.
func TestHistoryLegacyBatches(t *testing.T) {
	pool := testDatabase(t)
	seed(t, pool)
	ctx := context.Background()
	first := legacyBatch(t, pool, "completed", 130, nil)
	e := newEngine(t, nil)
	e.limits.historyRecords = 24
	sim := newCloudSim(t)
	sim.strict = true
	link(t, e, nil)
	settle(t, e, sim)
	if got := sentInEpoch(sim, "legacy_payments", contract.StreamHistory); len(got) != 130 {
		t.Fatalf("filas del historial en la primera carga: %d", len(got))
	}
	last := lastHistoryBatch(t, sim)
	if final := last.records[len(last.records)-1]; final.Type != contract.TypeLedgerCheckpoint {
		t.Fatalf("el último lote history no termina con el corte del historial: %s", final.Type)
	}
	for _, result := range sim.checkpoints {
		if len(result.mismatch) > 0 {
			t.Fatalf("un corte no cuadra: %+v", result)
		}
	}
	compareWithDatabase(t, pool, sim)

	// La nube ya tiene el lote completo: una época nueva no reenvía sus filas, pero sí su renglón y el corte.
	if err := e.SetLegacyComplete(ctx, []string{first, first, ""}); err != nil {
		t.Fatal(err)
	}
	state, err := e.State(ctx)
	if err != nil || len(state.LegacyBatchesComplete) != 1 || state.LegacyBatchesComplete[0] != first {
		t.Fatalf("lotes completos guardados: %v %v", state.LegacyBatchesComplete, err)
	}
	if err := e.NewEpoch(ctx, "prueba"); err != nil {
		t.Fatal(err)
	}
	settle(t, e, sim)
	if got := sentInEpoch(sim, "legacy_payments", contract.StreamHistory); len(got) != 0 {
		t.Fatalf("se reenviaron %d filas de un lote completo", len(got))
	}
	if got := sentInEpoch(sim, "legacy_import_batches", contract.StreamHistory); got[first] != 1 {
		t.Fatalf("el renglón del lote no viajó: %v", got)
	}
	last = lastHistoryBatch(t, sim)
	if final := last.records[len(last.records)-1]; final.Type != contract.TypeLedgerCheckpoint {
		t.Fatal("sin el corte del historial en la época nueva")
	}
	state, err = e.State(ctx)
	if err != nil || state.History.TotalRecords != state.History.SentRecords {
		t.Fatalf("total de la carga: %+v %v", state.History, err)
	}

	// Un reemplazo, como lo hace la importación: el lote nuevo, el anterior reemplazado con sus filas borradas y la
	// semilla nueva, en una sola transacción.
	second := legacyBatch(t, pool, "completed", 70, func(tx pgx.Tx, id string) {
		if _, err := tx.Exec(ctx, "DELETE FROM app.legacy_payments WHERE batch_id = $1", first); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `UPDATE app.legacy_import_batches SET status = 'replaced', replaced_at = now(),
                replaced_by = $2 WHERE id = $1`, first, id); err != nil {
			t.Fatal(err)
		}
		if err := epoch.RenewSeed(ctx, tx); err != nil {
			t.Fatal(err)
		}
	})
	before := sim.epoch
	settle(t, e, sim)
	if sim.epoch == before {
		t.Fatal("el reemplazo no empezó una época nueva")
	}
	if got := sentInEpoch(sim, "legacy_payments", contract.StreamHistory); len(got) != 70 {
		t.Fatalf("filas del lote nuevo: %d", len(got))
	}
	batches := sentInEpoch(sim, "legacy_import_batches", contract.StreamHistory)
	if batches[first] != 1 || batches[second] != 1 {
		t.Fatalf("renglones de los lotes: %v", batches)
	}
	compareWithDatabase(t, pool, sim)

	// Filas de un lote completo junto a las de otro que no: se omiten solo las del completo.
	third := legacyBatch(t, pool, "replaced", 40, nil)
	if err := e.SetLegacyComplete(ctx, []string{second}); err != nil {
		t.Fatal(err)
	}
	if err := e.NewEpoch(ctx, "prueba"); err != nil {
		t.Fatal(err)
	}
	e.limits.pagesPerTransaction = 2
	settle(t, e, sim)
	got := sentInEpoch(sim, "legacy_payments", contract.StreamHistory)
	if len(got) != 40 {
		t.Fatalf("filas mezcladas: %d", len(got))
	}
	for id := range got {
		if id[:36] != third {
			t.Fatalf("viajó una fila de un lote completo: %s", id)
		}
	}
}
