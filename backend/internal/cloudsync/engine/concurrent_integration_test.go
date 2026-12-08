//go:build integration

package engine

// Exactitud con escritores concurrentes (especificación §9): la tabla de salida y la carga inicial no pierden ni
// duplican, el corte coincide con lo enviado, y el envío nunca hace esperar a una escritura.

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// outboxEntry es un renglón de salida que escribió una transacción de prueba.
type outboxEntry struct {
	position   int64
	recordType string
	recordID   string
}

// workload son escritores concurrentes sobre tablas del contrato que imitan la operación: altas, cambios de columnas
// que viajan y que no, bajas, llaves compuestas y un tipo que solo se agrega; transacciones de una a tres operaciones
// con pausas entre ellas (confirman en desorden), el 10 % deshechas y una transacción larga.
type workload struct {
	t    *testing.T
	pool *pgxpool.Pool
	f    fixture

	mu         sync.Mutex
	categories []string
	devices    []string
	items      []string
	committed  map[int64]outboxEntry
	rolledBack map[int64]bool
	discarded  map[string]bool
	serial     atomic.Int64
	commits    atomic.Int64
	rollbacks  atomic.Int64
	failures   atomic.Int64
}

func newWorkload(t *testing.T, pool *pgxpool.Pool, f fixture) *workload {
	return &workload{t: t, pool: pool, f: f, committed: map[int64]outboxEntry{}, rolledBack: map[int64]bool{},
		discarded: map[string]bool{}}
}

// preload crea renglones antes de vincular (los trae la carga inicial).
func (w *workload) preload(categories, devices, items, cash int) {
	ctx := context.Background()
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		w.t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	for index := range categories {
		id, err := insertCategory(ctx, tx, fmt.Sprintf("Inicial %04d", index))
		if err != nil {
			w.t.Fatal(err)
		}
		w.categories = append(w.categories, id)
	}
	for index := range devices {
		id, err := insertDevice(ctx, tx, fmt.Sprintf("Terminal inicial %04d", index))
		if err != nil {
			w.t.Fatal(err)
		}
		w.devices = append(w.devices, id)
	}
	for index := range items {
		id, err := insertItem(ctx, tx, w.f, fmt.Sprintf("INI-%04d", index))
		if err != nil {
			w.t.Fatal(err)
		}
		w.items = append(w.items, id)
	}
	for index := range cash {
		if _, err := insertCashOperation(ctx, tx, w.f, 10+index); err != nil {
			w.t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		w.t.Fatal(err)
	}
}

func (w *workload) pick(list *[]string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(*list) == 0 {
		return newUUID()
	}
	return (*list)[rand.IntN(len(*list))]
}

func (w *workload) add(list *[]string, id string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	*list = append(*list, id)
}

// operation hace una operación al azar en tx. Devuelve el id de lo que creó (para comprobar que lo deshecho no viaja).
func (w *workload) operation(ctx context.Context, tx pgx.Tx) (string, *[]string, error) {
	n := w.serial.Add(1)
	// Las operaciones del catálogo toman el candado del catálogo (su disparador de versión): se ordenan entre sí,
	// como en la operación real. Las demás corren en paralelo.
	switch rand.IntN(14) {
	case 0:
		id, err := insertCategory(ctx, tx, fmt.Sprintf("Categoría %06d", n))
		return id, &w.categories, err
	case 1:
		_, err := tx.Exec(ctx, "UPDATE app.catalog_categories SET name = $2, sort_order = sort_order + 1 WHERE id = $1",
			w.pick(&w.categories), fmt.Sprintf("Cambiada %06d", n))
		return "", nil, err
	case 2:
		// Solo columnas que no viajan: no deja renglón de salida.
		_, err := tx.Exec(ctx, "UPDATE app.catalog_categories SET color = 'green', availability = '{}' WHERE id = $1",
			w.pick(&w.categories))
		return "", nil, err
	case 3:
		_, err := tx.Exec(ctx, "DELETE FROM app.catalog_categories WHERE id = $1", w.pick(&w.categories))
		return "", nil, err
	case 4, 5:
		_, err := tx.Exec(ctx, "UPDATE app.devices SET last_seen_at = now() WHERE id = $1", w.pick(&w.devices))
		return "", nil, err
	case 6:
		_, err := tx.Exec(ctx, "UPDATE app.devices SET name = $2 WHERE id = $1", w.pick(&w.devices),
			fmt.Sprintf("Terminal %06d", n))
		return "", nil, err
	case 7:
		id, err := insertDevice(ctx, tx, fmt.Sprintf("Terminal nueva %06d", n))
		return id, &w.devices, err
	case 8:
		id, err := insertItem(ctx, tx, w.f, fmt.Sprintf("ART-%06d", n))
		return id, &w.items, err
	case 9, 10:
		_, err := tx.Exec(ctx, "UPDATE app.inventory_stock SET quantity = quantity + 1, updated_at = now() WHERE item_id = $1",
			w.pick(&w.items))
		return "", nil, err
	case 11:
		_, err := tx.Exec(ctx, "DELETE FROM app.inventory_stock WHERE item_id = $1", w.pick(&w.items))
		return "", nil, err
	default:
		id, err := insertCashOperation(ctx, tx, w.f, 1+rand.IntN(500))
		return id, nil, err
	}
}

// transaction corre una transacción de una a tres operaciones con pausas, y la confirma o la deshace (10 %).
func (w *workload) transaction(ctx context.Context, operations int, pause time.Duration, rollback bool) {
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		w.t.Error(err)
		return
	}
	defer tx.Rollback(context.Background())
	type created struct {
		id   string
		list *[]string
	}
	var made []created
	for index := range operations {
		if index > 0 && pause > 0 {
			time.Sleep(time.Duration(rand.Int64N(int64(pause))))
		}
		id, list, err := w.operation(ctx, tx)
		if err != nil {
			// Un choque entre escritores (llave repetida, interbloqueo): la transacción se deshace, como en la
			// operación real.
			w.failures.Add(1)
			return
		}
		if id != "" {
			made = append(made, created{id, list})
		}
	}
	rows, err := tx.Query(ctx, `SELECT position, record_type, record_id FROM app.cloud_outbox
        WHERE xid = pg_current_xact_id()`)
	if err != nil {
		w.t.Error(err)
		return
	}
	entries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (outboxEntry, error) {
		var entry outboxEntry
		return entry, row.Scan(&entry.position, &entry.recordType, &entry.recordID)
	})
	if err != nil {
		w.t.Error(err)
		return
	}
	if !rollback {
		err = tx.Commit(ctx)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if rollback || err != nil {
		w.rollbacks.Add(1)
		for _, entry := range entries {
			w.rolledBack[entry.position] = true
		}
		for _, item := range made {
			w.discarded[item.id] = true
		}
		return
	}
	w.commits.Add(1)
	for _, entry := range entries {
		w.committed[entry.position] = entry
	}
	for _, item := range made {
		if item.list != nil {
			*item.list = append(*item.list, item.id)
		}
	}
}

// run corre writers escritores durante duration y una transacción larga de long. Devuelve cuando terminan.
func (w *workload) run(writers int, duration time.Duration, long time.Duration) {
	ctx := context.Background()
	deadline := time.Now().Add(duration)
	var group sync.WaitGroup
	if long > 0 {
		group.Go(func() {
			tx, err := w.pool.Begin(ctx)
			if err != nil {
				w.t.Error(err)
				return
			}
			defer tx.Rollback(context.Background())
			id, err := insertDevice(ctx, tx, "Terminal de una transacción larga")
			if err != nil {
				w.t.Error(err)
				return
			}
			if _, err := insertCashOperation(ctx, tx, w.f, 77); err != nil {
				w.t.Error(err)
				return
			}
			if _, err := tx.Exec(ctx, "UPDATE app.devices SET name = 'Terminal de la transacción larga' WHERE id = $1",
				w.pick(&w.devices)); err != nil {
				w.t.Error(err)
				return
			}
			time.Sleep(long)
			rows, err := tx.Query(ctx, `SELECT position, record_type, record_id FROM app.cloud_outbox
                WHERE xid = pg_current_xact_id()`)
			if err != nil {
				w.t.Error(err)
				return
			}
			entries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (outboxEntry, error) {
				var entry outboxEntry
				return entry, row.Scan(&entry.position, &entry.recordType, &entry.recordID)
			})
			if err != nil {
				w.t.Error(err)
				return
			}
			if err := tx.Commit(ctx); err != nil {
				w.t.Error(err)
				return
			}
			w.mu.Lock()
			for _, entry := range entries {
				w.committed[entry.position] = entry
			}
			w.devices = append(w.devices, id)
			w.mu.Unlock()
		})
	}
	for range writers {
		group.Go(func() {
			for time.Now().Before(deadline) {
				w.transaction(ctx, 1+rand.IntN(3), 14*time.Millisecond, rand.IntN(10) == 0)
			}
		})
	}
	group.Wait()
}

// blockingMonitor vigila, mientras corre, que ninguna sesión de los escritores espere a una sesión del motor.
type blockingMonitor struct {
	stop    chan struct{}
	done    chan struct{}
	samples atomic.Int64
	blocked atomic.Int64
	err     atomic.Value
}

func startBlockingMonitor(t *testing.T) *blockingMonitor {
	pool := openPool(t, testDSN(t), "adel-n1-monitor", 1)
	monitor := &blockingMonitor{stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(monitor.done)
		for {
			select {
			case <-monitor.stop:
				return
			default:
			}
			var blocked int64
			err := pool.QueryRow(context.Background(), `SELECT count(*) FROM pg_stat_activity w
                CROSS JOIN LATERAL unnest(pg_blocking_pids(w.pid)) AS b(pid)
                JOIN pg_stat_activity x ON x.pid = b.pid
                WHERE w.application_name = $1 AND x.application_name = $2`, writerApplication, engineApplication).Scan(&blocked)
			if err != nil {
				monitor.err.Store(err.Error())
				return
			}
			monitor.samples.Add(1)
			monitor.blocked.Add(blocked)
			time.Sleep(2 * time.Millisecond)
		}
	}()
	return monitor
}

func (m *blockingMonitor) finish(t *testing.T) {
	t.Helper()
	close(m.stop)
	<-m.done
	if message, ok := m.err.Load().(string); ok {
		t.Fatalf("el vigilante de esperas falló: %s", message)
	}
	if m.blocked.Load() > 0 || m.samples.Load() < 10 {
		t.Fatalf("una escritura esperó al envío %d veces (en %d muestras)", m.blocked.Load(), m.samples.Load())
	}
	t.Logf("vigilante de esperas: %d muestras, ninguna escritura esperó al envío", m.samples.Load())
}

// runWhileWriting corre el trabajo de envío (ciclos con pausas cortas) mientras los escritores trabajan, y después
// hasta que ya no sale nada.
func runWhileWriting(t *testing.T, e *Engine, sim *cloudSim, w *workload, writers int, duration, long time.Duration,
	between func(round int), finished func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		w.run(writers, duration, long)
		close(done)
	}()
	for round := 0; ; round++ {
		select {
		case <-done:
			if finished != nil {
				finished()
			}
			settle(t, e, sim)
			return
		default:
		}
		cycle(t, e, sim, false)
		if between != nil {
			between(round)
		}
		time.Sleep(3 * time.Millisecond)
	}
}

// La tabla de salida no pierde ni duplica con escritores concurrentes reales: cada cambio confirmado llega en
// exactamente un lote, con la versión de su renglón de mayor posición más 1 (1 en el tipo que solo se agrega), lo
// deshecho nunca, y al final la nube tiene exactamente la base. Ninguna escritura espera al envío.
func TestOutboxExactWithConcurrentWriters(t *testing.T) {
	pool := testDatabase(t)
	f := seed(t, pool)
	w := newWorkload(t, pool, f)
	w.preload(300, 150, 150, 10)
	e := newEngine(t, &fakeRecords{})
	e.limits.maxRecords = 25
	sim := newCloudSim(t)
	link(t, e, nil)
	settle(t, e, sim)
	monitor := startBlockingMonitor(t)
	// Ocho segundos y un mínimo de 100 confirmadas: en la regresión de la Fase H, con Playwright corriendo a la vez y
	// con batería, cinco segundos dieron solo 151 (la prueba exigía 200); sola dio de 631 a 1845.
	runWhileWriting(t, e, sim, w, 10, 8*time.Second, 2*time.Second, nil, nil)
	monitor.finish(t)
	t.Logf("transacciones confirmadas %d, deshechas %d, choques %d; renglones de salida confirmados %d; lotes %d",
		w.commits.Load(), w.rollbacks.Load(), w.failures.Load(), len(w.committed), sim.batches)
	if w.commits.Load() < 100 || w.rollbacks.Load() < 5 {
		t.Fatalf("muy poca carga: %d confirmadas, %d deshechas", w.commits.Load(), w.rollbacks.Load())
	}

	// Cada renglón confirmado está en exactamente un lote live, y su registro viaja en ese mismo lote.
	inBatches := map[int64]int{}
	for _, batch := range sim.applied {
		if batch.stream != contract.StreamLive {
			if len(batch.positions) > 0 {
				t.Fatalf("un lote history con renglones de salida")
			}
			continue
		}
		maxByRecord := map[simKey]int64{}
		for _, position := range batch.positions {
			inBatches[position]++
			if w.rolledBack[position] {
				t.Fatalf("viajó el renglón %d de una transacción deshecha", position)
			}
			entry, ok := w.committed[position]
			if !ok {
				continue
			}
			key := simKey{entry.recordType, entry.recordID}
			maxByRecord[key] = max(maxByRecord[key], position)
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
	for key := range sim.records {
		if w.discarded[key.id] {
			t.Fatalf("viajó %s %s, creado en una transacción deshecha", key.recordType, key.id)
		}
	}
	compareWithDatabase(t, pool, sim)
	var outbox int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM app.cloud_outbox").Scan(&outbox); err != nil || outbox != 0 {
		t.Fatalf("la tabla de salida quedó con %d renglones %v", outbox, err)
	}
}

// La carga inicial no pierde ni duplica mientras el restaurante opera: entre lote y lote hay altas, cambios de columnas
// que viajan y que no viajan, bajas y VACUUM, además de escritores concurrentes. Al final, lo que la nube tendría (carga
// más live, con las reglas de versión del contrato 8.5) es exactamente el contenido de la base, y ningún registro llegó
// dos veces por history.
func TestInitialLoadWhileOperating(t *testing.T) {
	pool := testDatabase(t)
	f := seed(t, pool)
	w := newWorkload(t, pool, f)
	w.preload(600, 400, 300, 300)
	e := newEngine(t, &fakeRecords{})
	e.limits.historyRecords = 37
	e.limits.maxRecords = 60
	sim := newCloudSim(t)
	link(t, e, nil)
	ctx := context.Background()
	monitor := startBlockingMonitor(t)
	runWhileWriting(t, e, sim, w, 6, 4*time.Second, time.Second, func(round int) {
		if round%3 != 0 {
			return
		}
		statements := []string{
			"UPDATE app.devices SET last_seen_at = now() WHERE random() < 0.3",
			"UPDATE app.catalog_categories SET color = 'yellow' WHERE random() < 0.2",
			"UPDATE app.catalog_categories SET description = 'cambio que viaja' WHERE random() < 0.05",
			"DELETE FROM app.catalog_categories WHERE random() < 0.01",
			"DELETE FROM app.inventory_stock WHERE random() < 0.01",
			"VACUUM app.catalog_categories, app.devices, app.inventory_stock",
		}
		for _, statement := range statements {
			// Puede chocar con un escritor (un interbloqueo que PostgreSQL resuelve deshaciendo uno): no importa.
			if _, err := pool.Exec(ctx, statement); err != nil {
				t.Logf("%s: %v", statement, err)
			}
		}
	}, nil)
	monitor.finish(t)
	state, err := e.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("carga inicial: %d registros en %d lotes history; tipos en varias páginas %v; lotes en total %d",
		state.History.SentRecords, state.HistoryNextSequence-1, state.History.MultiPage, sim.batches)
	if state.HistoryNextSequence < 20 || !state.History.Complete {
		t.Fatalf("la carga debía tener muchas páginas: %+v", state.History)
	}
	for key, hits := range sim.historyHits {
		if hits != 1 {
			t.Fatalf("%s %s llegó %d veces por history", key.recordType, key.id, hits)
		}
	}
	for _, name := range []string{"catalog_categories", "devices", "inventory_items", "inventory_stock", "cash_operations"} {
		if !slices.Contains(state.History.MultiPage, name) {
			t.Fatalf("%s se leyó en varias páginas: %v", name, state.History.MultiPage)
		}
	}
	compareWithDatabase(t, pool, sim)
}

// El corte coincide: con escritores concurrentes y un corte en cada envío live (calculado sin candado en la instantánea
// del envío y al final de su último lote), cada corte cuadra con lo que la nube tiene aplicado hasta su posición.
func TestCheckpointMatchesWhatWasSent(t *testing.T) {
	pool := testDatabase(t)
	f := seed(t, pool)
	w := newWorkload(t, pool, f)
	w.preload(300, 150, 150, 20)
	records := &fakeRecords{extra: []string{"catalog_categories", "devices", "inventory_items", "inventory_stock",
		"cash_operations", "users", "roles"}}
	e := newEngine(t, records)
	e.limits.maxRecords = 15
	e.limits.historyRecords = 14
	sim := newCloudSim(t)
	link(t, e, nil)
	// Antes de que termine la carga no sale ningún corte, aunque toque el diario.
	records.daily.Store(true)
	if _, err := e.BuildLive(context.Background(), "servidor", true); err != nil {
		t.Fatal(err)
	}
	drain(t, e, sim)
	if len(sim.checkpoints) != 0 {
		t.Fatal("salió un corte antes de terminar la carga inicial")
	}
	records.daily.Store(false)
	settle(t, e, sim)
	if len(sim.checkpoints) != 1 {
		t.Fatalf("después de la carga sale solo su corte: %d", len(sim.checkpoints))
	}
	records.daily.Store(true)
	runWhileWriting(t, e, sim, w, 8, 4*time.Second, time.Second, nil, func() { records.daily.Store(false) })
	compared := 0
	for index, result := range sim.checkpoints {
		if result.stream != contract.StreamLive || !result.compared {
			t.Fatalf("corte %d: %+v", index, result)
		}
		if len(result.mismatch) > 0 {
			t.Fatalf("el corte %d no cuadra: %v", index, result.mismatch)
		}
		compared++
	}
	if compared < 20 {
		t.Fatalf("pocos cortes comparados: %d", compared)
	}
	// Cada corte va al final de su lote.
	for _, batch := range sim.applied {
		for position, record := range batch.records {
			if record.Type == contract.TypeLedgerCheckpoint && position != len(batch.records)-1 {
				t.Fatalf("el corte del lote %d no va al final", batch.sequence)
			}
		}
	}
	t.Logf("cortes comparados: %d, todos cuadran", compared)
	compareWithDatabase(t, pool, sim)
}
