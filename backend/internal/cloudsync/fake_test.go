package cloudsync

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// fakeEngine es un motor simulado con las firmas de interfaces.md: arma lotes de verdad (contract.EncodeBatch) en una
// cola en memoria, con sus secuencias por flujo y época, y anota cada llamada. Sirve para probar el trabajo y las rutas
// mientras la Fase C termina el motor real.
type fakeEngine struct {
	mutex sync.Mutex
	state EngineState
	// queue son los lotes pendientes por flujo, en orden.
	queue map[string][]*Batch
	// liveToBuild son los lotes que armará el siguiente BuildLive; historyPages, las páginas de la carga inicial.
	liveToBuild  int
	historyPages int
	historyLeft  int
	// checkpointAfterLoad: el corte posterior a la carga inicial queda pendiente al cerrar la carga.
	checkpointAfterLoad bool
	// epochChanges hace que el siguiente CheckEpoch encuentre otra época.
	epochChange bool
	epochs      int
	nextID      int64
	legacy      []string
	calls       []string
	startups    []bool
	accepted    []string
}

func newFakeEngine(historyPages int) *fakeEngine {
	return &fakeEngine{queue: map[string][]*Batch{}, historyPages: historyPages}
}

func (engine *fakeEngine) note(call string) {
	engine.calls = append(engine.calls, call)
}

// Calls son las llamadas anotadas.
func (engine *fakeEngine) Calls() []string {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	return append([]string{}, engine.calls...)
}

func (engine *fakeEngine) count(call string) int {
	count := 0
	for _, made := range engine.Calls() {
		if made == call {
			count++
		}
	}
	return count
}

func (engine *fakeEngine) State(context.Context) (EngineState, error) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	state := engine.state
	state.PendingLive = len(engine.queue[contract.StreamLive])
	state.PendingHistory = len(engine.queue[contract.StreamHistory])
	return state, nil
}

func (engine *fakeEngine) startEpochLocked() {
	engine.epochs++
	engine.state.Epoch = fmt.Sprintf("epoca-%d", engine.epochs)
	engine.state.LiveNextSequence, engine.state.HistoryNextSequence = 1, 1
	engine.state.HistoryStarted, engine.state.HistoryComplete = true, false
	engine.state.HistorySent, engine.state.HistoryTotal = 0, int64(engine.historyPages)
	engine.queue = map[string][]*Batch{}
	engine.historyLeft = engine.historyPages
}

func (engine *fakeEngine) Link(_ context.Context, baseURL string, link LinkInfo, legacy []string) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("Link")
	engine.state.Linked, engine.state.CloudURL, engine.state.Link = true, baseURL, link
	engine.legacy = legacy
	engine.startEpochLocked()
	return nil
}

func (engine *fakeEngine) Unlink(context.Context) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("Unlink")
	engine.state = EngineState{Epoch: engine.state.Epoch}
	engine.queue = map[string][]*Batch{}
	return nil
}

func (engine *fakeEngine) SetLegacyComplete(_ context.Context, ids []string) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("SetLegacyComplete")
	engine.legacy = ids
	return nil
}

func (engine *fakeEngine) CheckEpoch(context.Context) (bool, error) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("CheckEpoch")
	if !engine.epochChange {
		return false, nil
	}
	engine.epochChange = false
	engine.startEpochLocked()
	return true, nil
}

func (engine *fakeEngine) NewEpoch(_ context.Context, reason string) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("NewEpoch:" + reason)
	engine.startEpochLocked()
	return nil
}

func (engine *fakeEngine) PurgeUnlinked(context.Context) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("PurgeUnlinked")
	return nil
}

// batchLocked arma un lote real con un registro por lote.
func (engine *fakeEngine) batchLocked(stream string, complete bool) *Batch {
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
		Records: []contract.Record{{Type: "registers", ID: fmt.Sprintf("00000000-0000-4000-8000-%012d", id), Version: 1,
			Data: json.RawMessage(fmt.Sprintf(`{"id":"00000000-0000-4000-8000-%012d","name":"Caja %d"}`, id, id))}},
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
	return &Batch{ID: id, Stream: stream, Sequence: batch.Sequence, BatchID: batch.BatchID, Epoch: batch.DataEpoch,
		Body: body, RecordCount: 1, Complete: complete}
}

func (engine *fakeEngine) BuildLive(_ context.Context, _ string, startup bool) (int, error) {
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
	if engine.checkpointAfterLoad {
		engine.checkpointAfterLoad = false
		engine.queue[contract.StreamLive] = append(engine.queue[contract.StreamLive], engine.batchLocked(contract.StreamLive, false))
		built++
	}
	return built, nil
}

func (engine *fakeEngine) BuildHistory(context.Context) (bool, error) {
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

func (engine *fakeEngine) Pending(_ context.Context, stream string) (*Batch, error) {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	if len(engine.queue[stream]) == 0 {
		return nil, nil
	}
	return engine.queue[stream][0], nil
}

func (engine *fakeEngine) Accepted(_ context.Context, batch *Batch) error {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	engine.note("Accepted")
	queue := engine.queue[batch.Stream]
	if len(queue) == 0 || queue[0].BatchID != batch.BatchID {
		return fmt.Errorf("Accepted de un lote que no es el pendiente más antiguo")
	}
	engine.queue[batch.Stream] = queue[1:]
	engine.accepted = append(engine.accepted, fmt.Sprintf("%s:%d", batch.Stream, batch.Sequence))
	if batch.Complete {
		engine.state.HistoryComplete = true
		engine.checkpointAfterLoad = true
	}
	return nil
}

func (engine *fakeEngine) Split(_ context.Context, batch *Batch) error {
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
	rest := []*Batch{}
	for _, pending := range queue[1:] {
		rest = append(rest, engine.batchLocked(batch.Stream, pending.Complete))
	}
	engine.queue[batch.Stream] = append([]*Batch{first, second}, rest...)
	return nil
}

func (engine *fakeEngine) pending(stream string) int {
	engine.mutex.Lock()
	defer engine.mutex.Unlock()
	return len(engine.queue[stream])
}

// memoryStore es el estado propio en memoria.
type memoryStore struct {
	mutex sync.Mutex
	state syncState
	saves int
}

func (store *memoryStore) Load(context.Context) (syncState, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return store.state, nil
}

func (store *memoryStore) Save(_ context.Context, state syncState) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.state = state
	store.saves++
	return nil
}

func (store *memoryStore) get() syncState {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return store.state
}

// memoryLocker simula el candado 7820148312: busy es otro servidor que lo tiene.
type memoryLocker struct {
	mutex sync.Mutex
	busy  bool
	taken int
}

func (locker *memoryLocker) TryLock(context.Context) (func(), bool, error) {
	locker.mutex.Lock()
	defer locker.mutex.Unlock()
	if locker.busy {
		return nil, false, nil
	}
	locker.busy = true
	locker.taken++
	return func() {
		locker.mutex.Lock()
		defer locker.mutex.Unlock()
		locker.busy = false
	}, true, nil
}

func (locker *memoryLocker) count() int {
	locker.mutex.Lock()
	defer locker.mutex.Unlock()
	return locker.taken
}

// harness reúne la nube simulada, la instalación de prueba con su gestor real, el motor simulado y el envío.
type harness struct {
	t        *testing.T
	cloud    *cloudtest.Server
	fixture  *licensingtest.Fixture
	manager  *licensing.Manager
	engine   *fakeEngine
	store    *memoryStore
	locker   *memoryLocker
	service  *Service
	clock    *licensingtest.Clock
	linkFile string
}

func newHarness(t *testing.T, historyPages int) *harness {
	t.Helper()
	clock := licensingtest.NewClock(time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC))
	fixture := licensingtest.New(t, clock)
	manager := fixture.Start()
	fixture.Accept(manager, licensingtest.Perpetual(1, 1, 0))
	h := &harness{
		t: t, cloud: cloudtest.New(t, cloudtest.Options{}), fixture: fixture, manager: manager,
		engine: newFakeEngine(historyPages), store: &memoryStore{}, locker: &memoryLocker{}, clock: clock,
		linkFile: filepath.Join(t.TempDir(), LinkFileName),
	}
	h.service = h.newService()
	return h
}

// newService es un envío nuevo sobre el mismo motor, estado y archivo (un arranque del servidor).
func (h *harness) newService() *Service {
	return New(Options{Engine: h.engine, License: h.manager, LinkFile: h.linkFile, AppVersion: "0.20.0", TestMode: true,
		Now: h.clock.Now, RequestTimeout: 5 * time.Second, store: h.store, locker: h.locker})
}

// link vincula con la clave de prueba contra la nube simulada.
func (h *harness) link() *LinkResult {
	h.t.Helper()
	result, err := h.service.Link(context.Background(), h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B")
	if err != nil {
		h.t.Fatalf("vincular: %v", err)
	}
	return result
}

func (h *harness) noFailures() {
	h.t.Helper()
	if failures := h.cloud.Failures(); len(failures) > 0 {
		h.t.Fatalf("la nube simulada rechazó firmas o formas: %v", failures)
	}
}

// sent son los lotes que llegaron a la nube como «flujo:secuencia».
func (h *harness) sent() []string {
	result := []string{}
	for _, batch := range h.cloud.Batches() {
		result = append(result, fmt.Sprintf("%s:%d", batch.Stream, batch.Sequence))
	}
	return result
}
