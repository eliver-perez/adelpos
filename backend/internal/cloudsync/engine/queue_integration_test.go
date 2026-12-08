//go:build integration

package engine

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// queued lee la cola de un flujo: secuencia, batch_id, número de registros, complete y posiciones.
type queued struct {
	sequence  int64
	batchID   string
	count     int
	complete  bool
	positions []int64
	body      []byte
}

func queue(t *testing.T, e *Engine, stream string) []queued {
	t.Helper()
	rows, err := e.pool.Query(context.Background(), `SELECT sequence, batch_id::text, record_count, complete, outbox_positions, body
        FROM app.cloud_batches WHERE stream = $1 ORDER BY sequence`, stream)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []queued
	for rows.Next() {
		var item queued
		if err := rows.Scan(&item.sequence, &item.batchID, &item.count, &item.complete, &item.positions, &item.body); err != nil {
			t.Fatal(err)
		}
		parsed, problem := contract.ParseBatch(item.body)
		if problem != nil || parsed.Sequence != item.sequence || parsed.BatchID != item.batchID || len(parsed.Records) != item.count {
			t.Fatalf("el cuerpo no coincide con la cola: %v", problem)
		}
		out = append(out, item)
	}
	return out
}

// payload_too_large: el lote se divide en dos lotes nuevos con su secuencia y la siguiente, los pendientes posteriores
// recorren su secuencia (con su cuerpo vuelto a codificar y el mismo batch_id), el segundo se queda con las posiciones
// de salida y con complete; la nube recibe todo en orden y queda igual que la base. Un lote de un registro no se divide.
func TestSplitPayloadTooLarge(t *testing.T) {
	pool := testDatabase(t)
	seed(t, pool)
	ctx := context.Background()
	for index := range 12 {
		if _, err := insertCategoryCommitted(ctx, pool, index); err != nil {
			t.Fatal(err)
		}
	}
	e := newEngine(t, &fakeRecords{})
	e.limits.maxRecords = 4
	sim := newCloudSim(t)
	// Toda la carga inicial en un solo lote (complete: true), que se divide.
	link(t, e, nil)
	if built, err := e.BuildHistory(ctx); err != nil || !built {
		t.Fatalf("la carga en un lote: %v %v", built, err)
	}
	history := queue(t, e, contract.StreamHistory)
	if len(history) != 1 || !history[0].complete || history[0].count < 10 {
		t.Fatalf("la carga en un lote: %d lotes", len(history))
	}
	batch, err := e.Pending(ctx, contract.StreamHistory)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Split(ctx, batch); err != nil {
		t.Fatal(err)
	}
	halves := queue(t, e, contract.StreamHistory)
	if len(halves) != 2 || halves[0].complete || !halves[1].complete || halves[0].count+halves[1].count != history[0].count ||
		halves[0].batchID == history[0].batchID || halves[1].batchID == history[0].batchID || halves[0].sequence != 1 ||
		halves[1].sequence != 2 {
		t.Fatalf("la carga dividida: %d lotes", len(halves))
	}
	first, _ := contract.ParseBatch(halves[0].body)
	second, _ := contract.ParseBatch(halves[1].body)
	if first.History.SentRecords != int64(halves[0].count) || second.History.SentRecords != int64(history[0].count) ||
		first.History.Complete || !second.History.Complete {
		t.Fatalf("history de las mitades: %+v %+v", first.History, second.History)
	}
	state, err := e.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if state.HistoryNextSequence != 3 {
		t.Fatalf("siguiente secuencia history: %d", state.HistoryNextSequence)
	}
	settle(t, e, sim)
	compareWithDatabase(t, pool, sim)

	// live: tres lotes pendientes de una lectura; se divide el primero.
	for index := range 10 {
		if _, err := pool.Exec(ctx, "UPDATE app.catalog_categories SET name = $1 WHERE name = $2",
			fmt.Sprintf("Dividida %02d", index), fmt.Sprintf("Época %03d", index)); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := e.BuildLive(ctx, "servidor", false); err != nil || n != 3 {
		t.Fatalf("lotes live: %d %v", n, err)
	}
	before := queue(t, e, contract.StreamLive)
	batch, err = e.Pending(ctx, contract.StreamLive)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Split(ctx, batch); err != nil {
		t.Fatal(err)
	}
	after := queue(t, e, contract.StreamLive)
	if len(after) != 4 || after[0].sequence != before[0].sequence || after[3].sequence != before[2].sequence+1 ||
		after[0].count+after[1].count != before[0].count || len(after[0].positions) != 0 ||
		!slices.Equal(after[1].positions, before[0].positions) || after[2].batchID != before[1].batchID ||
		after[3].batchID != before[2].batchID || !slices.Equal(after[2].positions, before[1].positions) {
		t.Fatalf("live dividido: antes %d lotes, después %d", len(before), len(after))
	}
	settle(t, e, sim)
	compareWithDatabase(t, pool, sim)
	var outbox int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM app.cloud_outbox").Scan(&outbox); err != nil || outbox != 0 {
		t.Fatalf("la tabla de salida quedó con %d renglones %v", outbox, err)
	}

	// Un lote de un solo registro no se divide.
	if _, err := pool.Exec(ctx, "UPDATE app.catalog_categories SET name = 'Sola' WHERE name = 'Dividida 00'"); err != nil {
		t.Fatal(err)
	}
	if n, err := e.BuildLive(ctx, "servidor", false); err != nil || n != 1 {
		t.Fatalf("un lote: %d %v", n, err)
	}
	batch, err = e.Pending(ctx, contract.StreamLive)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Split(ctx, batch); err == nil {
		t.Fatal("se dividió un lote de un registro")
	}
	if len(queue(t, e, contract.StreamLive)) != 1 {
		t.Fatal("el lote de un registro cambió al no poder dividirse")
	}
}

// El envío no toma candados: con los once candados consultivos de AD-EL POS tomados por otra sesión y una transacción
// de una venta abierta (con renglones de salida sin confirmar y renglones bloqueados), todo el motor corre sin esperar;
// sus sesiones nunca quedan con un candado consultivo; los renglones de salida de la transacción abierta sobreviven a
// la época nueva y al vaciado sin vinculación, y salen después.
func TestEngineTakesNoLocks(t *testing.T) {
	pool := testDatabase(t)
	f := seed(t, pool)
	ctx := context.Background()
	for index := range 15 {
		if _, err := insertCategoryCommitted(ctx, pool, index); err != nil {
			t.Fatal(err)
		}
	}
	// Terminales para cambiar después (el disparador de versión del catálogo toma su candado: con los candados tomados,
	// los cambios de la prueba van en tablas que no lo usan).
	if _, err := pool.Exec(ctx, `INSERT INTO app.devices(name, secret_hash) SELECT 'Para cambiar ' || g, 'hash-cambio-' || g
        FROM generate_series(1, 8) AS g`); err != nil {
		t.Fatal(err)
	}
	holder, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Release()
	for key := int64(7820148301); key <= 7820148311; key++ {
		if _, err := holder.Exec(ctx, "SELECT pg_advisory_lock($1)", key); err != nil {
			t.Fatal(err)
		}
	}
	defer holder.Exec(context.Background(), "SELECT pg_advisory_unlock_all()")
	open, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer open.Rollback(context.Background())
	if _, err := open.Exec(ctx, "UPDATE app.devices SET name = 'Venta abierta' WHERE id = $1", f.device); err != nil {
		t.Fatal(err)
	}
	if _, err := insertCashOperation(ctx, open, f, 99); err != nil {
		t.Fatal(err)
	}

	e := newEngine(t, &fakeRecords{})
	e.limits.historyRecords = 5
	e.limits.maxRecords = 3
	sim := newCloudSim(t)
	step := func(name string, fn func(ctx context.Context) error) {
		t.Helper()
		stepCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if err := fn(stepCtx); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	step("vincular", func(ctx context.Context) error {
		_, err := e.Link(ctx, "http://127.0.0.1:9/api/v1", LinkInfo{LinkID: newUUID(), LinkedAt: time.Now()}, nil, "")
		return err
	})
	step("carga y live", func(context.Context) error { settle(t, e, sim); return nil })
	if !sim.complete {
		t.Fatal("la carga no terminó")
	}
	step("cambiar terminales", func(ctx context.Context) error {
		_, err := pool.Exec(ctx, "UPDATE app.devices SET name = name || ' cambiada' WHERE name LIKE 'Para cambiar %'")
		return err
	})
	step("armar live", func(ctx context.Context) error { _, err := e.BuildLive(ctx, "servidor", true); return err })
	step("dividir", func(ctx context.Context) error {
		batch, err := e.Pending(ctx, contract.StreamLive)
		if err != nil {
			return err
		}
		return e.Split(ctx, batch)
	})
	step("enviar", func(context.Context) error { settle(t, e, sim); return nil })
	step("época", func(ctx context.Context) error { _, err := e.CheckEpoch(ctx); return err })
	step("época nueva", func(ctx context.Context) error { return e.NewEpoch(ctx, "prueba") })
	step("carga otra vez", func(context.Context) error { settle(t, e, sim); return nil })
	step("estado", func(ctx context.Context) error {
		state, err := e.State(ctx)
		if err == nil && state.Transactions.OldestWriterStartedAt.IsZero() {
			return fmt.Errorf("el estado no ve la transacción abierta: %+v", state.Transactions)
		}
		return err
	})
	step("desvincular", e.Unlink)
	step("vaciar sin vinculación", e.PurgeUnlinked)
	var advisory int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks l JOIN pg_stat_activity a ON a.pid = l.pid
        WHERE l.locktype = 'advisory' AND a.application_name = $1`, engineApplication).Scan(&advisory); err != nil || advisory != 0 {
		t.Fatalf("el motor quedó con %d candados consultivos %v", advisory, err)
	}
	// La transacción abierta confirma: sus renglones de salida siguen ahí (nadie los borró ni los esperó).
	if err := open.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var outbox int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM app.cloud_outbox").Scan(&outbox); err != nil || outbox != 2 {
		t.Fatalf("renglones de la transacción abierta: %d %v", outbox, err)
	}
	if err := e.PurgeUnlinked(ctx); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM app.cloud_outbox").Scan(&outbox); err != nil || outbox != 0 {
		t.Fatalf("sin vinculación la salida se vacía: %d %v", outbox, err)
	}
}

// Los renglones de una transacción que sigue abierta al fijar S0 no se borran y salen por live cuando confirma.
func TestOpenTransactionAcrossS0(t *testing.T) {
	pool := testDatabase(t)
	f := seed(t, pool)
	ctx := context.Background()
	open, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer open.Rollback(context.Background())
	id, err := insertCashOperation(ctx, open, f, 55)
	if err != nil {
		t.Fatal(err)
	}
	e := newEngine(t, &fakeRecords{})
	sim := newCloudSim(t)
	link(t, e, nil)
	settle(t, e, sim)
	if _, found := sim.records[simKey{"cash_operations", id}]; found {
		t.Fatal("viajó un registro sin confirmar")
	}
	if err := open.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	settle(t, e, sim)
	record, found := sim.records[simKey{"cash_operations", id}]
	if !found || record.version != 1 {
		t.Fatalf("el registro confirmado después de S0 no llegó por live: %+v", record)
	}
	compareWithDatabase(t, pool, sim)
}
