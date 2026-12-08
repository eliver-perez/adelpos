//go:build integration

package engine

// Etapa N1, correcciones de la revisión (hallazgo H1 del revisor 3; decisión N1-GF1-D1): después de una pausa larga del
// envío, live recorre la diferencia acumulada por partes, cada una con su tope. Nada se pierde ni llega dos veces por la
// misma versión, la versión de cada registro siempre crece aunque su contenido se lea después de la instantánea objetivo
// (contrato 8.5), ningún corte sale a media recorrida y el siguiente cuadra (contrato 12.3), la cola queda acotada, y
// todo sigue igual aunque el programa se detenga a media recorrida o un lote se divida.

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// smallParts baja los topes del armado live para recorrer por partes con pocos datos.
func smallParts(e *Engine) {
	e.limits.maxRecords = 25
	e.limits.liveRows = 60
	e.limits.liveBytes = 6000
	e.limits.liveStep = 13
}

// pauseUntil es la pausa larga: los escritores trabajan y el envío no arma nada (la nube caída, la función cloud sin
// pagar…) hasta que la tabla de salida tiene al menos rows renglones. Devuelve cuántos tiene.
func pauseUntil(t *testing.T, pool *pgxpool.Pool, w *workload, rows int) int {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for {
		var backlog int
		if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM app.cloud_outbox").Scan(&backlog); err != nil {
			t.Fatal(err)
		}
		if backlog >= rows {
			return backlog
		}
		if time.Now().After(deadline) {
			t.Fatalf("la pausa no acumuló %d renglones de salida: %d", rows, backlog)
		}
		w.run(8, time.Second, 0)
	}
}

// liveTraversal es la última posición armada del recorrido guardado (nil fuera de un recorrido).
func liveTraversal(t *testing.T, pool *pgxpool.Pool) *int64 {
	t.Helper()
	var after *int64
	if err := pool.QueryRow(context.Background(), "SELECT live_target_after FROM app.cloud_state").Scan(&after); err != nil {
		t.Fatal(err)
	}
	return after
}

// pendingLive son los lotes live de la cola, ya leídos.
func pendingLive(t *testing.T, e *Engine) []*contract.Batch {
	t.Helper()
	rows, err := e.pool.Query(context.Background(), "SELECT body FROM app.cloud_batches WHERE stream = 'live' ORDER BY sequence")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var batches []*contract.Batch
	for rows.Next() {
		var body []byte
		if err := rows.Scan(&body); err != nil {
			t.Fatal(err)
		}
		parsed, problem := contract.ParseBatch(body)
		if problem != nil {
			t.Fatal(problem)
		}
		batches = append(batches, parsed)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return batches
}

// buildLiveChecked arma live una vez y revisa lo que deja en la cola: lo de un solo armado, dentro de los topes, y
// ningún corte si el armado fue una parte de un recorrido (lo empezó, lo siguió o lo terminó). Devuelve los lotes
// armados y si fue una parte.
func buildLiveChecked(t *testing.T, e *Engine, startup bool) (int, bool) {
	t.Helper()
	before := liveTraversal(t, e.pool)
	built, err := e.BuildLive(context.Background(), "servidor-de-prueba", startup)
	if err != nil {
		t.Fatal(err)
	}
	after := liveTraversal(t, e.pool)
	part := before != nil || after != nil
	batches := pendingLive(t, e)
	records, size := 0, 0
	for _, batch := range batches {
		for index := range batch.Records {
			record := &batch.Records[index]
			if record.Type == contract.TypeLedgerCheckpoint && part {
				t.Fatalf("un corte salió a media recorrida (antes %v, después %v)", before, after)
			}
			if record.Type != contract.TypeLedgerCheckpoint && record.Type != contract.TypeOpenAccounts {
				records++
				size += recordSize(record)
			}
		}
	}
	// La cola tiene a lo más un armado: hasta liveRows registros y liveBytes más lo que mide un paso (estos registros
	// miden menos de 1 KiB), más la foto y el corte.
	maxBatches := (e.limits.liveRows+e.limits.maxRecords-1)/e.limits.maxRecords + 1
	if records > e.limits.liveRows || size > e.limits.liveBytes+e.limits.liveStep*1024 || len(batches) > maxBatches {
		t.Fatalf("un armado pasó del tope: %d registros, %d bytes, %d lotes", records, size, len(batches))
	}
	return built, part
}

// settleChecked es settle con buildLiveChecked: ciclos hasta que no queda recorrido ni nada que enviar.
func settleChecked(t *testing.T, e *Engine, sim *cloudSim) (parts int) {
	t.Helper()
	ctx := context.Background()
	for round := 0; ; round++ {
		if round > 100000 {
			t.Fatal("el envío no termina")
		}
		if _, err := e.CheckEpoch(ctx); err != nil {
			t.Fatal(err)
		}
		built, part := buildLiveChecked(t, e, false)
		if part {
			parts++
		}
		sent := drain(t, e, sim)
		if _, err := e.BuildHistory(ctx); err != nil {
			t.Fatal(err)
		}
		sent += drain(t, e, sim)
		if built == 0 && sent == 0 && liveTraversal(t, e.pool) == nil {
			return parts
		}
	}
}

// checkLiveBatches exige que cada renglón de salida confirmado esté en exactamente un lote live aplicado, que lo
// deshecho no viaje y que cada registro viaje en el lote de sus renglones con la versión de su renglón de mayor
// posición en ese lote más 1 (1 en un tipo que solo se agrega). Sin lotes divididos (Split mueve las posiciones).
func checkLiveBatches(t *testing.T, w *workload, sim *cloudSim) {
	t.Helper()
	inBatches := map[int64]int{}
	for _, batch := range sim.applied {
		if batch.stream != contract.StreamLive {
			continue
		}
		maxByRecord := map[simKey]int64{}
		for _, position := range batch.positions {
			inBatches[position]++
			if w.rolledBack[position] {
				t.Fatalf("viajó el renglón %d de una transacción deshecha", position)
			}
			if entry, ok := w.committed[position]; ok {
				key := simKey{entry.recordType, entry.recordID}
				maxByRecord[key] = max(maxByRecord[key], position)
			}
		}
		inBatch := map[simKey]contract.Record{}
		for _, record := range batch.records {
			inBatch[simKey{record.Type, record.ID}] = record
		}
		for key, position := range maxByRecord {
			record, found := inBatch[key]
			if !found {
				t.Fatalf("el renglón %d de %s %s está en el lote %d y su registro no", position, key.recordType, key.id,
					batch.sequence)
			}
			want := int64(1)
			if contract.LookupRecordType(key.recordType).Mutable {
				want = position + 1
			}
			if record.Version != want {
				t.Fatalf("%s %s viajó con la versión %d y no %d", key.recordType, key.id, record.Version, want)
			}
		}
	}
	checkPositionsOnce(t, w, inBatches)
}

// checkPositionsOnce exige que cada renglón confirmado esté en exactamente un lote y ningún renglón en dos.
func checkPositionsOnce(t *testing.T, w *workload, inBatches map[int64]int) {
	t.Helper()
	for position := range w.committed {
		if inBatches[position] != 1 {
			t.Fatalf("el renglón confirmado %d está en %d lotes", position, inBatches[position])
		}
	}
	for position, count := range inBatches {
		if count != 1 {
			t.Fatalf("el renglón %d está en %d lotes", position, count)
		}
	}
}

// finishWithCheckpoint termina el recorrido (y los que empiecen después, con lo que escribieron los escritores) hasta
// un armado que cubre toda su diferencia: con el diario pedido, ese lleva el corte. Devuelve las partes armadas.
func finishWithCheckpoint(t *testing.T, e *Engine, sim *cloudSim) (parts int) {
	t.Helper()
	for round := 0; ; round++ {
		if round > 100000 {
			t.Fatal("el recorrido no termina")
		}
		built, part := buildLiveChecked(t, e, false)
		drain(t, e, sim)
		if part {
			parts++
			continue
		}
		if built == 0 {
			t.Fatal("el armado completo después del recorrido no llevó el corte")
		}
		return parts
	}
}

// checkNothingLeft exige que la tabla de salida, la cola y el recorrido hayan quedado vacíos y que lo creado en una
// transacción deshecha no haya viajado.
func checkNothingLeft(t *testing.T, pool *pgxpool.Pool, w *workload, sim *cloudSim) {
	t.Helper()
	for key := range sim.records {
		if w.discarded[key.id] {
			t.Fatalf("viajó %s %s, creado en una transacción deshecha", key.recordType, key.id)
		}
	}
	var outbox, batches int
	var traversing bool
	if err := pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM app.cloud_outbox)::int,
            (SELECT count(*) FROM app.cloud_batches)::int,
            (SELECT live_target_snapshot IS NOT NULL OR live_target_after IS NOT NULL FROM app.cloud_state)`).Scan(
		&outbox, &batches, &traversing); err != nil || outbox != 0 || batches != 0 || traversing {
		t.Fatalf("quedó algo: %d renglones de salida, %d lotes, recorrido %v, %v", outbox, batches, traversing, err)
	}
}

// checkCheckpoints exige que todo corte haya salido por live, se haya comparado y cuadre, y que haya al menos min.
func checkCheckpoints(t *testing.T, sim *cloudSim, min int) {
	t.Helper()
	for index, result := range sim.checkpoints {
		if result.stream != contract.StreamLive || !result.compared || len(result.mismatch) > 0 {
			t.Fatalf("corte %d: %+v", index, result)
		}
	}
	if len(sim.checkpoints) < min {
		t.Fatalf("salieron %d cortes y se esperaban al menos %d", len(sim.checkpoints), min)
	}
}

// Una pausa larga con escritores concurrentes, recorrida por partes mientras siguen escribiendo (con una transacción
// larga que cruza varias partes): cada renglón confirmado llega en exactamente un lote con la versión de su posición,
// lo deshecho nunca, la nube termina igual que la base, cada corte que sale (el diario, en cada armado completo) va
// fuera de un recorrido y cuadra, la cola nunca pasa de un armado y ninguna escritura espera al envío.
func TestLiveTraversalAfterLongPauseWithWriters(t *testing.T) {
	pool := testDatabase(t)
	f := seed(t, pool)
	w := newWorkload(t, pool, f)
	w.preload(300, 150, 150, 10)
	records := &fakeRecords{extra: []string{"catalog_categories", "devices", "inventory_items", "inventory_stock",
		"cash_operations"}}
	e := newEngine(t, records)
	smallParts(e)
	sim := newCloudSim(t)
	link(t, e, nil)
	settle(t, e, sim)
	ctx := context.Background()

	backlog := pauseUntil(t, pool, w, 15*e.limits.liveRows)

	// La nube vuelve: el envío recorre lo acumulado por partes mientras los escritores siguen.
	records.daily.Store(true)
	monitor := startBlockingMonitor(t)
	done := make(chan struct{})
	go func() {
		w.run(6, 3*time.Second, 1500*time.Millisecond)
		close(done)
	}()
	parts := 0
	for running := true; running; {
		select {
		case <-done:
			running = false
		default:
		}
		if _, err := e.CheckEpoch(ctx); err != nil {
			t.Fatal(err)
		}
		if _, part := buildLiveChecked(t, e, false); part {
			parts++
		}
		drain(t, e, sim)
		time.Sleep(2 * time.Millisecond)
	}
	parts += finishWithCheckpoint(t, e, sim)
	records.daily.Store(false)
	parts += settleChecked(t, e, sim)
	monitor.finish(t)
	t.Logf("pausa: %d renglones de salida; partes armadas %d; transacciones confirmadas %d, deshechas %d; lotes %d; cortes %d",
		backlog, parts, w.commits.Load(), w.rollbacks.Load(), sim.batches, len(sim.checkpoints))
	if parts < backlog/e.limits.liveRows {
		t.Fatalf("la diferencia acumulada no se recorrió por partes: %d partes con %d renglones", parts, backlog)
	}
	checkLiveBatches(t, w, sim)
	checkNothingLeft(t, pool, w, sim)
	checkCheckpoints(t, sim, 2)
	compareWithDatabase(t, pool, sim)
}

// La exactitud del recorrido paso a paso: un registro de una parte posterior se lee en la instantánea de su parte, con
// un cambio confirmado después de la instantánea objetivo, y viaja con la versión de su renglón de la diferencia (su
// contenido es más nuevo que su versión); el cambio llega después con una versión mayor (contrato 8.5). Un borrado
// posterior viaja como borrado con la versión de la diferencia. Ningún corte sale a media recorrida, aunque toque el
// diario y se haya pedido el de arranque; el armado siguiente, que cubre toda su diferencia, lleva el corte y cuadra.
func TestLiveTraversalContentNewerThanItsVersion(t *testing.T) {
	pool := testDatabase(t)
	seed(t, pool)
	records := &fakeRecords{extra: []string{"catalog_categories"}}
	e := newEngine(t, records)
	e.limits.maxRecords = 4
	e.limits.liveRows = 10
	e.limits.liveStep = 5
	sim := newCloudSim(t)
	link(t, e, nil)
	settle(t, e, sim)
	ctx := context.Background()

	// La pausa: 30 categorías, cada una en su transacción.
	ids := make([]string, 30)
	for index := range ids {
		if err := pool.QueryRow(ctx, `INSERT INTO app.catalog_categories(name, color) VALUES ($1, 'blue') RETURNING id::text`,
			fmt.Sprintf("Pausa %02d", index)).Scan(&ids[index]); err != nil {
			t.Fatal(err)
		}
	}
	position := map[string]int64{}
	rows, err := pool.Query(ctx, "SELECT position, record_id FROM app.cloud_outbox WHERE record_type = 'catalog_categories'")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var at int64
		var id string
		if err := rows.Scan(&at, &id); err != nil {
			t.Fatal(err)
		}
		position[id] = at
	}
	rows.Close()
	if len(position) != 30 {
		t.Fatalf("renglones de la pausa: %d", len(position))
	}
	checkpoints := len(sim.checkpoints)
	records.daily.Store(true)

	// Primera parte: los 10 primeros renglones, en la instantánea S, que queda como objetivo.
	if built, part := buildLiveChecked(t, e, true); !part || built == 0 {
		t.Fatalf("la primera parte: %d lotes, parte %v", built, part)
	}
	if after := liveTraversal(t, pool); after == nil || *after != position[ids[9]] {
		t.Fatalf("la posición del recorrido: %v, se esperaba %d", after, position[ids[9]])
	}
	drain(t, e, sim)

	// Después de S: cambia una categoría de una parte posterior, se borra otra y cambia una ya enviada.
	for _, statement := range []string{
		"UPDATE app.catalog_categories SET name = 'Cambiada después de S' WHERE id = '" + ids[24] + "'",
		"DELETE FROM app.catalog_categories WHERE id = '" + ids[27] + "'",
		"UPDATE app.catalog_categories SET name = 'Otra vez' WHERE id = '" + ids[4] + "'",
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if _, part := buildLiveChecked(t, e, false); !part {
			t.Fatal("una parte siguiente no fue parte del recorrido")
		}
		drain(t, e, sim)
	}
	if after := liveTraversal(t, pool); after != nil {
		t.Fatalf("el recorrido no terminó: %d", *after)
	}
	if len(sim.checkpoints) != checkpoints {
		t.Fatal("salió un corte a media recorrida")
	}
	liveOf := func(id string) []contract.Record {
		var found []contract.Record
		for _, sent := range sim.sent {
			if sent.stream == contract.StreamLive && sent.record.ID == id {
				found = append(found, sent.record)
			}
		}
		return found
	}
	changed := liveOf(ids[24])
	if len(changed) != 1 || changed[0].Version != position[ids[24]]+1 ||
		!strings.Contains(string(changed[0].Data), "Cambiada después de S") {
		t.Fatalf("la categoría cambiada después de S: %+v", changed)
	}
	deleted := liveOf(ids[27])
	if len(deleted) != 1 || !deleted[0].Deleted || deleted[0].Version != position[ids[27]]+1 {
		t.Fatalf("la categoría borrada después de S: %+v", deleted)
	}

	// El armado siguiente cubre toda su diferencia: los tres cambios con una versión mayor y, al final, el corte.
	if _, part := buildLiveChecked(t, e, false); part {
		t.Fatal("el armado después del recorrido fue una parte")
	}
	drain(t, e, sim)
	for _, id := range []string{ids[24], ids[27], ids[4]} {
		sent := liveOf(id)
		if len(sent) != 2 || sent[1].Version <= sent[0].Version {
			t.Fatalf("%s: %+v", id, sent)
		}
	}
	if !liveOf(ids[27])[1].Deleted {
		t.Fatal("el borrado no llegó como borrado")
	}
	if len(sim.checkpoints) != checkpoints+1 {
		t.Fatalf("después del recorrido sale un corte: %d", len(sim.checkpoints)-checkpoints)
	}
	checkCheckpoints(t, sim, 1)
	compareWithDatabase(t, pool, sim)
}

// El programa se detiene a media recorrida en cada punto (entre armar y guardar, después de guardar sin enviar, y con
// un 200 perdido después de que la nube aplicó el lote) y un lote se divide (payload_too_large) a media recorrida,
// mientras los escritores siguen: nada se pierde, cada renglón confirmado está en exactamente un lote aplicado, el lote
// repetido es el mismo (el mismo batch_id con los mismos bytes), la versión de cada registro solo crece, ningún corte
// sale a media recorrida y la nube termina igual que la base.
func TestLiveTraversalSurvivesRestarts(t *testing.T) {
	pool := testDatabase(t)
	f := seed(t, pool)
	w := newWorkload(t, pool, f)
	w.preload(200, 100, 100, 10)
	records := &fakeRecords{extra: []string{"catalog_categories", "devices", "inventory_items", "inventory_stock",
		"cash_operations"}}
	open := func() *Engine {
		e := newEngine(t, records)
		smallParts(e)
		return e
	}
	e := open()
	sim := newCloudSim(t)
	link(t, e, nil)
	settle(t, e, sim)
	ctx := context.Background()
	pauseUntil(t, pool, w, 15*e.limits.liveRows)
	records.daily.Store(true)
	done := make(chan struct{})
	go func() {
		w.run(4, 3*time.Second, 800*time.Millisecond)
		close(done)
	}()
	restarts := map[string]int{}
	splits, parts := 0, 0
	build := func() {
		if _, part := buildLiveChecked(t, e, false); part {
			parts++
		}
	}
rounds:
	for round := 0; ; round++ {
		select {
		case <-done:
			if liveTraversal(t, pool) == nil {
				break rounds
			}
		default:
		}
		switch round % 5 {
		case 0:
			build()
		case 1:
			// Se detiene entre armar y guardar: lo armado se pierde y el motor nuevo vuelve a leer lo mismo.
			if err := e.readTx(ctx, func(tx pgx.Tx) error {
				_, err := e.readLive(ctx, tx, "servidor-de-prueba")
				return err
			}); err != nil {
				t.Fatal(err)
			}
			e = open()
			restarts["entre armar y guardar"]++
		case 2:
			// Se detiene después de guardar, antes de enviar: el motor nuevo envía lo guardado.
			build()
			e = open()
			restarts["después de guardar"]++
		case 3:
			// La nube aplicó el lote y el 200 se perdió: el motor nuevo reenvía el mismo lote.
			build()
			batch, err := e.Pending(ctx, contract.StreamLive)
			if err != nil {
				t.Fatal(err)
			}
			if batch != nil {
				var positions []int64
				if err := pool.QueryRow(ctx, "SELECT outbox_positions FROM app.cloud_batches WHERE id = $1", batch.ID).Scan(
					&positions); err != nil {
					t.Fatal(err)
				}
				sim.apply(batch, positions)
				e = open()
				restarts["200 perdido"]++
			}
		case 4:
			// payload_too_large a media recorrida: se divide el primer lote pendiente.
			build()
			batch, err := e.Pending(ctx, contract.StreamLive)
			if err != nil {
				t.Fatal(err)
			}
			if batch != nil && batch.RecordCount >= 2 {
				if err := e.Split(ctx, batch); err != nil {
					t.Fatal(err)
				}
				splits++
			}
		}
		drain(t, e, sim)
		time.Sleep(2 * time.Millisecond)
	}
	parts += finishWithCheckpoint(t, e, sim)
	records.daily.Store(false)
	parts += settleChecked(t, e, sim)
	t.Logf("partes %d; reinicios %v; divisiones %d; lotes repetidos %d; lotes %d; cortes %d", parts, restarts, splits,
		sim.duplicates, sim.batches, len(sim.checkpoints))
	if len(restarts) != 3 || splits == 0 || sim.duplicates == 0 || parts < 10 {
		t.Fatalf("no se probaron todos los casos: partes %d, reinicios %v, divisiones %d, repetidos %d", parts, restarts,
			splits, sim.duplicates)
	}
	inBatches := map[int64]int{}
	for _, batch := range sim.applied {
		if batch.stream == contract.StreamLive {
			for _, position := range batch.positions {
				inBatches[position]++
			}
		}
	}
	checkPositionsOnce(t, w, inBatches)
	checkNothingLeft(t, pool, w, sim)
	checkCheckpoints(t, sim, 1)
	compareWithDatabase(t, pool, sim)
}
