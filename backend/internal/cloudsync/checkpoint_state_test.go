package cloudsync

import (
	"bytes"
	"context"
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
)

// Un corte que no cuadró (mismatch) queda en el estado con su id y su hora; uno no comparado no cambia nada; el mismo
// corte repetido conserva su hora; un match posterior lo reemplaza (también dentro del mismo lote, el último de la
// lista); un id o un resultado que no cumplen el contrato no se guardan. Sobrevive a un reinicio y a la época nueva por
// soporte; desconectar y vincular lo vacían. La línea cloud_batch_accepted lleva siempre quarantined y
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
	expect := func(label, result, id string, at time.Time) {
		t.Helper()
		stored := h.store.get()
		view, err := h.service.Status(ctx, false)
		if err != nil {
			t.Fatal(err)
		}
		if result == "" {
			if stored.CheckpointID != "" || stored.CheckpointResult != "" || stored.CheckpointAt != nil || view.Checkpoint != nil {
				t.Fatalf("%s: se esperaba sin corte: %+v %+v", label, stored, view.Checkpoint)
			}
			return
		}
		if stored.CheckpointResult != result || stored.CheckpointID != id || stored.CheckpointAt == nil || !stored.CheckpointAt.Equal(at) {
			t.Fatalf("%s: estado %q %q %v", label, stored.CheckpointResult, stored.CheckpointID, stored.CheckpointAt)
		}
		if view.Checkpoint == nil || view.Checkpoint.Result != result || view.Checkpoint.ID != id ||
			view.Checkpoint.At != contract.FormatInstant(at) {
			t.Fatalf("%s: cloud/status %+v", label, view.Checkpoint)
		}
	}

	// Vinculada, todavía sin ningún corte comparado; un lote sin cortes no cambia nada.
	expect("sin cortes", "", "", time.Time{})
	send()
	expect("un lote sin cortes", "", "", time.Time{})

	// Un corte que no cuadró.
	mismatchAt := h.clock.Now()
	answer(cloudtest.Checkpoint{ID: checkpointA, Result: CheckpointMismatch})
	send()
	expect("mismatch", CheckpointMismatch, checkpointA, mismatchAt)
	if !strings.Contains(output.String(), `"msg":"cloud_checkpoint_mismatch"`) {
		t.Fatal("el mismatch no quedó en la bitácora")
	}

	// Uno que no se comparó no cambia nada; el mismo corte repetido (un lote duplicado) conserva su hora.
	h.clock.Advance(time.Minute)
	answer(cloudtest.Checkpoint{ID: checkpointB, Result: "not_compared"})
	send()
	expect("not_compared", CheckpointMismatch, checkpointA, mismatchAt)
	h.clock.Advance(time.Minute)
	answer(cloudtest.Checkpoint{ID: checkpointA, Result: CheckpointMismatch})
	send()
	expect("el mismo corte otra vez", CheckpointMismatch, checkpointA, mismatchAt)

	// Un match posterior reemplaza al mismatch.
	h.clock.Advance(time.Minute)
	matchAt := h.clock.Now()
	answer(cloudtest.Checkpoint{ID: checkpointC, Result: CheckpointMatch})
	send()
	expect("match", CheckpointMatch, checkpointC, matchAt)

	// Dentro de un lote, el último de la lista: un mismatch y después un match dejan el match (el mismatch queda en la
	// bitácora); un match y después un mismatch, el mismatch.
	h.clock.Advance(time.Minute)
	bothAt := h.clock.Now()
	answer(cloudtest.Checkpoint{ID: checkpointD, Result: CheckpointMismatch},
		cloudtest.Checkpoint{ID: checkpointE, Result: CheckpointMatch})
	send()
	expect("mismatch y match en un lote", CheckpointMatch, checkpointE, bothAt)
	if !strings.Contains(output.String(), checkpointD) {
		t.Fatal("el mismatch del mismo lote no quedó en la bitácora")
	}
	answer(cloudtest.Checkpoint{ID: checkpointC, Result: CheckpointMatch},
		cloudtest.Checkpoint{ID: checkpointD, Result: CheckpointMismatch})
	send()
	expect("match y mismatch en un lote", CheckpointMismatch, checkpointD, bothAt)
	h.clock.Advance(time.Minute)
	matchAt = h.clock.Now()
	answer(cloudtest.Checkpoint{ID: checkpointE, Result: CheckpointMatch})
	send()
	expect("match otra vez", CheckpointMatch, checkpointE, matchAt)

	// Lo que no cumple el contrato no se guarda: un id que no es un UUID en minúsculas, un resultado desconocido.
	h.clock.Advance(time.Minute)
	answer(cloudtest.Checkpoint{ID: "no-es-uuid", Result: CheckpointMismatch},
		cloudtest.Checkpoint{ID: strings.ToUpper(checkpointA), Result: CheckpointMismatch},
		cloudtest.Checkpoint{ID: checkpointB, Result: "otro"})
	send()
	expect("fuera del contrato", CheckpointMatch, checkpointE, matchAt)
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

	// Un mismatch sobrevive a un reinicio del servidor y a la época nueva por soporte.
	h.clock.Advance(time.Minute)
	mismatchAt = h.clock.Now()
	answer(cloudtest.Checkpoint{ID: checkpointA, Result: CheckpointMismatch})
	send()
	h.cloud.SetCheckpoints(nil)
	h.service = newService()
	expect("después de reiniciar", CheckpointMismatch, checkpointA, mismatchAt)
	if _, err := h.service.NewEpoch(ctx); err != nil {
		t.Fatal(err)
	}
	h.engine.SetHistoryComplete(true)
	expect("con la época nueva", CheckpointMismatch, checkpointA, mismatchAt)

	// Desconectar lo vacía; vincular otra vez empieza sin corte.
	if _, err := h.service.Unlink(ctx, false); err != nil {
		t.Fatal(err)
	}
	if stored := h.store.get(); stored.CheckpointResult != "" || stored.CheckpointID != "" || stored.CheckpointAt != nil {
		t.Fatalf("después de desconectar: %+v", stored)
	}
	h.link()
	expect("vinculada otra vez", "", "", time.Time{})
	h.noFailures()
}

// Vincular empieza sin corte aunque el estado tuviera uno (por ejemplo, el de una vinculación que la nube ya cerró).
func TestLinkClearsTheCheckpoint(t *testing.T) {
	h := newHarness(t, 0)
	at := h.clock.Now()
	h.store.state = syncState{CheckpointID: checkpointA, CheckpointResult: CheckpointMismatch, CheckpointAt: &at}
	h.link()
	if stored := h.store.get(); stored.CheckpointResult != "" || stored.CheckpointID != "" || stored.CheckpointAt != nil {
		t.Fatalf("después de vincular: %+v", stored)
	}
	if view, err := h.service.Status(context.Background(), false); err != nil || view.Checkpoint != nil {
		t.Fatalf("cloud/status después de vincular: %+v %v", view.Checkpoint, err)
	}
}
