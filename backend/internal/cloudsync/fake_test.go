package cloudsync

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/cloudsynctest"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// memoryStore es el estado propio en memoria.
type memoryStore struct {
	mutex sync.Mutex
	state syncState
	saves int
	// auto es lo de la consulta de fondo (la sección «Fase B» de la 0035), que Save no toca.
	auto      autoCheckState
	autoSaves int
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

func (store *memoryStore) LoadAutoCheck(context.Context) (autoCheckState, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return store.auto, nil
}

func (store *memoryStore) SaveAutoCheck(_ context.Context, state autoCheckState) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.auto = state
	store.autoSaves++
	return nil
}

func (store *memoryStore) getAuto() (autoCheckState, int) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return store.auto, store.autoSaves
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
	engine   *cloudsynctest.Engine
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
		engine: cloudsynctest.NewEngine(historyPages), store: &memoryStore{}, locker: &memoryLocker{}, clock: clock,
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
