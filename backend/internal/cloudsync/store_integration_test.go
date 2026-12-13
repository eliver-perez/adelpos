//go:build integration

package cloudsync

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/database"
)

// Etapa N1, Fase E, contra PostgreSQL (una base desechable adel_pos_test_*): el estado propio del envío en
// app.cloud_state (sección «Fase E» de la 0033), el candado 7820148312 de sesión en el pool propio de dos conexiones y,
// sobre todo, que **una nube lenta o caída no afecta una venta**: mientras el trabajo espera a la nube con su candado
// tomado, una escritura con el candado de la operación (7820148305) y un disparador de la tabla de salida confirma
// enseguida, y ningún error del envío la deshace. El motor sigue siendo el simulado (la Fase C hace el real).

func integrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("ADEL_TEST_DATABASE_URL")
	parsed, err := url.Parse(dsn)
	if err != nil || !strings.HasPrefix(parsed.Path, "/adel_pos_test_") {
		t.Fatal("Se requiere una base temporal exclusiva")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	reset := func() {
		if _, err := pool.Exec(context.Background(), "DROP SCHEMA IF EXISTS app CASCADE; DROP TABLE IF EXISTS public.schema_migrations"); err != nil {
			t.Fatal(err)
		}
	}
	reset()
	t.Cleanup(func() {
		reset()
		pool.Close()
	})
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestPostgresStoreAndLock(t *testing.T) {
	shared := integrationPool(t)
	ctx := context.Background()
	pool, err := OpenPool(shared)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if pool.Config().MaxConns != 2 {
		t.Fatalf("el pool propio tiene %d conexiones", pool.Config().MaxConns)
	}
	store := pgStore{pool: pool}
	empty, err := store.Load(ctx)
	if err != nil || empty.LastContactAt != nil || empty.StoppedCode != "" || empty.Cloud != nil || empty.RetryAttempts != 0 {
		t.Fatalf("estado inicial: %+v %v", empty, err)
	}
	now := time.Date(2026, 12, 7, 18, 0, 0, 123456000, time.UTC)
	later := now.Add(time.Minute)
	// La «Última sincronización» es del motor (last_accepted_at): el estado propio nunca la toca.
	accepted := now.Add(-time.Hour)
	if _, err := shared.Exec(ctx, "UPDATE app.cloud_state SET last_accepted_at=$1", accepted); err != nil {
		t.Fatal(err)
	}
	saved := syncState{
		LastContactAt: &now, LastErrorCode: "unavailable", LastErrorMessage: "ADEL POS Cloud no está disponible.",
		LastErrorAt: &now, PausedUntil: &later, PauseReason: "unavailable", RetryAttempts: 3, StoppedCode: "",
		LiveStoppedCode: "sequence_conflict", StoppedEpoch: "epoca-de-la-parada", Cloud: []byte(`{"active":true,"reason":"active"}`),
		ClockWarning: true, QuarantinedRecords: 2, LicenseDeliveredSHA256: strings.Repeat("a", 64),
		LicenseRejectedSHA256: strings.Repeat("b", 64), LicenseRejectedReason: "stale_revision",
		CheckpointID: checkpointA, CheckpointResult: CheckpointMismatch, CheckpointAt: &later, CheckpointEpoch: "epoca-del-corte",
	}
	if err := store.Save(ctx, saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(ctx)
	if err != nil || !loaded.LastContactAt.Equal(now) || !loaded.LastErrorAt.Equal(now) || !loaded.PausedUntil.Equal(later) ||
		loaded.RetryAttempts != 3 || loaded.LastErrorCode != "unavailable" || loaded.PauseReason != "unavailable" ||
		loaded.LiveStoppedCode != "sequence_conflict" || loaded.HistoryStoppedCode != "" ||
		loaded.StoppedEpoch != "epoca-de-la-parada" || !loaded.ClockWarning || loaded.QuarantinedRecords != 2 ||
		loaded.LicenseDeliveredSHA256 != strings.Repeat("a", 64) || loaded.LicenseRejectedSHA256 != strings.Repeat("b", 64) ||
		loaded.LicenseRejectedReason != "stale_revision" || !strings.Contains(string(loaded.Cloud), `"active": true`) ||
		loaded.CheckpointID != checkpointA || loaded.CheckpointResult != CheckpointMismatch || !loaded.CheckpointAt.Equal(later) ||
		loaded.CheckpointEpoch != "epoca-del-corte" {
		t.Fatalf("estado guardado: %+v %v", loaded, err)
	}
	// Etapa N2 (N2-D3): el corte comparado va completo o no va (la restricción de la 0034); un Save que lo rompiera no
	// cambia nada.
	broken := saved
	broken.CheckpointAt = nil
	if err := store.Save(ctx, broken); err == nil {
		t.Fatal("se guardó un corte sin su hora")
	}
	broken = saved
	broken.CheckpointResult = "not_compared"
	if err := store.Save(ctx, broken); err == nil {
		t.Fatal("se guardó un corte not_compared")
	}
	broken = saved
	broken.CheckpointEpoch = ""
	if err := store.Save(ctx, broken); err == nil {
		t.Fatal("se guardó un corte sin su época")
	}
	broken = saved
	broken.CheckpointEpoch = "época con espacios"
	if err := store.Save(ctx, broken); err == nil {
		t.Fatal("se guardó un corte con una época inválida")
	}
	if again, err := store.Load(ctx); err != nil || again.CheckpointID != checkpointA || again.RetryAttempts != 3 {
		t.Fatalf("un Save rechazado cambió el estado: %+v %v", again, err)
	}
	if err := store.Save(ctx, syncState{}); err != nil {
		t.Fatal(err)
	}
	if cleared, _ := store.Load(ctx); cleared.PausedUntil != nil || cleared.Cloud != nil || cleared.LastErrorCode != "" ||
		cleared.StoppedEpoch != "" || cleared.LastContactAt != nil || cleared.CheckpointID != "" ||
		cleared.CheckpointResult != "" || cleared.CheckpointAt != nil || cleared.CheckpointEpoch != "" {
		t.Fatalf("estado limpio: %+v", cleared)
	}
	var lastAccepted time.Time
	if err := shared.QueryRow(ctx, "SELECT last_accepted_at FROM app.cloud_state").Scan(&lastAccepted); err != nil ||
		!lastAccepted.Equal(accepted) {
		t.Fatalf("el estado propio tocó last_accepted_at: %s %v", lastAccepted, err)
	}

	// El candado: de sesión, sin esperar; otro servidor no lo obtiene mientras tanto, y se suelta al terminar.
	locker := pgLocker{pool: pool}
	release, acquired, err := locker.TryLock(ctx)
	if err != nil || !acquired {
		t.Fatalf("candado libre: %v %v", acquired, err)
	}
	if other := tryOther(t, shared); other {
		t.Fatal("otro servidor tomó 7820148312 mientras el envío lo tenía")
	}
	if _, again, _ := locker.TryLock(ctx); again {
		t.Fatal("el candado se tomó dos veces")
	}
	release()
	if other := tryOther(t, shared); !other {
		t.Fatal("el candado no se soltó")
	}
	// Otro servidor lo tiene: el envío no lo obtiene y no espera.
	holder, err := shared.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := holder.Exec(ctx, "SELECT pg_advisory_lock($1)", SendLock); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	if _, acquired, err := locker.TryLock(ctx); acquired || err != nil || time.Since(started) > 2*time.Second {
		t.Fatalf("con el candado de otro: %v %v %s", acquired, err, time.Since(started))
	}
	if _, err := holder.Exec(ctx, "SELECT pg_advisory_unlock($1)", SendLock); err != nil {
		t.Fatal(err)
	}
	holder.Release()
}

// tryOther intenta el candado del envío desde otra sesión (otro servidor) y lo suelta si lo obtuvo.
func tryOther(t *testing.T, pool *pgxpool.Pool) bool {
	t.Helper()
	connection, err := pool.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Release()
	var acquired bool
	if err := connection.QueryRow(context.Background(), "SELECT pg_try_advisory_lock($1)", SendLock).Scan(&acquired); err != nil {
		t.Fatal(err)
	}
	if acquired {
		if _, err := connection.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", SendLock); err != nil {
			t.Fatal(err)
		}
	}
	return acquired
}

// Con la nube colgada, el trabajo de envío espera con su candado tomado en su pool propio; una «venta» (el candado de la
// operación y una escritura con disparador de la tabla de salida) confirma sin esperar. Cuando la nube por fin falla, el
// lote sigue en la cola y la venta sigue confirmada.
func TestSlowCloudNeverDelaysASale(t *testing.T) {
	shared := integrationPool(t)
	ctx := context.Background()
	pool, err := OpenPool(shared)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	h := newHarness(t, 0)
	h.service = New(Options{Pool: pool, Engine: h.engine, License: h.manager, LinkFile: h.linkFile, TestMode: true,
		Now: h.clock.Now, RequestTimeout: 3 * time.Second})
	h.link()
	h.engine.SetHistoryComplete(true)
	h.engine.SetLiveToBuild(1)
	arrived := make(chan struct{}, 1)
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches {
			arrived <- struct{}{}
			return &cloudtest.Reply{Status: 200, Body: "{}", Delay: time.Minute}
		}
		return nil
	})
	done := make(chan time.Duration, 1)
	go func() {
		done <- h.service.Cycle(ctx)
	}()
	select {
	case <-arrived:
	case <-time.After(10 * time.Second):
		t.Fatal("el lote no llegó a la nube simulada")
	}
	// La nube está colgada y el envío tiene 7820148312: una venta no espera nada.
	if tryOther(t, shared) {
		t.Fatal("el envío no tenía su candado mientras esperaba a la nube")
	}
	started := time.Now()
	tx, err := shared.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(7820148305)"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "INSERT INTO app.registers(name) VALUES ('Caja de la venta')"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("la venta esperó %s con la nube colgada", elapsed)
	}
	var wait time.Duration
	select {
	case wait = <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("el ciclo no terminó con el plazo de la petición")
	}
	var registers, outbox int
	if err := shared.QueryRow(ctx, `SELECT (SELECT count(*) FROM app.registers WHERE name='Caja de la venta'),
        (SELECT count(*) FROM app.cloud_outbox WHERE record_type='registers')`).Scan(&registers, &outbox); err != nil ||
		registers != 1 || outbox != 1 {
		t.Fatalf("la venta no quedó confirmada con su renglón de salida: %d %d %v", registers, outbox, err)
	}
	stored, err := pgStore{pool: pool}.Load(ctx)
	if err != nil || stored.PauseReason != client.ReasonTimeout || wait != 30*time.Second || h.engine.PendingCount("live") != 1 ||
		h.engine.Count("Accepted") != 0 {
		t.Fatalf("después de la nube colgada: %+v %s %v", stored, wait, err)
	}
	// El candado quedó libre al terminar el ciclo.
	if !tryOther(t, shared) {
		t.Fatal("el ciclo no soltó 7820148312")
	}
}

// Etapa N2 (N2-D3, con las correcciones R-1 y R-2 de la revisión), contra PostgreSQL: el último corte comparado se
// guarda en app.cloud_state (sección «Fase A» de la 0034) con su época, antes de sacar el lote de la cola; lo lee un
// servidor que vuelve a arrancar; un match de la misma época no lo quita y uno de la época nueva sí; desconectar lo
// vacía. Lo escribe el estado propio en su transacción corta del pool propio.
func TestCheckpointInTheDatabase(t *testing.T) {
	shared := integrationPool(t)
	ctx := context.Background()
	pool, err := OpenPool(shared)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	h := newHarness(t, 0)
	newService := func() *Service {
		return New(Options{Pool: pool, Engine: h.engine, License: h.manager, LinkFile: h.linkFile, TestMode: true,
			Now: h.clock.Now, RequestTimeout: 5 * time.Second})
	}
	h.service = newService()
	h.link()
	h.engine.SetHistoryComplete(true)
	type savedCheckpoint struct {
		id, result, epoch string
		at                *time.Time
	}
	row := func() savedCheckpoint {
		t.Helper()
		var id, result, epoch *string
		var at *time.Time
		if err := shared.QueryRow(ctx, `SELECT compared_checkpoint_id::text, compared_checkpoint_result, compared_checkpoint_at,
            compared_checkpoint_epoch FROM app.cloud_state`).Scan(&id, &result, &at, &epoch); err != nil {
			t.Fatal(err)
		}
		if id == nil || result == nil || epoch == nil {
			return savedCheckpoint{at: at}
		}
		return savedCheckpoint{id: *id, result: *result, epoch: *epoch, at: at}
	}
	send := func(checkpoint cloudtest.Checkpoint) {
		t.Helper()
		h.cloud.SetCheckpoints(func(*contract.Batch) []cloudtest.Checkpoint {
			return []cloudtest.Checkpoint{checkpoint}
		})
		h.engine.SetLiveToBuild(1)
		h.service.Cycle(ctx)
		if h.engine.PendingCount("live") != 0 {
			t.Fatalf("no salió el lote: %v", h.engine.Calls())
		}
	}
	if saved := row(); saved.id != "" || saved.result != "" || saved.at != nil {
		t.Fatalf("recién vinculada: %+v", saved)
	}
	firstEpoch := h.engineEpoch()
	mismatchAt := h.clock.Now()
	send(cloudtest.Checkpoint{ID: checkpointA, Result: CheckpointMismatch})
	if saved := row(); saved.id != checkpointA || saved.result != CheckpointMismatch || saved.at == nil ||
		!saved.at.Equal(mismatchAt) || saved.epoch != firstEpoch {
		t.Fatalf("mismatch en la base: %+v", saved)
	}
	// Otro arranque del servidor lo lee de la base.
	h.service = newService()
	view, err := h.service.Status(ctx, false)
	if err != nil || view.Checkpoint == nil || view.Checkpoint.Result != CheckpointMismatch || view.Checkpoint.ID != checkpointA ||
		view.Checkpoint.At != contract.FormatInstant(mismatchAt) {
		t.Fatalf("después de reiniciar: %+v %v", view.Checkpoint, err)
	}
	// Un match de la misma época no lo quita (R-1).
	h.clock.Advance(time.Minute)
	send(cloudtest.Checkpoint{ID: checkpointC, Result: CheckpointMatch})
	if saved := row(); saved.id != checkpointA || saved.result != CheckpointMismatch || !saved.at.Equal(mismatchAt) {
		t.Fatalf("un match de la misma época quitó el mismatch: %+v", saved)
	}
	// La época nueva por soporte: su primer resultado lo reemplaza.
	if _, err := h.service.NewEpoch(ctx); err != nil {
		t.Fatal(err)
	}
	h.engine.SetHistoryComplete(true)
	if saved := row(); saved.result != CheckpointMismatch {
		t.Fatalf("la época nueva quitó el mismatch antes de un resultado: %+v", saved)
	}
	h.clock.Advance(time.Minute)
	matchAt := h.clock.Now()
	send(cloudtest.Checkpoint{ID: checkpointC, Result: CheckpointMatch})
	if saved := row(); saved.id != checkpointC || saved.result != CheckpointMatch || saved.at == nil || !saved.at.Equal(matchAt) ||
		saved.epoch != h.engineEpoch() || saved.epoch == firstEpoch {
		t.Fatalf("match de la época nueva en la base: %+v", saved)
	}
	if _, err := h.service.Unlink(ctx, false); err != nil {
		t.Fatal(err)
	}
	if saved := row(); saved.id != "" || saved.result != "" || saved.epoch != "" || saved.at != nil {
		t.Fatalf("después de desconectar: %+v", saved)
	}
	h.noFailures()
}

// Etapa N3 (N3-D8): lo de la consulta de fondo de la conexión automática (la sección «Fase B» de la 0035) se lee y se
// escribe aparte, en su transacción corta: Save (que vincular y desconectar llaman con el estado desde cero) no lo
// toca, y la base rechaza un «ready» sin la licencia consultada.
func TestPostgresAutoCheckState(t *testing.T) {
	shared := integrationPool(t)
	ctx := context.Background()
	pool, err := OpenPool(shared)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	store := pgStore{pool: pool}
	empty, err := store.LoadAutoCheck(ctx)
	if err != nil || empty.LicenseSHA256 != "" || empty.Ready || empty.At != nil {
		t.Fatalf("la consulta de fondo nace vacía: %+v %v", empty, err)
	}
	at := time.Date(2026, 12, 13, 16, 0, 0, 123456000, time.UTC)
	sha := strings.Repeat("ab", 32)
	if err := store.SaveAutoCheck(ctx, autoCheckState{LicenseSHA256: sha, Ready: true, At: &at}); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(ctx, syncState{}); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadAutoCheck(ctx)
	if err != nil || loaded.LicenseSHA256 != sha || !loaded.Ready || loaded.At == nil || !loaded.At.Equal(at) {
		t.Fatalf("Save tocó la consulta de fondo, o no se guardó: %+v %v", loaded, err)
	}
	if err := store.SaveAutoCheck(ctx, autoCheckState{Ready: true}); err == nil {
		t.Fatal("la base aceptó «ready» sin la licencia consultada")
	}
	loaded.Ready = false
	if err := store.SaveAutoCheck(ctx, loaded); err != nil {
		t.Fatal(err)
	}
	if again, err := store.LoadAutoCheck(ctx); err != nil || again.Ready || again.LicenseSHA256 != sha {
		t.Fatalf("apagar el aviso conserva la licencia: %+v %v", again, err)
	}
	// El estado del envío no cambió por escribir la consulta de fondo.
	if state, err := store.Load(ctx); err != nil || state.LastContactAt != nil || state.StoppedCode != "" {
		t.Fatalf("el estado del envío: %+v %v", state, err)
	}
}
