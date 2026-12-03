package licensing

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"
)

// Revisión independiente de la etapa L2 (el archivo .unlock y la última hora confiable; contrato v1.1.1 §5.6, §9.3 y
// §10; decisiones L2-D1, L2-D13 y D-4). Estas pruebas no repiten las de la Fase B (unlockaccept_test.go): comprueban,
// desde fuera del diseño, propiedades que el código debe conservar.

// La ventana de la §9.3 (la hora local entre issued_at − 10 minutos y expires_at) garantiza que el desbloqueo nunca deja
// la última hora confiable por delante del reloj más allá del margen: un desbloqueo aceptado no puede, por sí mismo,
// dejar el sistema en «Hora no confiable». Se prueba en los dos extremos de la ventana y en medio.
func TestReviewL2UnlockNeverLeavesTheClockBlocked(t *testing.T) {
	cases := []struct {
		name  string
		local string
	}{
		{"en issued_at − 10 minutos", "2026-11-30T17:50:00Z"},
		{"un segundo después de issued_at − 10 minutos", "2026-11-30T17:50:01Z"},
		{"en issued_at", "2026-11-30T18:00:00Z"},
		{"un microsegundo antes de expires_at", "2026-12-01T17:59:59.999999Z"},
	}
	for index, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			h, manager := unlockHarness(t)
			h.clock.set(item.local)
			unlockID := "77777777-7777-4777-8777-0000000003" + string(rune('0'+index/10)) + string(rune('0'+index%10))
			result, err := manager.AcceptUnlock(h.signUnlock(unlockID, nil))
			if err != nil {
				t.Fatalf("aceptado: %v", err)
			}
			if !result.NewTrustedTime.Equal(unlockIssuedAt) || manager.Clock().Blocked {
				t.Fatalf("la hora confiable queda en issued_at y sin bloqueo: %s %+v", result.NewTrustedTime, manager.Clock())
			}
			// Un reinicio tampoco lo bloquea: las dos copias quedaron en issued_at.
			if restarted := h.start(); restarted.Clock().Blocked {
				t.Fatalf("tras reiniciar: %s", restarted.TrustedTime())
			}
		})
	}
}

// Un desbloqueo no alarga la licencia ni la función «cloud» (§9.3: «No prolonga ninguna licencia ni ninguna función»):
// el estado se calcula con el ahora efectivo, que nunca baja del issued_at firmado. Con la suscripción vencida (pasó su
// tolerancia) y un archivo emitido después, la licencia sigue vencida y la función inactiva, también con el reloj
// atrasado los 10 minutos que permite la ventana.
func TestReviewL2UnlockNeverExtendsTheLicenseOrTheFeature(t *testing.T) {
	h := newHarness(t)
	manager := h.start()
	h.accept(manager, unlockLicenseName) // vence el 16/12/2026 06:30 con 5 días de tolerancia
	h.clock.set("2026-12-10T12:00:00Z")
	if status := manager.Status(); status.State != StateActive || !status.Cloud.Active {
		t.Fatalf("preparación: vigente con la función: %+v", status)
	}

	// La computadora tuvo la fecha muy adelantada; después se corrige a la hora real, ya pasada la tolerancia.
	h.clock.set("2027-01-20T12:00:00Z")
	manager.tick(context.Background())
	h.clock.set("2026-12-25T10:05:00Z")
	if !manager.Clock().Blocked {
		t.Fatal("preparación: hora no confiable")
	}
	issued := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	file := h.signUnlock("77777777-7777-4777-8777-000000000401", map[string]any{
		"issued_at":  issued.Format("2006-01-02T15:04:05.000000Z"),
		"expires_at": issued.Add(24 * time.Hour).Format("2006-01-02T15:04:05.000000Z"),
	})
	if _, err := manager.AcceptUnlock(file); err != nil {
		t.Fatalf("desbloqueo: %v", err)
	}
	status := manager.Status()
	if manager.Clock().Blocked || status.State != StateExpired || status.Cloud.Active || status.EffectiveNow.Before(issued) {
		t.Fatalf("el desbloqueo no revive la licencia ni la función: %+v", status)
	}

	// Con el reloj atrasado hasta donde lo permite el margen, el ahora efectivo sigue en issued_at.
	h.clock.set("2026-12-25T09:50:00Z")
	status = manager.Status()
	if manager.Clock().Blocked || status.State != StateExpired || status.Cloud.Active || !status.EffectiveNow.Equal(issued) {
		t.Fatalf("con el reloj 10 minutos atrás: %+v", status)
	}
}

// Atomicidad con dos fallas seguidas (D-4, L2-D13): la copia de la base baja (paso 1), estado.json no se puede escribir
// (paso 2) y además la vuelta atrás de la copia de la base falla. Aunque la copia de la base quede abajo, vale la mayor
// de las dos: la hora no cambia, el archivo no se gasta y, tras un corte (reinicio), el sistema sigue detenido y el mismo
// archivo se puede importar.
func TestReviewL2UnlockDoubleFailureChangesNothing(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root escribe en cualquier carpeta")
	}
	h, _ := unlockHarness(t)
	const unlockID = "77777777-7777-4777-8777-000000000402"
	file := h.signUnlock(unlockID, nil)
	installation := h.fixtures.installations["installation-fixture-a"]
	failing := &raiseFailingDatabase{fakeDatabase: h.database}
	manager := NewManager(Options{
		Directory: h.directory, Installation: &installation, Trust: h.fixtures.testTrust(), Now: h.clock.now,
		MachineID: func() (string, error) {
			return h.machine, nil
		},
		Database: failing,
	})
	if err := manager.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(h.directory, 0500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(h.directory, 0700)
	})
	failing.setRaiseFail(errors.New("lock_timeout"))
	if _, err := manager.AcceptUnlock(file); !errors.Is(err, ErrStateNotSaved) {
		t.Fatalf("sin estado.json ni la vuelta atrás: %v", err)
	}
	if err := os.Chmod(h.directory, 0700); err != nil {
		t.Fatal(err)
	}
	// La copia de la base quedó abajo, pero manda la mayor: nada cambió.
	if !h.database.trustedCopy().Equal(unlockIssuedAt) {
		t.Fatalf("preparación: la copia de la base quedó abajo: %s", h.database.trustedCopy())
	}
	if !manager.TrustedTime().Equal(unlockFuture) || !manager.Clock().Blocked || h.database.usedInDatabase(unlockID) {
		t.Fatalf("en memoria nada cambió: %s", manager.TrustedTime())
	}
	if state := h.readState(); !state.TrustedTime.Equal(unlockFuture) || len(state.UsedUnlocks) != 0 {
		t.Fatalf("estado.json no cambió: %+v", state)
	}
	// Corte de luz antes del siguiente minuto: al arrancar vale la mayor y la copia de la base vuelve a subir.
	restarted := h.start()
	if !restarted.TrustedTime().Equal(unlockFuture) || !restarted.Clock().Blocked || !h.database.trustedCopy().Equal(unlockFuture) {
		t.Fatalf("tras el corte: %s, base %s", restarted.TrustedTime(), h.database.trustedCopy())
	}
	if _, err := restarted.AcceptUnlock(file); err != nil || restarted.Clock().Blocked {
		t.Fatalf("el archivo sigue sin usar: %v", err)
	}
}

// Concurrencia (D-4, L2-D13 y R2-3): una subida de la copia de la base que quedó pendiente con la fecha adelantada (la
// base no respondió en el minuto en que se registró) corre a la vez que el desbloqueo, junto con el trabajador de cada
// minuto, las operaciones con fecha que acepta la puerta, la consulta del estado, una licencia que llega otra vez y
// otras importaciones del mismo archivo. La subida tarda (una base ocupada), así que la baja del desbloqueo cabría en
// medio si nada lo impidiera (el patrón del hallazgo R2-3 de la L1: sin timeMutex en AcceptUnlock, esta prueba falla).
// Ninguna subida calculada antes del desbloqueo llega después de él: al terminar, las dos copias van con el reloj (no en
// la fecha adelantada), el archivo se aceptó una sola vez y un reinicio no vuelve a detener el sistema. Con -race.
func TestReviewL2UnlockAgainstConcurrentTimeWriters(t *testing.T) {
	for round := range 20 {
		h := newHarness(t)
		installation := h.fixtures.installations["installation-fixture-a"]
		slow := &raiseFailingDatabase{fakeDatabase: h.database}
		manager := NewManager(Options{
			Directory: h.directory, Installation: &installation, Trust: h.fixtures.testTrust(), Now: h.clock.now,
			MachineID: func() (string, error) {
				return h.machine, nil
			},
			Database: slow,
		})
		if err := manager.Load(context.Background()); err != nil {
			t.Fatal(err)
		}
		h.accept(manager, unlockLicenseName)
		if err := manager.Flush(); err != nil {
			t.Fatal(err)
		}
		// La fecha adelantada llega a estado.json, pero la copia de la base no sube: queda pendiente.
		slow.setRaiseFail(errors.New("lock_timeout"))
		h.clock.set(unlockFuture.Format(time.RFC3339))
		manager.tick(context.Background())
		h.clock.set("2026-11-30T18:05:00Z")
		if !manager.Clock().Blocked || !h.database.trustedCopy().Before(unlockFuture) {
			t.Fatalf("preparación: hora no confiable con la subida pendiente: %s", h.database.trustedCopy())
		}
		slow.setRaiseFail(nil)
		slow.setDelay(5 * time.Millisecond)

		unlockID := "77777777-7777-4777-8777-0000000005" + string(rune('0'+round/10)) + string(rune('0'+round%10))
		file := h.signUnlock(unlockID, nil)
		license := h.jws(unlockLicenseName)
		begin := make(chan struct{})
		stop := make(chan struct{})
		var workers sync.WaitGroup
		run := func(step func()) {
			workers.Add(1)
			go func() {
				defer workers.Done()
				<-begin
				for {
					select {
					case <-stop:
						return
					default:
						step()
					}
				}
			}()
		}
		run(func() { manager.tick(context.Background()) })
		run(func() { _ = manager.Flush() })
		run(func() { manager.ObserveTime(manager.LocalClock(), TimeFromOperation) })
		run(func() { _ = manager.Status(); _ = manager.Clock() })
		run(func() { _, _ = manager.Accept(license) })
		run(func() { _, _ = manager.CheckUnlock(file) })

		results := make(chan error, 4)
		var importers sync.WaitGroup
		for range 4 {
			importers.Add(1)
			go func() {
				defer importers.Done()
				<-begin
				_, err := manager.AcceptUnlock(file)
				results <- err
			}()
		}
		close(begin)
		importers.Wait()
		close(results)
		accepted := 0
		for err := range results {
			if err == nil {
				accepted++
				continue
			}
			requireUnlockReason(t, err, UnlockReasonUsed, ErrUnlockReused)
		}
		// Unos ciclos más del trabajador después del desbloqueo.
		time.Sleep(10 * time.Millisecond)
		close(stop)
		workers.Wait()
		slow.setDelay(0)
		if err := manager.Flush(); err != nil {
			t.Fatal(err)
		}

		local := h.clock.now()
		if accepted != 1 {
			t.Fatalf("ronda %d: aceptados %d", round, accepted)
		}
		if manager.Clock().Blocked || manager.TrustedTime().After(local) || manager.TrustedTime().Before(unlockIssuedAt) {
			t.Fatalf("ronda %d: la hora confiable va con el reloj: %s", round, manager.TrustedTime())
		}
		if copied := h.database.trustedCopy(); copied.After(local) || copied.Before(unlockIssuedAt) {
			t.Fatalf("ronda %d: una subida vieja dejó la copia de la base en el futuro: %s", round, copied)
		}
		state := h.readState()
		if _, used := state.UsedUnlocks[unlockID]; !used || state.TrustedTime.After(local) || !h.database.usedInDatabase(unlockID) {
			t.Fatalf("ronda %d: estado.json y la base: %+v", round, state)
		}
		if restarted := h.start(); restarted.Clock().Blocked {
			t.Fatalf("ronda %d: un reinicio no vuelve a detener el sistema: %s", round, restarted.TrustedTime())
		}
	}
}

// raiseFailingDatabase es la base simulada con la subida de la copia de la hora fallando (la vuelta atrás del paso 2),
// mientras la baja del paso 1 funciona, y con las subidas de la copia de la hora lentas si se pide.
type raiseFailingDatabase struct {
	*fakeDatabase
	raiseMutex sync.Mutex
	raiseFail  error
	// delay hace lenta cada subida de la copia de la hora (una base ocupada).
	delay time.Duration
}

func (database *raiseFailingDatabase) setDelay(delay time.Duration) {
	database.raiseMutex.Lock()
	defer database.raiseMutex.Unlock()
	database.delay = delay
}

func (database *raiseFailingDatabase) wait() {
	database.raiseMutex.Lock()
	delay := database.delay
	database.raiseMutex.Unlock()
	if delay > 0 {
		time.Sleep(delay)
	}
}

func (database *raiseFailingDatabase) setRaiseFail(err error) {
	database.raiseMutex.Lock()
	defer database.raiseMutex.Unlock()
	database.raiseFail = err
}

func (database *raiseFailingDatabase) RaiseTrustedTimeCopy(ctx context.Context, value TrustedCopy) error {
	database.raiseMutex.Lock()
	failure := database.raiseFail
	database.raiseMutex.Unlock()
	if failure != nil {
		return failure
	}
	database.wait()
	return database.fakeDatabase.RaiseTrustedTimeCopy(ctx, value)
}
