//go:build integration

package engine

// La época (guía 6; contrato 11): restaurar un respaldo, una semilla nueva y una semilla cambiada por otro (la
// importación del historial) cambian la época; lo pendiente se descarta y la carga empieza otra vez.

import (
	"context"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/epoch"
)

// pendingChange deja un lote live armado sin enviar y un renglón de salida sin leer.
func pendingChange(t *testing.T, pool *pgxpool.Pool, e *Engine) {
	t.Helper()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, "UPDATE app.catalog_categories SET name = name || ' pendiente' WHERE id = (SELECT id FROM app.catalog_categories ORDER BY id LIMIT 1)"); err != nil {
		t.Fatal(err)
	}
	if n, err := e.BuildLive(ctx, "servidor", false); err != nil || n != 1 {
		t.Fatalf("lote pendiente: %d %v", n, err)
	}
	if _, err := pool.Exec(ctx, "UPDATE app.catalog_categories SET name = name || ' sin leer' WHERE id = (SELECT id FROM app.catalog_categories ORDER BY id DESC LIMIT 1)"); err != nil {
		t.Fatal(err)
	}
}

// checkFreshEpoch exige que el motor esté al principio de una época: sin lotes, secuencias en 1, la carga desde cero.
func checkFreshEpoch(t *testing.T, e *Engine, want string, reason string) State {
	t.Helper()
	state, err := e.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if state.Epoch != want || state.EpochReason != reason || state.PendingLive != 0 || state.PendingHistory != 0 ||
		state.LiveNextSequence != 1 || state.HistoryNextSequence != 1 || state.History.StartedAt.IsZero() ||
		state.History.SentRecords != 0 || state.History.Complete || state.History.Source != "" ||
		state.CheckpointAfterHistory || !state.Linked {
		t.Fatalf("época nueva %s (%s): %+v", want, reason, state)
	}
	var batches int
	if err := e.pool.QueryRow(context.Background(), "SELECT count(*) FROM app.cloud_batches").Scan(&batches); err != nil || batches != 0 {
		t.Fatalf("lotes de la época anterior: %d %v", batches, err)
	}
	return state
}

// Restaurar un respaldo (una base nueva con pg_dump y pg_restore en el clúster aislado) cambia la época: el motor de la
// base restaurada descarta el lote pendiente y los renglones de salida que volvieron con el respaldo, regresa las
// secuencias a 1 y manda la carga inicial completa con la época nueva. La base original conserva la suya.
func TestEpochRestoreFromBackup(t *testing.T) {
	pool := testDatabase(t)
	seed(t, pool)
	ctx := context.Background()
	for index := range 30 {
		if _, err := insertCategoryCommitted(ctx, pool, index); err != nil {
			t.Fatal(err)
		}
	}
	e := newEngine(t, &fakeRecords{})
	e.limits.historyRecords = 9
	sim := newCloudSim(t)
	link(t, e, nil)
	settle(t, e, sim)
	original, err := epoch.Compute(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	pendingChange(t, pool, e)

	// El respaldo y la restauración en una base nueva del mismo clúster.
	dsn := testDSN(t)
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	restoredName := strings.TrimPrefix(parsed.Path, "/") + "_r"
	admin := *parsed
	admin.User = url.User("postgres")
	admin.Path = "/postgres"
	adminPool := openPool(t, admin.String(), "adel-n1-admin", 1)
	if _, err := adminPool.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{restoredName}.Sanitize()+" OWNER adel_app"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = adminPool.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{restoredName}.Sanitize()+" WITH (FORCE)")
	})
	dump := filepath.Join(t.TempDir(), "respaldo.dump")
	if output, err := exec.Command("pg_dump", "--format=custom", "--file", dump, dsn).CombinedOutput(); err != nil {
		t.Fatalf("pg_dump: %v %s", err, output)
	}
	restored := *parsed
	restored.Path = "/" + restoredName
	if output, err := exec.Command("pg_restore", "--no-owner", "--exit-on-error", "--dbname", restored.String(), dump).CombinedOutput(); err != nil {
		t.Fatalf("pg_restore: %v %s", err, output)
	}
	restoredPool := openPool(t, restored.String(), writerApplication, 4)
	enginePool := openPool(t, restored.String(), engineApplication, 2)
	e2 := New(enginePool, Options{AppVersion: "0.20.0-prueba", Logger: e.logger, Records: &fakeRecords{}})
	e2.limits.historyRecords = 9

	// La base restaurada trae el estado del respaldo: vinculada, con la época anterior y lo pendiente.
	before, err := e2.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !before.Linked || before.Epoch != original || before.PendingLive != 1 || before.OutboxRows == 0 {
		t.Fatalf("estado restaurado: %+v", before)
	}
	restoredEpoch, err := epoch.Compute(ctx, restoredPool)
	if err != nil {
		t.Fatal(err)
	}
	if restoredEpoch == original || !contract.ValidDataEpoch(restoredEpoch) {
		t.Fatalf("la época no cambió al restaurar: %s", restoredEpoch)
	}
	if changed, err := e2.CheckEpoch(ctx); err != nil || !changed {
		t.Fatalf("CheckEpoch en la base restaurada: %v %v", changed, err)
	}
	state := checkFreshEpoch(t, e2, restoredEpoch, ReasonRestore)
	if state.OutboxRows != 0 {
		t.Fatalf("quedaron %d renglones de salida del respaldo", state.OutboxRows)
	}
	if changed, err := e2.CheckEpoch(ctx); err != nil || changed {
		t.Fatalf("la época restaurada no debía volver a cambiar: %v %v", changed, err)
	}
	// La nube recibe la carga completa con la época nueva, y queda igual que la base restaurada.
	settle(t, e2, sim)
	if sim.epoch != restoredEpoch || !sim.complete {
		t.Fatalf("la nube no recibió la época nueva: %s", sim.epoch)
	}
	compareWithDatabase(t, restoredPool, sim)
	// La base original sigue con su época.
	if current, err := epoch.Compute(ctx, pool); err != nil || current != original {
		t.Fatalf("la base original cambió de época: %s %v", current, err)
	}
}

func insertCategoryCommitted(ctx context.Context, pool *pgxpool.Pool, index int) (string, error) {
	var id string
	err := pool.QueryRow(ctx, "INSERT INTO app.catalog_categories(name, color) VALUES ($1, 'red') RETURNING id::text",
		fmt.Sprintf("Época %03d", index)).Scan(&id)
	return id, err
}

// Una época nueva a propósito (sequence_gap sin los lotes que faltan) y una semilla cambiada por otra transacción (lo
// que hace la importación del historial): el armado la nota en su propia instantánea, no saca ningún lote con la época
// anterior y empieza la nueva. Un 200 de un lote descartado no cambia nada.
func TestNewEpochAndSeedChangedByOthers(t *testing.T) {
	pool := testDatabase(t)
	seed(t, pool)
	ctx := context.Background()
	for index := range 20 {
		if _, err := insertCategoryCommitted(ctx, pool, index); err != nil {
			t.Fatal(err)
		}
	}
	var catalogEpoch string
	if err := pool.QueryRow(ctx, "SELECT epoch::text FROM app.catalog_epoch").Scan(&catalogEpoch); err != nil {
		t.Fatal(err)
	}
	e := newEngine(t, &fakeRecords{})
	e.limits.historyRecords = 6
	sim := newCloudSim(t)
	link(t, e, nil)
	settle(t, e, sim)
	first := sim.epoch

	// Época nueva a propósito.
	pendingChange(t, pool, e)
	discarded, err := e.Pending(ctx, contract.StreamLive)
	if err != nil || discarded == nil {
		t.Fatalf("lote pendiente: %v", err)
	}
	if err := e.NewEpoch(ctx, "sequence_gap"); err != nil {
		t.Fatal(err)
	}
	second, err := epoch.Compute(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	if second == first {
		t.Fatal("NewEpoch no cambió la época")
	}
	checkFreshEpoch(t, e, second, "sequence_gap")
	if err := e.Accepted(ctx, discarded); err != nil {
		t.Fatalf("el 200 de un lote descartado: %v", err)
	}
	settle(t, e, sim)
	if sim.epoch != second {
		t.Fatal("la nube no recibió la segunda época")
	}
	compareWithDatabase(t, pool, sim)

	// Otra transacción cambia la semilla (como la importación del historial) con un lote pendiente: el armado no usa
	// la época anterior.
	pendingChange(t, pool, e)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := epoch.RenewSeed(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	third, err := epoch.Compute(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	// El lote pendiente ya armado sale (se armó antes del cambio); el siguiente armado nota la época nueva.
	drain(t, e, sim)
	if _, err := pool.Exec(ctx, "UPDATE app.catalog_categories SET description = 'después de la semilla'"); err != nil {
		t.Fatal(err)
	}
	if n, err := e.BuildLive(ctx, "servidor", false); err != nil || n != 0 {
		t.Fatalf("el armado con la semilla cambiada: %d %v", n, err)
	}
	checkFreshEpoch(t, e, third, ReasonRestore)
	settle(t, e, sim)
	if sim.epoch != third {
		t.Fatal("la nube no recibió la tercera época")
	}
	compareWithDatabase(t, pool, sim)

	// Una semilla renovada y deshecha no cambia nada.
	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := epoch.RenewSeed(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if changed, err := e.CheckEpoch(ctx); err != nil || changed {
		t.Fatalf("una semilla deshecha cambió la época: %v %v", changed, err)
	}
	// La época del catálogo de las terminales no se tocó.
	var after string
	if err := pool.QueryRow(ctx, "SELECT epoch::text FROM app.catalog_epoch").Scan(&after); err != nil || after != catalogEpoch {
		t.Fatalf("catalog_epoch cambió: %s %s %v", catalogEpoch, after, err)
	}
}
