package licensing

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Pruebas de las correcciones de la revisión R2 (protección de la hora), además de las del revisor
// (review_r2_clock_test.go).

// R2-3: la última hora confiable vale el máximo de sus dos copias (estado.json y la base). Editar estado.json hacia atrás
// no la baja; un respaldo viejo de la base tampoco, y la copia de la base vuelve a subir. Solo ReplaceTrustedTime baja las
// dos; sin poder bajar la de la base no cambia nada.
func TestTrustedTimeUsesBothCopies(t *testing.T) {
	h := newHarness(t)
	manager := h.start()
	h.accept(manager, "perpetual-0-months")
	future := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	h.clock.set("2026-11-25T12:00:00Z")
	manager.ObserveTime(h.clock.now(), TimeFromOperation)
	if err := manager.Flush(); err != nil {
		t.Fatal(err)
	}
	if copied := h.database.trustedCopy(); !copied.Equal(future) {
		t.Fatalf("Flush sube la copia de la base: %s", copied)
	}
	h.clock.set("2026-11-21T12:00:00Z")

	// estado.json editado hacia atrás: manda la base, y estado.json vuelve a subir.
	edited := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	state := h.readState()
	state.TrustedTime = &edited
	h.writeState(state)
	restarted := h.start()
	if !restarted.TrustedTime().Equal(future) || !restarted.Clock().Blocked {
		t.Fatalf("editar estado.json no baja la hora confiable: %s", restarted.TrustedTime())
	}
	if saved := h.readState().TrustedTime; saved == nil || !saved.Equal(future) {
		t.Fatalf("estado.json vuelve a subir al máximo de las dos copias: %v", saved)
	}

	// Un respaldo viejo de la base: manda estado.json, y al arrancar la copia de la base vuelve a subir.
	h.database.setTrustedCopy(edited)
	restarted = h.start()
	if !restarted.TrustedTime().Equal(future) || !h.database.trustedCopy().Equal(future) {
		t.Fatalf("un respaldo viejo de la base no la baja: %s, copia %s", restarted.TrustedTime(), h.database.trustedCopy())
	}

	// Sin poder escribir la copia de la base, el desbloqueo no cambia nada.
	corrected := time.Date(2026, 11, 21, 12, 1, 0, 0, time.UTC)
	h.database.mutex.Lock()
	h.database.copyFail = errors.New("la base no respondió")
	h.database.mutex.Unlock()
	if _, err := restarted.ReplaceTrustedTime(corrected, ReplaceBySupportUnlock); !errors.Is(err, ErrStateNotSaved) {
		t.Fatalf("sin la copia de la base, ErrStateNotSaved: %v", err)
	}
	if !restarted.TrustedTime().Equal(future) || !h.readState().TrustedTime.Equal(future) || !h.database.trustedCopy().Equal(future) {
		t.Fatal("sin la copia de la base no cambia nada")
	}

	// Con la base, el desbloqueo baja las dos copias.
	h.database.mutex.Lock()
	h.database.copyFail = nil
	h.database.mutex.Unlock()
	previous, err := restarted.ReplaceTrustedTime(corrected, ReplaceBySupportUnlock)
	if err != nil || !previous.Equal(future) {
		t.Fatalf("el desbloqueo: %v %v", previous, err)
	}
	if !restarted.TrustedTime().Equal(corrected) || !h.readState().TrustedTime.Equal(corrected) ||
		!h.database.trustedCopy().Equal(corrected) || restarted.Clock().Blocked {
		t.Fatal("el desbloqueo baja las dos copias y quita el bloqueo")
	}
	if again := h.start(); !again.TrustedTime().Equal(corrected) {
		t.Fatalf("la corrección sigue al reiniciar (la auditoría no vuelve a subirla): %s", again.TrustedTime())
	}
}

// R2-4: si la base no responde al arrancar, la semilla queda pendiente. Mientras tanto, el reloj local y las operaciones
// no se vuelven la primera hora confiable; el server_time sí (no es el reloj local). Con una hora confiable ya guardada,
// el reloj se sigue observando.
func TestPendingSeedDoesNotTrustTheLocalClock(t *testing.T) {
	h := newHarness(t)
	h.database.mutex.Lock()
	h.database.latest = time.Date(2026, 11, 21, 15, 0, 0, 0, time.UTC)
	h.database.failure = errors.New("la base no respondió a tiempo")
	h.database.mutex.Unlock()
	manager := h.start()
	manager.ObserveTime(h.clock.now(), TimeFromOperation)
	manager.tick(context.Background())
	if !manager.TrustedTime().IsZero() {
		t.Fatalf("con la semilla pendiente, el reloj local no es la primera hora confiable: %s", manager.TrustedTime())
	}
	server := time.Date(2026, 11, 21, 11, 0, 0, 0, time.UTC)
	manager.ObserveTime(server, TimeFromServer)
	if !manager.TrustedTime().Equal(server) {
		t.Fatalf("el server_time sí se toma: %s", manager.TrustedTime())
	}
	// Ya con una hora confiable, el reloj se observa aunque la base siga sin responder.
	manager.tick(context.Background())
	if !manager.TrustedTime().Equal(h.clock.now()) {
		t.Fatalf("con hora confiable, el reloj sube: %s", manager.TrustedTime())
	}
	// Cuando la base responde, la semilla la sube a su actividad (por delante del reloj) y se bloquea.
	h.database.mutex.Lock()
	h.database.failure = nil
	h.database.mutex.Unlock()
	manager.tick(context.Background())
	if !manager.TrustedTime().Equal(h.database.latest) || !manager.Clock().Blocked || !h.database.trustedCopy().Equal(h.database.latest) {
		t.Fatalf("la semilla se reintenta: %s, copia %s", manager.TrustedTime(), h.database.trustedCopy())
	}
	calls := h.database.activityCalls
	manager.tick(context.Background())
	if h.database.activityCalls != calls {
		t.Fatal("ya sembrada, la auditoría no se vuelve a leer")
	}
}
