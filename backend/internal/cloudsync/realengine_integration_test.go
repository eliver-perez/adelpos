//go:build integration

package cloudsync

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/engine"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa N1, Fase E, con el motor real (Fase C) y los registros reales (Fase D) sobre PostgreSQL, contra la nube
// simulada que verifica cada firma: vincular, la carga inicial completa y el corte posterior a ella, un cambio por live,
// y las respuestas que corrigen o detienen el envío (la nube caída, sequence_conflict hasta una época nueva,
// payload_too_large que divide un lote real, sequence_gap que empieza una época nueva, la vinculación cerrada en la nube)
// y desconectar. Ningún registro iría a cuarentena ni traería columnas excluidas.

type realHarness struct {
	t       *testing.T
	pool    *pgxpool.Pool
	cloud   *cloudtest.Server
	engine  Engine
	service *Service
	clock   *licensingtest.Clock
	sales   int
}

func seedInstallation(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for _, statement := range []string{
		`INSERT INTO app.establishment(name, timezone) VALUES ('Fonda de la Fase E', 'America/Mexico_City')`,
		`INSERT INTO app.roles(code, name, reserved) VALUES ('administrator', 'Administrador', false),
            ('support', 'Soporte reservado', true) ON CONFLICT DO NOTHING`,
		`INSERT INTO app.users(username, display_name, role_id, support)
            SELECT 'sa', 'Soporte', id, true FROM app.roles WHERE code = 'support' ON CONFLICT DO NOTHING`,
		`INSERT INTO app.users(username, display_name, password_hash, role_id)
            SELECT 'admin', 'Administrador', 'hash-de-prueba', id FROM app.roles WHERE code = 'administrator'`,
		`INSERT INTO app.registers(name) VALUES ('Caja E')`,
		`INSERT INTO app.devices(name, secret_hash, register_id) SELECT 'Caja principal', 'hash-e', id FROM app.registers`,
		`INSERT INTO app.inventory_units(code, name, dimension, factor) VALUES ('pieza_e', 'Pieza E', 'count', 1)`,
		`INSERT INTO app.inventory_warehouses(name) VALUES ('Almacén E')`,
	} {
		if _, err := pool.Exec(context.Background(), statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
}

func newRealHarness(t *testing.T) *realHarness {
	t.Helper()
	pool := integrationPool(t)
	seedInstallation(t, pool)
	jobPool, err := OpenPool(pool)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(jobPool.Close)
	clock := licensingtest.NewClock(time.Now().UTC().Truncate(time.Second))
	fixture := licensingtest.New(t, clock)
	manager := fixture.Start()
	fixture.Accept(manager, licensingtest.Perpetual(2, 2, 1))
	h := &realHarness{t: t, pool: pool, cloud: cloudtest.New(t, cloudtest.Options{}), clock: clock}
	h.engine = NewEngine(jobPool, engine.Options{AppVersion: "0.20.0"})
	h.service = New(Options{Pool: jobPool, Engine: h.engine, License: manager, LinkFile: filepath.Join(t.TempDir(), LinkFileName),
		AppVersion: "0.20.0", TestMode: true, Now: clock.Now, RequestTimeout: 10 * time.Second})
	return h
}

func (h *realHarness) state() EngineState {
	h.t.Helper()
	state, err := h.engine.State(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	return state
}

// sale es un cambio en una tabla del contrato, en su propia transacción (como lo haría una venta).
func (h *realHarness) sale() {
	h.t.Helper()
	h.sales++
	if _, err := h.pool.Exec(context.Background(), "INSERT INTO app.registers(name) VALUES ($1)", fmt.Sprintf("Caja venta %d", h.sales)); err != nil {
		h.t.Fatal(err)
	}
}

// checkReceived revisa como la nube cada registro recibido: ninguno iría a cuarentena ni traería columnas excluidas; y
// ninguna firma falló.
func (h *realHarness) checkReceived() {
	h.t.Helper()
	if failures := h.cloud.Failures(); len(failures) > 0 {
		h.t.Fatalf("la nube simulada rechazó firmas o formas: %v", failures)
	}
	for _, batch := range h.cloud.Batches() {
		for index := range batch.Records {
			checked := contract.CheckRecord(&batch.Records[index])
			if checked.Problem != nil || len(checked.Dropped) > 0 {
				h.t.Fatalf("%s %s: cuarentena %+v, descartadas %v", batch.Stream, batch.Records[index].Type, checked.Problem, checked.Dropped)
			}
		}
	}
}

// received son los lotes que llegaron a la nube (también los que respondió con un error), en orden.
func (h *realHarness) received() []*contract.Batch {
	return h.cloud.Batches()
}

func hasType(batch *contract.Batch, recordType string) bool {
	for _, record := range batch.Records {
		if record.Type == recordType {
			return true
		}
	}
	return false
}

func TestRealEngineEndToEnd(t *testing.T) {
	h := newRealHarness(t)
	ctx := context.Background()
	result, err := h.service.Link(ctx, h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B")
	if err != nil || result.NewEpoch {
		t.Fatalf("vincular: %+v %v", result, err)
	}
	if state := h.state(); !state.Linked || state.CloudURL != h.cloud.BaseURL() || state.Epoch == "" || state.EpochReason != engine.ReasonLink {
		t.Fatalf("estado después de vincular: %+v", state)
	}

	// La carga inicial completa y, después de su 200, el corte posterior por live. La nube simulada dice que cuadra:
	// queda en el estado (etapa N2, N2-D3).
	h.cloud.SetCheckpoints(cloudtest.AnswerCheckpoints(CheckpointMatch))
	if wait := h.service.Cycle(ctx); wait != DefaultInterval {
		t.Fatalf("espera después de la carga inicial: %s", wait)
	}
	state := h.state()
	if !state.HistoryComplete || state.PendingLive != 0 || state.PendingHistory != 0 || state.OutboxRows != 0 {
		t.Fatalf("después de la carga inicial: %+v", state)
	}
	batches := h.received()
	complete, checkpointAfter := -1, -1
	for index, batch := range batches {
		if batch.Stream == contract.StreamHistory && batch.History != nil && batch.History.Complete {
			complete = index
		}
		if batch.Stream == contract.StreamLive && hasType(batch, contract.TypeLedgerCheckpoint) && complete >= 0 {
			checkpointAfter = index
		}
	}
	if complete < 0 || checkpointAfter < complete {
		t.Fatalf("la carga inicial no se cerró o el corte no salió después: %d %d de %d lotes", complete, checkpointAfter, len(batches))
	}
	lastCheckpoint := ""
	for _, record := range batches[checkpointAfter].Records {
		if record.Type == contract.TypeLedgerCheckpoint {
			lastCheckpoint = record.ID
		}
	}
	if view, err := h.service.Status(ctx, false); err != nil || view.Checkpoint == nil || view.Checkpoint.Result != CheckpointMatch ||
		view.Checkpoint.ID != lastCheckpoint || view.Checkpoint.At == "" {
		t.Fatalf("el corte comparado en el estado: %+v %v", view.Checkpoint, err)
	}
	h.checkReceived()

	// Un cambio llega por live, con una versión mayor que la de la carga inicial.
	before := len(h.received())
	h.sale()
	h.service.Cycle(ctx)
	live := h.received()[before:]
	found := false
	for _, batch := range live {
		for _, record := range batch.Records {
			if record.Type == "registers" && strings.Contains(string(record.Data), "Caja venta 1") && record.Version > 1 {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("el cambio no llegó por live: %d lotes", len(live))
	}

	// La nube caída: el lote se queda en la cola y el envío espera; cuando vuelve, sale.
	down := true
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && down {
			return cloudtest.ErrorReply(503, "unavailable", true, nil)
		}
		return nil
	})
	h.sale()
	if wait := h.service.Cycle(ctx); wait != 30*time.Second || h.state().PendingLive != 1 {
		t.Fatalf("con la nube caída: %s %+v", wait, h.state())
	}
	down = false
	h.clock.Advance(time.Minute)
	h.service.Cycle(ctx)
	if state := h.state(); state.PendingLive != 0 || state.OutboxRows != 0 {
		t.Fatalf("cuando la nube volvió: %+v", state)
	}

	// sequence_conflict detiene live (history sigue) hasta una época nueva; una época nueva a propósito (como la
	// importación del historial) lo libera y todo se vuelve a mandar desde 1.
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && request.Batch.Stream == contract.StreamLive {
			return cloudtest.ErrorReply(409, "sequence_conflict", false, map[string]any{"stream": "live"})
		}
		return nil
	})
	h.sale()
	h.service.Cycle(ctx)
	h.sale()
	attempts := len(h.received())
	h.service.Cycle(ctx)
	if len(h.received()) != attempts || h.state().PendingLive != 1 {
		t.Fatalf("live detenido volvió a enviar: %d → %d", attempts, len(h.received()))
	}
	h.cloud.SetHook(nil)
	if err := h.engine.NewEpoch(ctx, "legacy_import"); err != nil {
		t.Fatal(err)
	}
	h.service.Cycle(ctx)
	if state := h.state(); state.EpochReason != "legacy_import" || !state.HistoryComplete || state.PendingLive != 0 {
		t.Fatalf("después de la época nueva: %+v", state)
	}
	if stored, _ := h.service.store.Load(ctx); stored.LiveStoppedCode != "" {
		t.Fatalf("la parada de live siguió en la época nueva: %+v", stored)
	}

	// payload_too_large: el primer lote de la carga inicial de una época nueva se divide (el motor real) y sigue.
	split := false
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && request.Batch.Stream == contract.StreamHistory && !split {
			split = true
			return cloudtest.ErrorReply(413, "payload_too_large", false, map[string]any{"limit_bytes": 4194304})
		}
		return nil
	})
	if err := h.engine.NewEpoch(ctx, "prueba_division"); err != nil {
		t.Fatal(err)
	}
	before = len(h.received())
	h.service.Cycle(ctx)
	var rejected, first *contract.Batch
	for _, batch := range h.received()[before:] {
		if batch.Stream != contract.StreamHistory {
			continue
		}
		if rejected == nil {
			rejected = batch
		} else if first == nil {
			first = batch
		}
	}
	if !split || rejected == nil || first == nil || first.Sequence != rejected.Sequence || first.BatchID == rejected.BatchID ||
		len(first.Records) >= len(rejected.Records) || !h.state().HistoryComplete {
		t.Fatalf("división del lote: %v %+v %+v", split, rejected, first)
	}

	// sequence_gap: la nube espera una secuencia anterior que ya no está: época nueva («sequence_gap») y todo otra vez.
	gap := true
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && request.Batch.Stream == contract.StreamLive && gap && request.Batch.Sequence > 1 {
			gap = false
			return cloudtest.ErrorReply(409, "sequence_gap", false, map[string]any{"stream": "live", "expected_sequence": 1})
		}
		return nil
	})
	h.sale()
	h.service.Cycle(ctx)
	if state := h.state(); gap || state.EpochReason != "sequence_gap" || !state.HistoryComplete || state.PendingLive != 0 {
		t.Fatalf("sequence_gap: %v %+v", gap, state)
	}

	// La nube cierra la vinculación: deja de enviar y el lote se queda; desconectar borra lo local y la salida se vacía.
	h.cloud.SetHook(nil)
	h.cloud.Unlink(h.service.license.ServerID(), "by_owner")
	h.sale()
	h.service.Cycle(ctx)
	if stored, _ := h.service.store.Load(ctx); stored.StoppedCode != client.CodeInstallationUnlinked || h.state().PendingLive != 1 {
		t.Fatalf("vinculación cerrada en la nube: %+v %+v", stored, h.state())
	}
	unlinked, err := h.service.Unlink(ctx, false)
	if err != nil || !unlinked.AlreadyUnlinked {
		t.Fatalf("desconectar: %+v %v", unlinked, err)
	}
	h.sale()
	h.service.Cycle(ctx)
	if state := h.state(); state.Linked || state.PendingLive != 0 || state.OutboxRows != 0 {
		t.Fatalf("sin vincular la salida no se vació: %+v", state)
	}
	h.checkReceived()
	summary, records, types := []string{}, 0, map[string]bool{}
	for _, batch := range h.received() {
		summary = append(summary, fmt.Sprintf("%s:%d(%d)", batch.Stream, batch.Sequence, len(batch.Records)))
		records += len(batch.Records)
		for _, record := range batch.Records {
			types[record.Type] = true
		}
	}
	t.Logf("lotes recibidos: %d, registros: %d, tipos: %d; %s", len(summary), records, len(types), strings.Join(summary, " "))
}

// Con el motor real: se restaura la carpeta de datos completa (la época no cambia y las secuencias retroceden), la nube
// simulada responde sequence_conflict por sus reglas de secuencia y live se detiene. Soporte pide una época nueva
// (Service.NewEpoch, POST cloud/new-epoch): la parada se quita, la «Última sincronización» sigue siendo la del último 200
// y todo se vuelve a mandar desde 1 con la época nueva. No pide el candado del envío: otro servidor con 7820148312 no la
// detiene.
func TestRealEngineNewEpochBySupport(t *testing.T) {
	h := newRealHarness(t)
	ctx := context.Background()
	if _, err := h.service.NewEpoch(ctx); !errors.Is(err, ErrNotLinked) {
		t.Fatalf("sin vincular: %v", err)
	}
	if _, err := h.service.Link(ctx, h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B"); err != nil {
		t.Fatal(err)
	}
	h.service.Cycle(ctx)
	h.sale()
	h.service.Cycle(ctx)
	if state := h.state(); !state.HistoryComplete || state.PendingLive != 0 || state.LiveNextSequence < 2 {
		t.Fatalf("antes de restaurar: %+v", state)
	}
	// «Restaurar la carpeta de datos completa»: la base vuelve al pasado con la misma época y las secuencias retroceden.
	if _, err := h.pool.Exec(ctx, "UPDATE app.cloud_state SET live_next_sequence = 1"); err != nil {
		t.Fatal(err)
	}
	h.sale()
	h.service.Cycle(ctx)
	view, err := h.service.Status(ctx, false)
	if err != nil || view.Stopped == nil || view.Stopped.Scope != contract.StreamLive ||
		view.Stopped.Code != client.CodeSequenceConflict || view.LastAcceptedAt == nil || h.state().PendingLive != 1 {
		t.Fatalf("sequence_conflict: %+v %v", view, err)
	}
	lastAccepted := *view.LastAcceptedAt
	previous := h.state().Epoch

	// Otro servidor tiene el candado del envío: la época nueva no lo espera.
	holder, err := h.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := holder.Exec(ctx, "SELECT pg_advisory_lock($1)", SendLock); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	result, err := h.service.NewEpoch(ctx)
	elapsed := time.Since(started)
	if _, unlockErr := holder.Exec(ctx, "SELECT pg_advisory_unlock($1)", SendLock); unlockErr != nil {
		t.Fatal(unlockErr)
	}
	holder.Release()
	if err != nil || elapsed > 5*time.Second || result.PreviousEpoch != previous || result.Epoch == previous ||
		len(result.Released) != 1 || result.Released[0] != (ReleasedStop{Scope: contract.StreamLive, Code: client.CodeSequenceConflict}) {
		t.Fatalf("época nueva (%s): %+v %v", elapsed, result, err)
	}
	if state := h.state(); state.EpochReason != EpochReasonSupport || state.Epoch != result.Epoch || state.PendingLive != 0 ||
		state.HistoryComplete || state.LiveNextSequence != 1 || state.HistoryNextSequence != 1 {
		t.Fatalf("estado de la época nueva: %+v", state)
	}
	if stored, _ := h.service.store.Load(ctx); stored.LiveStoppedCode != "" || stored.StoppedEpoch != "" {
		t.Fatalf("la parada siguió: %+v", stored)
	}
	view, _ = h.service.Status(ctx, false)
	if view.Stopped != nil || view.State != StateSending || view.LastAcceptedAt == nil || *view.LastAcceptedAt != lastAccepted {
		t.Fatalf("estado después de la época nueva: %+v", view)
	}

	// El ciclo vuelve a mandar todo desde 1 con la época nueva (la venta que se quedó en el lote descartado va en la
	// carga inicial).
	before := len(h.received())
	h.service.Cycle(ctx)
	first, sale := map[string]int64{}, false
	for _, batch := range h.received()[before:] {
		if batch.DataEpoch != result.Epoch {
			t.Fatalf("un lote con otra época: %s %s:%d", batch.DataEpoch, batch.Stream, batch.Sequence)
		}
		if _, seen := first[batch.Stream]; !seen {
			first[batch.Stream] = batch.Sequence
		}
		for _, record := range batch.Records {
			if record.Type == "registers" && strings.Contains(string(record.Data), fmt.Sprintf("Caja venta %d", h.sales)) {
				sale = true
			}
		}
	}
	if first[contract.StreamLive] != 1 || first[contract.StreamHistory] != 1 || !sale {
		t.Fatalf("con la época nueva no se mandó todo desde 1: %v, venta %v", first, sale)
	}
	view, _ = h.service.Status(ctx, false)
	if state := h.state(); !state.HistoryComplete || state.PendingLive != 0 || state.OutboxRows != 0 || view.State != StateUpToDate ||
		view.LastAcceptedAt == nil || *view.LastAcceptedAt == lastAccepted {
		t.Fatalf("después de volver a mandar: %+v %+v", state, view)
	}
	h.checkReceived()
}

// Con el motor real: la nube colgada no retrasa una venta, y el lote se queda en la cola.
func TestRealEngineSlowCloudNeverDelaysASale(t *testing.T) {
	h := newRealHarness(t)
	ctx := context.Background()
	if _, err := h.service.Link(ctx, h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B"); err != nil {
		t.Fatal(err)
	}
	h.service = New(Options{Pool: h.service.options.Pool, Engine: h.engine, License: h.service.license,
		LinkFile: h.service.options.LinkFile, TestMode: true, Now: h.clock.Now, RequestTimeout: 3 * time.Second})
	arrived := make(chan struct{}, 1)
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches {
			select {
			case arrived <- struct{}{}:
			default:
			}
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
	case <-time.After(20 * time.Second):
		t.Fatal("el lote no llegó a la nube simulada")
	}
	started := time.Now()
	tx, err := h.pool.Begin(ctx)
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
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("el ciclo no terminó con el plazo de la petición")
	}
	if state := h.state(); state.PendingLive+state.PendingHistory != 1 || state.OutboxRows == 0 {
		t.Fatalf("el lote o el renglón de la venta se perdieron: %+v", state)
	}
}
