package cloudsync

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// Etapa N2 (N2-D3): el último corte de control que la nube comparó queda en el estado propio y en GET cloud/status
// («checkpoint»), con el motor simulado, la nube simulada y el estado en memoria (store_integration_test.go lo prueba
// contra PostgreSQL).

// lockedBuffer es la bitácora de la prueba (el cliente y el trabajo escriben en ella).
type lockedBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (output *lockedBuffer) Write(data []byte) (int, error) {
	output.mutex.Lock()
	defer output.mutex.Unlock()
	return output.buffer.Write(data)
}

func (output *lockedBuffer) String() string {
	output.mutex.Lock()
	defer output.mutex.Unlock()
	return output.buffer.String()
}

const (
	checkpointA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	checkpointB = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	checkpointC = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	checkpointD = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	checkpointE = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	checkpointF = "ffffffff-ffff-4fff-8fff-ffffffffffff"
)

// Un corte que no cuadró (mismatch) queda en el estado con su id, su hora y su época; uno no comparado no cambia nada;
// el mismo corte repetido conserva su hora. Dentro de la misma época un match **no** quita el mismatch (revisión N2,
// R-1) y un mismatch nuevo sí lo reemplaza (también dentro de un lote); lo que no cumple el contrato no se guarda. El
// mismatch sobrevive a un reinicio y a la época nueva por soporte hasta el primer resultado de esa época; un match
// reemplaza a un match; desconectar y vincular lo vacían. La línea cloud_batch_accepted lleva siempre quarantined y
// excluded_columns_dropped.
func TestCheckpointResultInTheState(t *testing.T) {
	ctx := context.Background()
	var output lockedBuffer
	h := newHarness(t, 0)
	newService := func() *Service {
		return New(Options{Engine: h.engine, License: h.manager, LinkFile: h.linkFile, AppVersion: "0.20.0", TestMode: true,
			Now: h.clock.Now, RequestTimeout: 5 * time.Second, store: h.store, locker: h.locker,
			Logger: slog.New(slog.NewJSONHandler(&output, nil))})
	}
	h.service = newService()
	h.link()
	h.engine.SetHistoryComplete(true)
	firstEpoch := h.engineEpoch()
	answer := func(list ...cloudtest.Checkpoint) {
		h.cloud.SetCheckpoints(func(*contract.Batch) []cloudtest.Checkpoint {
			return list
		})
	}
	// send envía un lote live con la respuesta fijada.
	send := func() {
		t.Helper()
		before := len(h.cloud.Batches())
		h.engine.SetLiveToBuild(1)
		h.service.Cycle(ctx)
		if len(h.cloud.Batches()) != before+1 || h.engine.PendingCount("live") != 0 {
			t.Fatalf("no salió el lote: %v", h.engine.Calls())
		}
	}
	expect := func(label, result, id string, at time.Time, epoch string) {
		t.Helper()
		stored := h.store.get()
		view, err := h.service.Status(ctx, false)
		if err != nil {
			t.Fatal(err)
		}
		if result == "" {
			if stored.CheckpointID != "" || stored.CheckpointResult != "" || stored.CheckpointAt != nil ||
				stored.CheckpointEpoch != "" || view.Checkpoint != nil {
				t.Fatalf("%s: se esperaba sin corte: %+v %+v", label, stored, view.Checkpoint)
			}
			return
		}
		if stored.CheckpointResult != result || stored.CheckpointID != id || stored.CheckpointAt == nil ||
			!stored.CheckpointAt.Equal(at) || stored.CheckpointEpoch != epoch {
			t.Fatalf("%s: estado %q %q %v %q", label, stored.CheckpointResult, stored.CheckpointID, stored.CheckpointAt,
				stored.CheckpointEpoch)
		}
		if view.Checkpoint == nil || view.Checkpoint.Result != result || view.Checkpoint.ID != id ||
			view.Checkpoint.At != contract.FormatInstant(at) {
			t.Fatalf("%s: cloud/status %+v", label, view.Checkpoint)
		}
	}

	// Vinculada, todavía sin ningún corte comparado; un lote sin cortes no cambia nada.
	expect("sin cortes", "", "", time.Time{}, "")
	send()
	expect("un lote sin cortes", "", "", time.Time{}, "")

	// Un corte que no cuadró.
	mismatchAt := h.clock.Now()
	answer(cloudtest.Checkpoint{ID: checkpointA, Result: CheckpointMismatch})
	send()
	expect("mismatch", CheckpointMismatch, checkpointA, mismatchAt, firstEpoch)
	if !strings.Contains(output.String(), `"msg":"cloud_checkpoint_mismatch"`) {
		t.Fatal("el mismatch no quedó en la bitácora")
	}

	// Uno que no se comparó no cambia nada; el mismo corte repetido (un lote duplicado) conserva su hora.
	h.clock.Advance(time.Minute)
	answer(cloudtest.Checkpoint{ID: checkpointB, Result: "not_compared"})
	send()
	expect("not_compared", CheckpointMismatch, checkpointA, mismatchAt, firstEpoch)
	h.clock.Advance(time.Minute)
	answer(cloudtest.Checkpoint{ID: checkpointA, Result: CheckpointMismatch})
	send()
	expect("el mismo corte otra vez", CheckpointMismatch, checkpointA, mismatchAt, firstEpoch)

	// Un match de la misma época no quita el mismatch (R-1): queda en la bitácora.
	h.clock.Advance(time.Minute)
	answer(cloudtest.Checkpoint{ID: checkpointC, Result: CheckpointMatch})
	send()
	expect("match de la misma época", CheckpointMismatch, checkpointA, mismatchAt, firstEpoch)
	if !strings.Contains(output.String(), `"msg":"cloud_checkpoint_mismatch_kept"`) {
		t.Fatal("el match que no quitó el mismatch no quedó en la bitácora")
	}

	// Un mismatch nuevo sí reemplaza al anterior; dentro de un lote, un match y después un mismatch dejan el mismatch, y
	// un mismatch y después un match, también.
	h.clock.Advance(time.Minute)
	mismatchAt = h.clock.Now()
	answer(cloudtest.Checkpoint{ID: checkpointD, Result: CheckpointMismatch})
	send()
	expect("otro mismatch", CheckpointMismatch, checkpointD, mismatchAt, firstEpoch)
	h.clock.Advance(time.Minute)
	mismatchAt = h.clock.Now()
	answer(cloudtest.Checkpoint{ID: checkpointC, Result: CheckpointMatch},
		cloudtest.Checkpoint{ID: checkpointE, Result: CheckpointMismatch},
		cloudtest.Checkpoint{ID: checkpointF, Result: CheckpointMatch})
	send()
	expect("match, mismatch y match en un lote", CheckpointMismatch, checkpointE, mismatchAt, firstEpoch)

	// Lo que no cumple el contrato no se guarda: un id que no es un UUID en minúsculas, un resultado desconocido.
	h.clock.Advance(time.Minute)
	answer(cloudtest.Checkpoint{ID: "no-es-uuid", Result: CheckpointMismatch},
		cloudtest.Checkpoint{ID: strings.ToUpper(checkpointA), Result: CheckpointMismatch},
		cloudtest.Checkpoint{ID: checkpointB, Result: "otro"})
	send()
	expect("fuera del contrato", CheckpointMismatch, checkpointE, mismatchAt, firstEpoch)
	if log := output.String(); !strings.Contains(log, "cloud_checkpoint_id_invalid") || !strings.Contains(log, "cloud_checkpoint_result_unknown") {
		t.Fatal("lo que no cumple el contrato no quedó en la bitácora")
	}

	// La línea de cada lote aceptado lleva siempre la cuarentena y las columnas descartadas, también en cero.
	accepted := 0
	for _, line := range strings.Split(output.String(), "\n") {
		if !strings.Contains(line, `"msg":"cloud_batch_accepted"`) {
			continue
		}
		accepted++
		if !strings.Contains(line, `"quarantined":0`) || !strings.Contains(line, `"excluded_columns_dropped":0`) {
			t.Fatalf("cloud_batch_accepted sin cuarentena o columnas descartadas: %s", line)
		}
	}
	if accepted != len(h.cloud.Batches()) {
		t.Fatalf("líneas cloud_batch_accepted: %d de %d lotes", accepted, len(h.cloud.Batches()))
	}

	// El mismatch sobrevive a un reinicio del servidor y a la época nueva por soporte, hasta el primer resultado de esa
	// época: un match de la época nueva lo quita.
	h.cloud.SetCheckpoints(nil)
	h.service = newService()
	expect("después de reiniciar", CheckpointMismatch, checkpointE, mismatchAt, firstEpoch)
	if _, err := h.service.NewEpoch(ctx); err != nil {
		t.Fatal(err)
	}
	h.engine.SetHistoryComplete(true)
	secondEpoch := h.engineEpoch()
	if secondEpoch == firstEpoch {
		t.Fatal("la época no cambió")
	}
	expect("con la época nueva, sin resultados", CheckpointMismatch, checkpointE, mismatchAt, firstEpoch)
	h.clock.Advance(time.Minute)
	matchAt := h.clock.Now()
	answer(cloudtest.Checkpoint{ID: checkpointF, Result: CheckpointMatch})
	send()
	expect("match de la época nueva", CheckpointMatch, checkpointF, matchAt, secondEpoch)
	// Un match reemplaza a un match.
	h.clock.Advance(time.Minute)
	matchAt = h.clock.Now()
	answer(cloudtest.Checkpoint{ID: checkpointC, Result: CheckpointMatch})
	send()
	expect("otro match", CheckpointMatch, checkpointC, matchAt, secondEpoch)

	// Desconectar lo vacía; vincular otra vez empieza sin corte.
	if _, err := h.service.Unlink(ctx, false); err != nil {
		t.Fatal(err)
	}
	if stored := h.store.get(); stored.CheckpointResult != "" || stored.CheckpointID != "" || stored.CheckpointAt != nil ||
		stored.CheckpointEpoch != "" {
		t.Fatalf("después de desconectar: %+v", stored)
	}
	h.link()
	expect("vinculada otra vez", "", "", time.Time{}, "")
	h.noFailures()
}

// engineEpoch es la época vigente del motor simulado.
func (h *harness) engineEpoch() string {
	h.t.Helper()
	state, err := h.engine.State(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	return state.Epoch
}

// Revisión N2, R-1 (el caso del revisor): el corte del historial anterior viaja al final del último lote history y el
// posterior a la carga, por live en el mismo ciclo, sin las tablas legacy_*. Si el primero no cuadra y el segundo sí, el
// estado se queda con el mismatch. La época nueva por soporte lo conserva hasta su primer resultado, y los cortes de
// esa época (que cuadran) lo quitan.
func TestLegacyMismatchKeptOverPostLoadMatch(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, 1)
	h.link()
	historyResult, liveResult := CheckpointMismatch, CheckpointMatch
	historyID, liveID := checkpointA, checkpointB
	h.cloud.SetCheckpoints(func(batch *contract.Batch) []cloudtest.Checkpoint {
		switch {
		case batch.Stream == contract.StreamHistory && batch.History != nil && batch.History.Complete:
			return []cloudtest.Checkpoint{{ID: historyID, Result: historyResult}}
		case batch.Stream == contract.StreamLive:
			return []cloudtest.Checkpoint{{ID: liveID, Result: liveResult}}
		}
		return nil
	})
	h.service.Cycle(ctx)
	if sent := h.sent(); len(sent) != 2 || sent[0] != "history:1" || sent[1] != "live:1" {
		t.Fatalf("lotes del ciclo: %v", sent)
	}
	firstEpoch := h.engineEpoch()
	stored := h.store.get()
	view, err := h.service.Status(ctx, false)
	if err != nil || stored.CheckpointResult != CheckpointMismatch || stored.CheckpointID != checkpointA ||
		stored.CheckpointEpoch != firstEpoch || view.Checkpoint == nil || view.Checkpoint.Result != CheckpointMismatch ||
		view.Checkpoint.ID != checkpointA {
		t.Fatalf("el mismatch del historial anterior se perdió: %+v %+v %v", stored, view.Checkpoint, err)
	}

	// Soporte pide la época nueva: el mismatch sigue hasta el primer resultado de esa época; sus dos cortes cuadran.
	if _, err := h.service.NewEpoch(ctx); err != nil {
		t.Fatal(err)
	}
	if stored := h.store.get(); stored.CheckpointResult != CheckpointMismatch {
		t.Fatalf("la época nueva quitó el mismatch antes de un resultado: %+v", stored)
	}
	historyResult, historyID, liveID = CheckpointMatch, checkpointC, checkpointD
	h.service.Cycle(ctx)
	sent := h.sent()
	if len(sent) != 4 || sent[2] != "history:1" || sent[3] != "live:1" {
		t.Fatalf("lotes de la época nueva: %v", sent)
	}
	secondEpoch := h.engineEpoch()
	if stored := h.store.get(); stored.CheckpointResult != CheckpointMatch || stored.CheckpointID != checkpointD ||
		stored.CheckpointEpoch != secondEpoch || secondEpoch == firstEpoch {
		t.Fatalf("los cortes de la época nueva no quitaron el mismatch: %+v", stored)
	}
	h.noFailures()
}

// checkpointStore es el estado en memoria que rechaza los guardados que diga fail (por su número, desde 1), como un
// lock_timeout de la fila de cloud_state mientras la importación del historial la tiene, y anota cuántos lotes había
// confirmado el motor en cada guardado.
type checkpointStore struct {
	inner    *memoryStore
	engine   interface{ Count(string) int }
	fail     map[int]bool
	saves    int
	accepted []int
}

func (store *checkpointStore) Load(ctx context.Context) (syncState, error) {
	return store.inner.Load(ctx)
}

func (store *checkpointStore) LoadAutoCheck(ctx context.Context) (autoCheckState, error) {
	return store.inner.LoadAutoCheck(ctx)
}

func (store *checkpointStore) SaveAutoCheck(ctx context.Context, state autoCheckState) error {
	return store.inner.SaveAutoCheck(ctx, state)
}

func (store *checkpointStore) Save(ctx context.Context, state syncState) error {
	store.saves++
	store.accepted = append(store.accepted, store.engine.Count("Accepted"))
	if store.fail[store.saves] {
		return errors.New("canceling statement due to lock timeout")
	}
	return store.inner.Save(ctx, state)
}

// Revisión N2, R-2: cuando el corte cambia, el estado se guarda enseguida, antes de sacar el lote de la cola. Si falla
// el guardado del final del ciclo (o el proceso termina antes), el mismatch ya está guardado; si falla el guardado
// inmediato, el del final del ciclo lo guarda.
func TestCheckpointSavedRightAway(t *testing.T) {
	for _, test := range []struct {
		name string
		fail map[int]bool
	}{
		{"falla el guardado del final del ciclo", map[int]bool{2: true}},
		{"falla el guardado inmediato", map[int]bool{1: true}},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newHarness(t, 0)
			h.link()
			h.engine.SetHistoryComplete(true)
			store := &checkpointStore{inner: h.store, engine: h.engine, fail: test.fail}
			newService := func() *Service {
				return New(Options{Engine: h.engine, License: h.manager, LinkFile: h.linkFile, AppVersion: "0.20.0",
					TestMode: true, Now: h.clock.Now, RequestTimeout: 5 * time.Second, store: store, locker: h.locker})
			}
			service := newService()
			h.cloud.SetCheckpoints(func(*contract.Batch) []cloudtest.Checkpoint {
				return []cloudtest.Checkpoint{{ID: checkpointA, Result: CheckpointMismatch}}
			})
			acceptedBefore := h.engine.Count("Accepted")
			h.engine.SetLiveToBuild(1)
			service.Cycle(context.Background())
			if h.engine.PendingCount("live") != 0 || store.saves != 2 {
				t.Fatalf("lotes %v, guardados %d", h.sent(), store.saves)
			}
			// El guardado inmediato fue antes de sacar el lote de la cola.
			if store.accepted[0] != acceptedBefore || store.accepted[1] != acceptedBefore+1 {
				t.Fatalf("lotes confirmados en cada guardado: %v (antes %d)", store.accepted, acceptedBefore)
			}
			// Lo que quedó guardado (lo que leería un servidor que vuelve a arrancar después de una caída).
			if stored := h.store.get(); stored.CheckpointResult != CheckpointMismatch || stored.CheckpointID != checkpointA {
				t.Fatalf("el mismatch de un lote ya aceptado se perdió: %+v", stored)
			}
			h.cloud.SetCheckpoints(nil)
			h.engine.SetLiveToBuild(1)
			newService().Cycle(context.Background())
			if stored := h.store.get(); stored.CheckpointResult != CheckpointMismatch || stored.CheckpointID != checkpointA {
				t.Fatalf("después de otro ciclo: %+v", stored)
			}
		})
	}
}

// Vincular empieza sin corte aunque el estado tuviera uno (por ejemplo, el de una vinculación que la nube ya cerró).
func TestLinkClearsTheCheckpoint(t *testing.T) {
	h := newHarness(t, 0)
	at := h.clock.Now()
	h.store.state = syncState{CheckpointID: checkpointA, CheckpointResult: CheckpointMismatch, CheckpointAt: &at,
		CheckpointEpoch: "epoca-anterior"}
	h.link()
	if stored := h.store.get(); stored.CheckpointResult != "" || stored.CheckpointID != "" || stored.CheckpointAt != nil ||
		stored.CheckpointEpoch != "" {
		t.Fatalf("después de vincular: %+v", stored)
	}
	if view, err := h.service.Status(context.Background(), false); err != nil || view.Checkpoint != nil {
		t.Fatalf("cloud/status después de vincular: %+v %v", view.Checkpoint, err)
	}
}
