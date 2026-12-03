package licensing

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Revisión independiente R2 de la etapa L1 (la protección de la hora, §6 de la especificación). Las pruebas «…Defect…»
// fallan hasta que se corrija su hallazgo; las demás comprueban lo que está bien o documentan un límite (ver
// $SP/l1/doc-R2.md).

// blockedHarness es una instalación con la licencia perpetua de los archivos de prueba (emitida el 16/11/2026 06:30
// UTC), actividad registrada el 25/11/2026 12:00 con la fecha en el futuro y el reloj corregido al 21/11/2026 12:00: el
// caso difícil de la §6.3, con el sistema bloqueado.
func blockedHarness(t *testing.T) (*harness, *Manager) {
	t.Helper()
	h := newHarness(t)
	manager := h.start()
	h.accept(manager, "perpetual-0-months")
	h.clock.set("2026-11-25T12:00:00Z")
	manager.ObserveTime(h.clock.now(), TimeFromOperation)
	if err := manager.Flush(); err != nil {
		t.Fatal(err)
	}
	h.clock.set("2026-11-21T12:00:00Z")
	if !manager.Clock().Blocked {
		t.Fatal("preparación: el reloj corregido debía quedar bloqueado")
	}
	return h, manager
}

// R2-4: la última hora confiable se inicia con max(audit_events.occurred_at) solo al arrancar y solo si falta
// (L1-D15). Si esa consulta falla en ese arranque (la base tarda, un lock_timeout de 2 s, el plazo de 5 s), no se
// vuelve a intentar: el trabajador de cada minuto toma la hora local como primera hora confiable. Con un reloj atrasado
// en ese momento (la primera vez que arranca la 0.15.0, o después de un estado.json dañado) la actividad ya registrada
// queda «en el futuro» y no se bloquea nada: la protección empieza desde el reloj incorrecto, sin aviso.
func TestReviewR2DefectTrustedTimeSeedIsNotRetried(t *testing.T) {
	h := newHarness(t)
	// La base tiene actividad hasta las 15:00; el reloj de la computadora dice 12:00 (3 horas atrasado).
	h.database.mutex.Lock()
	h.database.latest = time.Date(2026, 11, 21, 15, 0, 0, 0, time.UTC)
	h.database.failure = errors.New("la base no respondió a tiempo")
	h.database.mutex.Unlock()
	manager := h.start()
	if !manager.TrustedTime().IsZero() {
		t.Fatal("preparación: sin la consulta no hay hora confiable")
	}
	// La base ya responde; pasa un minuto del trabajador.
	h.database.mutex.Lock()
	h.database.failure = nil
	h.database.mutex.Unlock()
	manager.tick(context.Background())
	restarted := h.start()
	t.Logf("hora confiable: %s (fuente %s); actividad en la base: 15:00; reloj: %s",
		restarted.TrustedTime().Format(time.RFC3339), h.readState().TrustedSource, h.clock.now().Format(time.RFC3339))
	if !manager.Clock().Blocked || !restarted.Clock().Blocked {
		t.Errorf("R2-4: la actividad registrada a las 15:00 quedó después de la hora confiable %s y el reloj atrasado 3 "+
			"horas no se bloquea", restarted.TrustedTime().Format(time.RFC3339))
	}
}

// Límite conocido (§12 del contrato), comprobado por la revisión R2 (hallazgo R2-3) y ajustado con su corrección: el
// piso de la §6.3 es el issued_at de la licencia vigente, y no hace falta un servidor falso para llegar a él.
// estado.json no está firmado y es de la cuenta que corre el servicio (en macOS, la del usuario que instaló, sin sudo).
// Desde la corrección, la última hora confiable tiene una segunda copia en la base y vale el máximo de las dos: editar
// solo estado.json ya no la baja. Quien además puede escribir en la base (la cuenta de PostgreSQL) sí la baja al
// editar las dos copias y reiniciar: al cargar, la licencia vuelve a subir la hora a su issued_at, que es el piso. Con
// una perpetua emitida hace meses, el piso es de hace meses.
func TestReviewR2LimitEditingBothCopiesLowersTrustedTimeToTheLicenseIssuedAt(t *testing.T) {
	h, _ := blockedHarness(t)
	issued := time.Date(2026, 11, 16, 6, 30, 0, 0, time.UTC)
	future := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	// El reloj se atrasa cuatro días más (el sistema sigue bloqueado) y se edita estado.json a mano.
	h.clock.set("2026-11-17T12:00:00Z")
	state := h.readState()
	edited := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	state.TrustedTime = &edited
	h.writeState(state)
	if restarted := h.start(); !restarted.TrustedTime().Equal(future) || !restarted.Clock().Blocked {
		t.Fatalf("R2-3: editar solo estado.json no baja la hora confiable: %s, bloqueado %v",
			restarted.TrustedTime().Format(time.RFC3339), restarted.Clock().Blocked)
	}
	// Las dos copias editadas: la hora queda en el issued_at de la licencia.
	state = h.readState()
	state.TrustedTime = &edited
	h.writeState(state)
	h.database.setTrustedCopy(edited)
	restarted := h.start()
	if !restarted.TrustedTime().Equal(issued) || restarted.Clock().Blocked {
		t.Fatalf("con las dos copias editadas, la hora confiable queda en el issued_at de la licencia: %s, bloqueado %v",
			restarted.TrustedTime().Format(time.RFC3339), restarted.Clock().Blocked)
	}
	// Más abajo del piso (issued_at − 10 min) sí se bloquea.
	h.clock.set("2026-11-16T06:19:00Z")
	if !restarted.Clock().Blocked {
		t.Fatal("por debajo del issued_at menos el margen debía bloquearse")
	}
}
