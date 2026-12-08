//go:build integration

package engine

// Etapa N1, correcciones de la revisión (hallazgo H1 del revisor 3): la medición de una pausa larga del envío, a
// partir del reproductor del revisor. Solo corre con ADEL_N1_PAUSE_RECORDS=<registros> (y sin -race, que cambia la
// memoria y los tiempos); ADEL_N1_PAUSE_PAD es el tamaño de la descripción de cada categoría (600 por omisión).

import (
	"context"
	"os"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// Después de una pausa larga (la nube caída, la función cloud sin pagar, la firma negada) se acumulan n registros en la
// tabla de salida. El envío los arma por partes: cada armado guarda a lo más liveRows registros y unos liveBytes de
// cuerpos en su transacción, y el montón del proceso queda acotado aunque n crezca. Se mide el primer armado (lo que
// antes era un solo armado de todo), el recorrido completo (armar y confirmar cada parte), el pico del montón y una
// «venta» concurrente (7820148305 y un INSERT con disparador cada 20 ms).
func TestLongPauseBoundedMemory(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("ADEL_N1_PAUSE_RECORDS"))
	if n <= 0 {
		t.Skip("medición: ADEL_N1_PAUSE_RECORDS=<registros>")
	}
	pad, _ := strconv.Atoi(os.Getenv("ADEL_N1_PAUSE_PAD"))
	if pad <= 0 {
		pad = 600
	}
	ctx := context.Background()
	pool := testDatabase(t)
	seed(t, pool)
	e := newEngine(t, &fakeRecords{})
	link(t, e, nil)
	settle(t, e, newCloudSim(t))

	started := time.Now()
	for done := 0; done < n; done += 20000 {
		if _, err := pool.Exec(ctx, `INSERT INTO app.catalog_categories(name, description, color)
            SELECT 'Pausa ' || ($1::int + g), repeat('x', $3::int), 'blue' FROM generate_series(1, $2::int) g`,
			done, min(20000, n-done), pad); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("acumulado: %d renglones de salida en %s", n, time.Since(started).Round(time.Millisecond))

	sale := func() time.Duration {
		start := time.Now()
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Error(err)
			return 0
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(7820148305)"); err != nil {
			t.Error(err)
			return 0
		}
		if _, err := tx.Exec(ctx, "INSERT INTO app.registers(name) VALUES ($1)", "Caja de la pausa "+newUUID()); err != nil {
			t.Error(err)
			return 0
		}
		if err := tx.Commit(ctx); err != nil {
			t.Error(err)
		}
		return time.Since(start)
	}
	summary := func(name string, samples []time.Duration) {
		if len(samples) == 0 {
			return
		}
		sorted := slices.Clone(samples)
		slices.Sort(sorted)
		t.Logf("%s: %d ventas, mediana %s, p99 %s, máx %s", name, len(sorted), sorted[len(sorted)/2],
			sorted[len(sorted)*99/100], sorted[len(sorted)-1])
	}
	var before []time.Duration
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		before = append(before, sale())
	}
	summary("ventas sin envío", before)

	var peak atomic.Uint64
	stop := make(chan struct{})
	var group sync.WaitGroup
	group.Go(func() {
		var stats runtime.MemStats
		for {
			select {
			case <-stop:
				return
			default:
			}
			runtime.ReadMemStats(&stats)
			if stats.HeapInuse > peak.Load() {
				peak.Store(stats.HeapInuse)
			}
			time.Sleep(10 * time.Millisecond)
		}
	})
	var mu sync.Mutex
	var during []time.Duration
	group.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			took := sale()
			mu.Lock()
			during = append(during, took)
			mu.Unlock()
			time.Sleep(20 * time.Millisecond)
		}
	})
	runtime.GC()
	var initial runtime.MemStats
	runtime.ReadMemStats(&initial)

	// El recorrido completo: armar una parte, confirmar sus lotes (como si la nube respondiera 200) y seguir.
	var builds, sent int
	var maxBytes, maxRecords int64
	var firstTime, buildTime time.Duration
	traversal := time.Now()
	for {
		buildStart := time.Now()
		count, err := e.BuildLive(ctx, "servidor-de-prueba", false)
		took := time.Since(buildStart)
		if err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			break
		}
		var bytes, records int64
		if err := pool.QueryRow(ctx, `SELECT coalesce(sum(octet_length(body)), 0), coalesce(sum(record_count), 0)
            FROM app.cloud_batches WHERE stream = 'live'`).Scan(&bytes, &records); err != nil {
			t.Fatal(err)
		}
		if builds == 0 {
			firstTime = took
			t.Logf("primer armado: %d lotes, %d registros, %.1f MiB de cuerpos en una transacción, %s", count, records,
				float64(bytes)/(1<<20), took.Round(time.Millisecond))
		}
		builds++
		buildTime += took
		maxBytes, maxRecords = max(maxBytes, bytes), max(maxRecords, records)
		for {
			batch, err := e.Pending(ctx, contract.StreamLive)
			if err != nil {
				t.Fatal(err)
			}
			if batch == nil {
				break
			}
			sent += batch.RecordCount
			if err := e.Accepted(ctx, batch); err != nil {
				t.Fatal(err)
			}
		}
		// Las ventas de la medición siguen escribiendo: se termina con el recorrido de lo acumulado.
		if sent >= n && liveTraversal(t, pool) == nil {
			break
		}
	}
	elapsed := time.Since(traversal)
	close(stop)
	group.Wait()
	t.Logf("recorrido: %d armados, %d registros, %s (armar %s; el primero %s); por armado a lo más %d registros y %.1f MiB",
		builds, sent, elapsed.Round(time.Millisecond), buildTime.Round(time.Millisecond), firstTime.Round(time.Millisecond),
		maxRecords, float64(maxBytes)/(1<<20))
	t.Logf("memoria del montón: antes %.1f MiB, pico %.1f MiB", float64(initial.HeapInuse)/(1<<20),
		float64(peak.Load())/(1<<20))
	summary("ventas durante el recorrido", during)

	var outbox int
	var traversing bool
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM app.cloud_outbox)::int,
            (SELECT live_target_snapshot IS NOT NULL FROM app.cloud_state)`).Scan(&outbox, &traversing); err != nil {
		t.Fatal(err)
	}
	// Las ventas de la medición también dejan renglones: los últimos salen en el armado siguiente.
	if sent < n || traversing || outbox > len(before)+len(during)+10 {
		t.Fatalf("el recorrido no terminó: %d de %d registros, recorrido %v, %d renglones de salida", sent, n, traversing, outbox)
	}
	if maxRecords > int64(e.limits.liveRows)+2 || maxBytes > int64(e.limits.liveBytes)+2<<20 {
		t.Fatalf("un armado pasó del tope: %d registros, %d bytes", maxRecords, maxBytes)
	}
}
