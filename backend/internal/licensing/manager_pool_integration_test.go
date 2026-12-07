//go:build integration

package licensing

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Etapa L2, Fase X (falla de la unión: POST license/import respondió 503 LICENSE_STATE_NOT_SAVED). Las peticiones abren
// su transacción, que toma una conexión del pool de las peticiones, y después piden el estado al gestor (la puerta,
// licenseGate, y los cupos llaman a Status y a Clock, que toman su mutex). El gestor escribe en la base con su mutex
// tomado (aceptar una licencia, el desbloqueo de hora). Si esa escritura pide la conexión al mismo pool y todas las
// conexiones las tienen peticiones que esperan el mutex, nadie avanza hasta el plazo de 5 s: la licencia no se acepta y el
// servidor entero se detiene esos 5 s. Con su pool propio (OpenPoolProbe), el gestor nunca espera una conexión de las
// peticiones.

// requestConnections es el tamaño del pool de las peticiones en estas pruebas: pequeño, para llenarlo con pocas.
const requestConnections = 3

// signalingProbe avisa cuando el gestor empieza una escritura en la base con su mutex tomado (aceptar una licencia y
// los pasos 1 y 3 del desbloqueo, L2-D13).
type signalingProbe struct {
	DatabaseProbe
	mutex   sync.Mutex
	writing chan struct{}
}

// arm prepara el aviso de la siguiente escritura.
func (probe *signalingProbe) arm() <-chan struct{} {
	probe.mutex.Lock()
	defer probe.mutex.Unlock()
	probe.writing = make(chan struct{})
	return probe.writing
}

func (probe *signalingProbe) signal() {
	probe.mutex.Lock()
	defer probe.mutex.Unlock()
	if probe.writing != nil {
		close(probe.writing)
		probe.writing = nil
	}
}

func (probe *signalingProbe) RecordAcceptedRevision(ctx context.Context, licenseID string, revision int64, sha256 string) error {
	probe.signal()
	return probe.DatabaseProbe.RecordAcceptedRevision(ctx, licenseID, revision, sha256)
}

func (probe *signalingProbe) ReplaceTrustedTimeCopy(ctx context.Context, value TrustedCopy) error {
	probe.signal()
	return probe.DatabaseProbe.ReplaceTrustedTimeCopy(ctx, value)
}

func (probe *signalingProbe) RecordUsedUnlock(ctx context.Context, unlock UsedUnlock) error {
	probe.signal()
	return probe.DatabaseProbe.RecordUsedUnlock(ctx, unlock)
}

// requestPool es el pool de las peticiones: la misma base temporal, con pocas conexiones (max_connections).
func requestPool(t *testing.T, base *pgxpool.Pool) *pgxpool.Pool {
	t.Helper()
	config := base.Config()
	config.MaxConns = requestConnections
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// fillWithWaitingRequests toma todas las conexiones del pool de las peticiones con transacciones abiertas. Cuando el
// gestor empieza a escribir (writing), cada una pide el estado al gestor, como la puerta, y solo entonces termina y
// devuelve su conexión. finish las termina también si el gestor nunca llegó a escribir (falló antes) y espera a todas.
func fillWithWaitingRequests(t *testing.T, pool *pgxpool.Pool, manager *Manager, writing <-chan struct{}) (finish func()) {
	t.Helper()
	opened := make(chan error, requestConnections)
	finished := make(chan struct{})
	var requests sync.WaitGroup
	for range requestConnections {
		requests.Add(1)
		go func() {
			defer requests.Done()
			transaction, err := pool.Begin(context.Background())
			opened <- err
			if err != nil {
				return
			}
			defer func() {
				_ = transaction.Rollback(context.Background())
			}()
			select {
			case <-writing:
			case <-finished:
			}
			_ = manager.Status()
			_ = manager.Clock()
		}()
	}
	for range requestConnections {
		if err := <-opened; err != nil {
			t.Fatal(err)
		}
	}
	if acquired := pool.Stat().AcquiredConns(); acquired != requestConnections {
		t.Fatalf("las peticiones debían tener todas las conexiones: %d", acquired)
	}
	return func() {
		close(finished)
		requests.Wait()
	}
}

// managerWithOwnPool arma el gestor de la instalación A como main.go: su consulta de la base es OpenPoolProbe sobre el
// pool de las peticiones.
func managerWithOwnPool(t *testing.T, h *harness, requests *pgxpool.Pool) (*Manager, *signalingProbe, PoolProbe) {
	t.Helper()
	probe, err := OpenPoolProbe(requests)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(probe.Close)
	signaling := &signalingProbe{DatabaseProbe: probe}
	installation := h.fixtures.installations["installation-fixture-a"]
	manager := NewManager(Options{
		Directory: h.directory, Installation: &installation, Trust: h.fixtures.testTrust(), Now: h.clock.now,
		MachineID: func() (string, error) {
			return h.machine, nil
		},
		Database: signaling,
	})
	if err := manager.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	return manager, signaling, probe
}

// noWaitLimit es lo más que puede tardar la escritura del gestor con el pool de las peticiones lleno: muy por debajo del
// plazo de 5 s (databaseTimeout) con que fallaba.
const noWaitLimit = 2 * time.Second

func TestManagerWritesDoNotWaitForRequestConnections(t *testing.T) {
	t.Run("aceptar una licencia (license/import y la activación en línea)", func(t *testing.T) {
		requests := requestPool(t, testDatabase(t))
		h := newHarness(t)
		manager, signaling, probe := managerWithOwnPool(t, h, requests)
		finish := fillWithWaitingRequests(t, requests, manager, signaling.arm())

		started := time.Now()
		status, err := manager.Accept(h.jws(unlockLicenseName))
		elapsed := time.Since(started)
		finish()
		if err != nil || elapsed > noWaitLimit {
			t.Fatalf("la licencia debía aceptarse sin esperar a las peticiones: %v en %s", err, elapsed)
		}
		if !status.HasLicense() || status.LicenseID != unlockLicenseID {
			t.Fatalf("el estado después de aceptar: %+v", status)
		}
		// La copia de la base del historial (R1-3) quedó escrita, en el mismo orden de siempre.
		revisions, err := probe.AcceptedRevisions(context.Background())
		if err != nil || revisions[unlockLicenseID].Revision != status.Revision {
			t.Fatalf("la copia de la base del historial: %+v %v", revisions, err)
		}
	})

	t.Run("importar un desbloqueo de hora (license/time-unlock)", func(t *testing.T) {
		// Sin la hora real en la base, para que la hora confiable adelantada sea unlockFuture (testDatabaseInHarnessTime).
		requests := requestPool(t, testDatabaseInHarnessTime(t))
		h := newHarness(t)
		manager, signaling, probe := managerWithOwnPool(t, h, requests)
		h.accept(manager, unlockLicenseName)
		// La última hora confiable quedó adelantada y el reloj ya se corrigió: «Hora no confiable» (como unlockHarness).
		h.clock.set(unlockFuture.Format(time.RFC3339))
		manager.tick(context.Background())
		h.clock.set("2026-11-30T18:05:00Z")
		if !manager.Clock().Blocked || !manager.TrustedTime().Equal(unlockFuture) {
			t.Fatalf("preparación: la hora confiable quedó adelantada en unlockFuture: %s", manager.TrustedTime())
		}
		// Las peticiones esperan desde la primera escritura del desbloqueo (la copia de la hora, paso 1 de L2-D13). Su
		// lectura de los unlock_id usados va antes, sin el mutex, y tampoco puede esperar a las peticiones.
		finish := fillWithWaitingRequests(t, requests, manager, signaling.arm())

		const unlockID = "77777777-7777-4777-8777-0000000001f1"
		started := time.Now()
		_, err := manager.AcceptUnlock(h.signUnlock(unlockID, nil))
		elapsed := time.Since(started)
		finish()
		if err != nil || elapsed > noWaitLimit {
			t.Fatalf("el desbloqueo debía aplicarse sin esperar a las peticiones: %v en %s", err, elapsed)
		}
		if manager.Clock().Blocked || !manager.TrustedTime().Equal(unlockIssuedAt) {
			t.Fatalf("el desbloqueo no quedó aplicado: %s", manager.TrustedTime())
		}
		// Las dos copias de la base (L2-D13): la hora y el unlock_id, sin nada pendiente.
		copied, found, err := probe.TrustedTimeCopy(context.Background())
		if err != nil || !found || !copied.Time.Equal(unlockIssuedAt) {
			t.Fatalf("la copia de la base de la hora: %+v %v", copied, err)
		}
		used, err := probe.UsedUnlocks(context.Background())
		if err != nil || len(used) != 1 || used[0].UnlockID != unlockID {
			t.Fatalf("la copia de la base del unlock_id: %+v %v", used, err)
		}
	})

	t.Run("el pool del gestor es otro y se cierra aparte", func(t *testing.T) {
		requests := requestPool(t, testDatabase(t))
		probe, err := OpenPoolProbe(requests)
		if err != nil {
			t.Fatal(err)
		}
		if probe.Pool == requests {
			t.Fatal("el gestor no puede usar el pool de las peticiones")
		}
		if _, err := probe.HasOperations(context.Background()); err != nil {
			t.Fatal(err)
		}
		probe.Close()
		if _, err := requests.Exec(context.Background(), "SELECT 1"); err != nil {
			t.Fatalf("cerrar el pool del gestor no cierra el de las peticiones: %v", err)
		}
		if _, err := probe.HasOperations(context.Background()); err == nil {
			t.Fatal("el pool del gestor debía quedar cerrado")
		}
	})
}
