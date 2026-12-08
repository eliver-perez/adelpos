//go:build integration

package cloudsync

import (
	"context"
	"errors"
	"testing"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/engine"
)

// Etapa N1, correcciones de la revisión (hallazgo R1 del revisor 1), con el motor real y la nube simulada: el mismo par
// vuelve a su sucursal y la nube conserva su época y sus secuencias (data.epoch es la época de la base). La época nueva
// se decide en la misma transacción que empieza la de la vinculación (Engine.Link con data.epoch), así que no hay un
// momento con la época de la nube y las secuencias en 1:
//
//   - el caso del revisor (TestG1RelinkWindowWithoutNewEpoch): el primer paso de adoptLink (desvincular y Engine.Link
//     con la misma vinculación) y nada más, como si el programa se detuviera justo ahí; una venta y un ciclo salen sin
//     sequence_conflict;
//   - un fallo provocado dentro de la vinculación (el renglón del estado ocupado: lock_timeout de 5 s) no deja nada a
//     medias, y vincular otra vez funciona y sigue sin conflicto.
func TestRealEngineRelinkSamePairWithoutWindow(t *testing.T) {
	h := newRealHarness(t)
	ctx := context.Background()
	if _, err := h.service.Link(ctx, h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B"); err != nil {
		t.Fatal(err)
	}
	h.service.Cycle(ctx)
	h.sale()
	h.service.Cycle(ctx)
	before := h.state()
	if !before.HistoryComplete || before.LiveNextSequence < 2 || before.PendingLive != 0 {
		t.Fatalf("antes de volver a vincular: %+v", before)
	}
	noConflict := func(step string) {
		t.Helper()
		stored, err := h.service.store.Load(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if stored.LiveStoppedCode != "" || stored.HistoryStoppedCode != "" || stored.StoppedCode != "" {
			t.Fatalf("%s: el envío se detuvo: %+v", step, stored)
		}
		for _, batch := range h.received() {
			if batch.DataEpoch == before.Epoch {
				continue
			}
			if batch.DataEpoch == "" {
				t.Fatalf("%s: un lote sin época", step)
			}
		}
		h.checkReceived()
	}

	// El caso del revisor: solo el primer paso de adoptLink, con la misma vinculación y data.epoch de la nube.
	if err := h.engine.Unlink(ctx); err != nil {
		t.Fatal(err)
	}
	renewed, err := h.engine.Link(ctx, before.CloudURL, before.Link, []string{}, before.Epoch)
	if err != nil || !renewed {
		t.Fatalf("Engine.Link con la época de la nube: %v %v", renewed, err)
	}
	after := h.state()
	if after.Epoch == before.Epoch || after.EpochReason != engine.ReasonRelinkSameEpoch || after.LiveNextSequence != 1 ||
		after.HistoryNextSequence != 1 {
		t.Fatalf("la época de la vinculación: %+v", after)
	}
	h.sale()
	h.service.Cycle(ctx)
	if state := h.state(); !state.HistoryComplete || state.PendingLive != 0 || state.PendingHistory != 0 {
		t.Fatalf("después de volver a vincular: %+v", state)
	}
	noConflict("el caso del revisor")

	// Un fallo provocado dentro de la vinculación: la nube cierra la vinculación, el dueño vincula otra vez y el renglón
	// del estado está ocupado (lock_timeout). No queda nada a medias.
	h.cloud.Unlink(h.service.license.ServerID(), "by_owner")
	h.sale()
	h.service.Cycle(ctx)
	if stored, _ := h.service.store.Load(ctx); stored.StoppedCode != client.CodeInstallationUnlinked {
		t.Fatalf("la vinculación cerrada en la nube: %+v", stored)
	}
	middle := h.state()
	holder, err := h.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := holder.Exec(ctx, "SELECT 1 FROM app.cloud_state FOR UPDATE"); err != nil {
		t.Fatal(err)
	}
	_, err = h.service.Link(ctx, h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B")
	_ = holder.Rollback(ctx)
	var local *LocalSaveError
	if !errors.As(err, &local) {
		t.Fatalf("vincular con el estado ocupado: %v", err)
	}
	if state := h.state(); state.Epoch != middle.Epoch || state.Link.LinkID != middle.Link.LinkID ||
		state.LiveNextSequence != middle.LiveNextSequence || state.EpochReason != middle.EpochReason {
		t.Fatalf("el fallo dejó algo a medias: antes %+v, después %+v", middle, state)
	}
	// Vincular otra vez: la nube conserva la vinculación nueva y la época de la base (data.epoch); la época empieza con
	// otra semilla en la misma transacción.
	result, err := h.service.Link(ctx, h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B")
	if err != nil || !result.NewEpoch {
		t.Fatalf("vincular otra vez: %+v %v", result, err)
	}
	if result.Response.Data.Epoch == nil || *result.Response.Data.Epoch != middle.Epoch {
		t.Fatalf("la nube no conservaba la época de la base: %v", result.Response.Data.Epoch)
	}
	final := h.state()
	if final.Epoch == middle.Epoch || final.EpochReason != engine.ReasonRelinkSameEpoch {
		t.Fatalf("después de vincular otra vez: %+v", final)
	}
	h.sale()
	h.service.Cycle(ctx)
	if state := h.state(); !state.HistoryComplete || state.PendingLive != 0 || state.PendingHistory != 0 {
		t.Fatalf("después de vincular otra vez y enviar: %+v", state)
	}
	noConflict("después del fallo")
	epochs := map[string]bool{}
	for _, batch := range h.received() {
		if batch.Stream == contract.StreamLive {
			epochs[batch.DataEpoch] = true
		}
	}
	if !epochs[after.Epoch] || !epochs[final.Epoch] {
		t.Fatalf("no salieron lotes con las épocas nuevas: %v", epochs)
	}
}
