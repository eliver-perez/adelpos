// Package cloudsynctest es el motor simulado del envío a ADEL POS Cloud para las pruebas automáticas (etapa N1, Fase E):
// cumple engineapi.Engine con una cola en memoria y lotes de verdad, para probar el trabajo de envío y las rutas cloud/*
// mientras la Fase C termina el motor real. Solo lo importan archivos de prueba: fuera de una prueba (testing.Testing)
// no arma nada.
package cloudsynctest

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/engineapi"
)

// Engine es un motor simulado con las firmas de engineapi.Engine: arma lotes de verdad (contract.EncodeBatch) en una
// cola en memoria, con sus secuencias por flujo y época, y anota cada llamada. Sirve para probar el trabajo y las rutas
// mientras la Fase C termina el motor real. Las pruebas lo preparan con sus métodos Set… y lo revisan con Count,
// Calls, PendingCount, Startups y Legacy.
type Engine struct {
	mutex sync.Mutex
	state engineapi.State
	// queue son los lotes pendientes por flujo, en orden.
	queue map[string][]*engineapi.Batch
	// liveToBuild son los lotes que armará el siguiente BuildLive; historyPages, las páginas de la carga inicial.
	liveToBuild  int
	historyPages int
	historyLeft  int
	// checkpointAfterLoad: el corte posterior a la carga inicial queda pendiente al cerrar la carga.
	checkpointAfterLoad bool
	// single arma lotes de un solo registro.
	single bool
	// epochChanges hace que el siguiente CheckEpoch encuentre otra época.
	epochChange bool
	epochs      int
	nextID      int64
	legacy      []string
	calls       []string
	startups    []bool
	accepted    []string
	// failLink es el error que devuelve Link (nil: ninguno).
	failLink error
	// liveParts son las partes que todavía armará BuildLive después de la siguiente (un recorrido por partes), de
	// livePartBatches lotes cada una: mientras queden, State dice LiveBacklog.
	liveParts       int
	livePartBatches int
}

// NewEngine es un motor sin vincular con una carga inicial de historyPages páginas por época.
func NewEngine(historyPages int) *Engine {
	if !testing.Testing() {
		panic("cloudsynctest solo se usa en las pruebas")
	}
	return &Engine{queue: map[string][]*engineapi.Batch{}, historyPages: historyPages}
}

func (engine *Engine) note(call string) {
	engine.calls = append(engine.calls, call)
}

// Calls son las llamadas anotadas.
func (engine *Engine) Calls() []string {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	return append([]string{}, engine.calls...)
}

// Count cuenta las llamadas a un método (o «NewEpoch:<motivo>»).
func (engine *Engine) Count(call string) int {
	count := 0
	for _, made := range engine.Calls() {
		if made == call {
			count++
		}
	}
	return count
}

func (engine *Engine) State(context.Context) (engineapi.State, error) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	state := engine.state
	state.PendingLive = len(engine.queue[contract.StreamLive])
	state.PendingHistory = len(engine.queue[contract.StreamHistory])
	state.LiveBacklog = engine.liveParts > 0
	return state, nil
}

// startEpochLocked empieza una época con su motivo (State.EpochReason), como el motor real.
func (engine *Engine) startEpochLocked(reason string) {
	engine.epochs++
	engine.state.Epoch = fmt.Sprintf("epoca-%d", engine.epochs)
	engine.state.EpochReason = reason
	engine.state.LiveNextSequence, engine.state.HistoryNextSequence = 1, 1
	engine.state.HistoryStarted, engine.state.HistoryComplete = true, false
	engine.state.HistorySent, engine.state.HistoryTotal = 0, int64(engine.historyPages)
	engine.queue = map[string][]*engineapi.Batch{}
	engine.historyLeft = engine.historyPages
}

func (engine *Engine) Link(_ context.Context, baseURL string, link engineapi.LinkInfo, legacy []string,
	cloudEpoch string) (bool, error) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("Link")
	if engine.failLink != nil {
		return false, engine.failLink
	}
	engine.state.Linked, engine.state.CloudURL, engine.state.Link = true, baseURL, link
	// Como el real: una vinculación nueva empieza sin «Última sincronización».
	engine.state.LastAcceptedAt = time.Time{}
	engine.legacy = legacy
	engine.startEpochLocked("link")
	if cloudEpoch != "" && engine.state.Epoch == cloudEpoch {
		// Como el real: la nube ya tiene esta época de este par; la de la vinculación empieza con otra semilla en la misma
		// operación (contrato 5.7).
		engine.startEpochLocked("relink_same_epoch")
		return true, nil
	}
	return false, nil
}

// SetLinkError hace que Link falle sin cambiar nada (nil: vuelve a funcionar).
func (engine *Engine) SetLinkError(err error) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.failLink = err
}

func (engine *Engine) Unlink(context.Context) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("Unlink")
	engine.state = engineapi.State{Epoch: engine.state.Epoch}
	engine.queue = map[string][]*engineapi.Batch{}
	return nil
}

func (engine *Engine) SetLegacyComplete(_ context.Context, ids []string) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("SetLegacyComplete")
	engine.legacy = ids
	return nil
}

func (engine *Engine) CheckEpoch(context.Context) (bool, error) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("CheckEpoch")
	if !engine.epochChange {
		return false, nil
	}
	engine.epochChange = false
	engine.startEpochLocked("epoch_changed")
	return true, nil
}

func (engine *Engine) NewEpoch(_ context.Context, reason string) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("NewEpoch:" + reason)
	engine.startEpochLocked(reason)
	return nil
}

func (engine *Engine) PurgeUnlinked(context.Context) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("PurgeUnlinked")
	return nil
}

// batchLocked arma un lote real con un registro por lote.
func (engine *Engine) batchLocked(stream string, complete bool) *engineapi.Batch {
	sequence := &engine.state.LiveNextSequence
	if stream == contract.StreamHistory {
		sequence = &engine.state.HistoryNextSequence
	}
	engine.nextID++
	id := engine.nextID
	batch := contract.Batch{
		BatchID:   fmt.Sprintf("00000000-0000-4000-8000-%012d", id),
		DataEpoch: engine.state.Epoch, Stream: stream, Sequence: *sequence,
		CreatedAt: time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC), AppVersion: "0.20.0", POSSchemaVersion: 33,
		Records: []contract.Record{
			{Type: "registers", ID: fmt.Sprintf("00000000-0000-4000-8000-%012d", id), Version: 1,
				Data: json.RawMessage(fmt.Sprintf(`{"id":"00000000-0000-4000-8000-%012d","name":"Caja %d"}`, id, id))},
			{Type: "registers", ID: fmt.Sprintf("00000000-0000-4000-9000-%012d", id), Version: 1,
				Data: json.RawMessage(fmt.Sprintf(`{"id":"00000000-0000-4000-9000-%012d","name":"Caja B %d"}`, id, id))},
		},
	}
	if engine.single {
		batch.Records = batch.Records[:1]
	}
	if stream == contract.StreamHistory {
		engine.state.HistorySent++
		batch.History = &contract.History{TotalRecords: engine.state.HistoryTotal, SentRecords: engine.state.HistorySent,
			Complete: complete}
	}
	body, err := contract.EncodeBatch(batch)
	if err != nil {
		panic(err)
	}
	*sequence++
	return &engineapi.Batch{ID: id, Stream: stream, Sequence: batch.Sequence, BatchID: batch.BatchID, Epoch: batch.DataEpoch,
		Body: body, RecordCount: len(batch.Records), Complete: complete}
}

func (engine *Engine) BuildLive(_ context.Context, _ string, startup bool) (int, error) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("BuildLive")
	engine.startups = append(engine.startups, startup)
	if len(engine.queue[contract.StreamLive]) > 0 {
		return 0, nil
	}
	built := 0
	for ; engine.liveToBuild > 0; engine.liveToBuild-- {
		engine.queue[contract.StreamLive] = append(engine.queue[contract.StreamLive], engine.batchLocked(contract.StreamLive, false))
		built++
	}
	if built == 0 && engine.liveParts > 0 {
		// La parte siguiente de un recorrido: lotes como los de la primera.
		engine.liveParts--
		for range engine.livePartBatches {
			engine.queue[contract.StreamLive] = append(engine.queue[contract.StreamLive], engine.batchLocked(contract.StreamLive, false))
			built++
		}
	}
	if engine.checkpointAfterLoad {
		engine.checkpointAfterLoad = false
		engine.queue[contract.StreamLive] = append(engine.queue[contract.StreamLive], engine.batchLocked(contract.StreamLive, false))
		built++
	}
	return built, nil
}

func (engine *Engine) BuildHistory(context.Context) (bool, error) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("BuildHistory")
	if len(engine.queue[contract.StreamHistory]) > 0 || engine.historyLeft == 0 || engine.state.HistoryComplete {
		return false, nil
	}
	engine.historyLeft--
	engine.queue[contract.StreamHistory] = append(engine.queue[contract.StreamHistory],
		engine.batchLocked(contract.StreamHistory, engine.historyLeft == 0))
	return true, nil
}

func (engine *Engine) Pending(_ context.Context, stream string) (*engineapi.Batch, error) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	if len(engine.queue[stream]) == 0 {
		return nil, nil
	}
	return engine.queue[stream][0], nil
}

func (engine *Engine) Accepted(_ context.Context, batch *engineapi.Batch) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("Accepted")
	queue := engine.queue[batch.Stream]
	if len(queue) == 0 || queue[0].BatchID != batch.BatchID {
		return fmt.Errorf("Accepted de un lote que no es el pendiente más antiguo")
	}
	engine.queue[batch.Stream] = queue[1:]
	engine.accepted = append(engine.accepted, fmt.Sprintf("%s:%d", batch.Stream, batch.Sequence))
	// Como el real: el 200 de un lote es la «Última sincronización» (last_accepted_at).
	engine.state.LastAcceptedAt = time.Now().UTC()
	if batch.Complete {
		engine.state.HistoryComplete = true
		engine.checkpointAfterLoad = true
	}
	return nil
}

func (engine *Engine) Split(_ context.Context, batch *engineapi.Batch) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("Split")
	queue := engine.queue[batch.Stream]
	if len(queue) == 0 || queue[0].BatchID != batch.BatchID {
		return fmt.Errorf("Split de un lote que no es el pendiente más antiguo")
	}
	// Dos lotes nuevos (otro batch_id cada uno) con esa secuencia y la siguiente; los demás se recorren uno.
	sequence := &engine.state.LiveNextSequence
	if batch.Stream == contract.StreamHistory {
		sequence = &engine.state.HistoryNextSequence
	}
	*sequence = batch.Sequence
	first := engine.batchLocked(batch.Stream, false)
	second := engine.batchLocked(batch.Stream, batch.Complete)
	rest := []*engineapi.Batch{}
	for _, pending := range queue[1:] {
		rest = append(rest, engine.batchLocked(batch.Stream, pending.Complete))
	}
	engine.queue[batch.Stream] = append([]*engineapi.Batch{first, second}, rest...)
	return nil
}

// PendingCount son los lotes pendientes de un flujo.
func (engine *Engine) PendingCount(stream string) int {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	return len(engine.queue[stream])
}

// SetLiveToBuild fija los lotes que armará el siguiente BuildLive.
func (engine *Engine) SetLiveToBuild(count int) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.liveToBuild = count
}

// SetLiveParts simula una diferencia grande que el motor recorre por partes: el siguiente BuildLive arma batches lotes
// y quedan parts partes más, de batches lotes cada una, mientras State dice LiveBacklog.
func (engine *Engine) SetLiveParts(parts, batches int) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.liveToBuild = batches
	engine.liveParts = parts
	engine.livePartBatches = batches
}

// SetHistoryComplete marca la carga inicial como cerrada (o abierta).
func (engine *Engine) SetHistoryComplete(complete bool) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.state.HistoryComplete = complete
}

// SetLiveNextSequence fija la siguiente secuencia de live.
func (engine *Engine) SetLiveNextSequence(sequence int64) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.state.LiveNextSequence = sequence
}

// SetOldestTransaction fija el inicio de la transacción abierta más vieja.
func (engine *Engine) SetOldestTransaction(instant time.Time) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.state.OldestTransactionAt = instant
}

// Restore simula restaurar un respaldo anterior a la vinculación: el motor queda sin vincular.
func (engine *Engine) Restore() {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.state = engineapi.State{}
	engine.queue = map[string][]*engineapi.Batch{}
}

// ReuseEpoch hace que la siguiente época sea la misma que la vigente (el mismo par vuelve a su sucursal y la nube conserva
// la época de la base).
func (engine *Engine) ReuseEpoch() {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.epochs--
}

// Startups son los valores de startup de cada BuildLive.
func (engine *Engine) Startups() []bool {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	return append([]bool{}, engine.startups...)
}

// Legacy es lo último que recibió SetLegacyComplete o Link.
func (engine *Engine) Legacy() []string {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	return append([]string{}, engine.legacy...)
}

// SetSingleRecordBatches arma los lotes siguientes con un solo registro (uno que no se puede dividir).
func (engine *Engine) SetSingleRecordBatches(single bool) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.single = single
}
