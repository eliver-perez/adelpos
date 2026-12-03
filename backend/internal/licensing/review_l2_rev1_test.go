package licensing

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Revisión independiente de la etapa L2, hallazgo REV-1 (parche en $SP/l2/revisor/REV-1-semilla-tras-desbloqueo.patch).

// Hallazgo REV-1: después de aceptar un desbloqueo, perder estado.json (borrado, apartado como dañado o ilegible al
// arrancar) vuelve a subir la última hora confiable con la semilla de la auditoría (L1-D15), que todavía tiene la
// actividad que la computadora registró con la fecha adelantada. El sistema queda otra vez en «Hora no confiable» y el
// archivo ya está gastado: en la práctica, el archivo quedó gastado sin cambiar la hora.
func TestReviewL2LostStateDoesNotUndoTheUnlock(t *testing.T) {
	for _, lose := range []string{"borrado", "ilegible al arrancar"} {
		t.Run(lose, func(t *testing.T) {
			if lose != "borrado" && os.Geteuid() == 0 {
				t.Skip("root lee cualquier archivo")
			}
			h, manager := unlockHarness(t)
			// Lo que se registró mientras la computadora tuvo la fecha adelantada sigue en la auditoría.
			h.database.mutex.Lock()
			h.database.latest = unlockFuture
			h.database.mutex.Unlock()
			const unlockID = "77777777-7777-4777-8777-000000000601"
			if _, err := manager.AcceptUnlock(h.signUnlock(unlockID, nil)); err != nil || manager.Clock().Blocked {
				t.Fatalf("desbloqueo: %v", err)
			}
			h.clock.set("2026-11-30T18:30:00Z")
			manager.tick(context.Background())

			statePath := filepath.Join(h.directory, stateFileName)
			if lose == "borrado" {
				if err := os.Remove(statePath); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.Chmod(statePath, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					_ = os.Chmod(statePath, 0600)
				})
			}
			installation := h.fixtures.installations["installation-fixture-a"]
			restarted := NewManager(Options{
				Directory: h.directory, Installation: &installation, Trust: h.fixtures.testTrust(), Now: h.clock.now,
				MachineID: func() (string, error) {
					return h.machine, nil
				},
				Database: h.database,
			})
			_ = restarted.Load(context.Background())
			if lose != "borrado" {
				// El archivo se vuelve a poder leer: el trabajador de cada minuto recupera el estado del disco.
				if err := os.Chmod(statePath, 0600); err != nil {
					t.Fatal(err)
				}
				restarted.tick(context.Background())
			}
			if restarted.Clock().Blocked {
				t.Fatalf("el desbloqueo ya gastado se deshizo: la hora confiable volvió a %s", restarted.TrustedTime())
			}
		})
	}
}
