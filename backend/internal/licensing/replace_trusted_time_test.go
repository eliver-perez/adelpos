package licensing

import (
	"errors"
	"time"
)

// Revisión independiente de la etapa L2 (hallazgo REV-2): ReplaceTrustedTime ya no está en el código que se compila.
// Bajaba la última hora confiable a cualquier instante sin un archivo firmado ni las comprobaciones de la instalación
// (D-14), y desde la etapa L2 nadie la llama: el único camino es AcceptUnlock (unlockaccept.go). Queda aquí, igual que
// antes, para las pruebas de la R2 de la L1 que la usan para preparar una hora baja.

// ReplaceTrustedTime reemplaza la última hora confiable, también hacia atrás, y la guarda de inmediato en las dos
// copias, la de la base y estado.json (revisión R2, hallazgo R2-3). Devuelve el valor anterior para la auditoría. Solo
// la usa el desbloqueo (ReplaceBySupportUnlock); es lo único que la baja. Desde la etapa L2, «Comprobar la hora con
// internet» ya no la baja (D-9) y su antiguo motivo, internet_check, se rechaza. Si no se puede guardar, no cambia
// nada (ErrStateNotSaved). La ruta audita la baja antes de llamarla (R2-1).
func (manager *Manager) ReplaceTrustedTime(instant time.Time, reason ReplaceReason) (time.Time, error) {
	if reason != ReplaceBySupportUnlock {
		return time.Time{}, errors.New("motivo desconocido para reemplazar la última hora confiable")
	}
	if instant.IsZero() {
		return time.Time{}, errors.New("la nueva hora confiable no es válida")
	}
	manager.timeMutex.Lock()
	defer manager.timeMutex.Unlock()
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	previous := time.Time{}
	if manager.state.TrustedTime != nil {
		previous = *manager.state.TrustedTime
	}
	if manager.options.Installation != nil {
		if err := manager.ensureStateLocked(); err != nil {
			return previous, ErrStateNotSaved
		}
	}
	next := manager.state.clone()
	replaced := instant.UTC()
	next.TrustedTime = &replaced
	next.TrustedSource = string(reason)
	if err := manager.replaceTrustedTimeLocked(next); err != nil {
		return previous, err
	}
	manager.logger.Info("license_trusted_time_replaced", "reason", string(reason), "previous", previous, "replaced", replaced)
	return previous, nil
}
