//go:build !windows

package licensing

import (
	"errors"
	"os"
	"testing"
)

// Etapa L2, Fase B: si estado.json no se puede escribir después de bajar la copia de la hora en la base (paso 2), el
// desbloqueo no cambia nada: vale la mayor de las dos copias, la copia de la base vuelve a subir en el momento y el
// archivo no se gasta (ni en estado.json ni en la base), así que se puede volver a importar.
func TestAcceptUnlockNotSavedKeepsTheFileUnused(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root escribe en cualquier carpeta")
	}
	h, manager := unlockHarness(t)
	const unlockID = "77777777-7777-4777-8777-000000000008"
	file := h.signUnlock(unlockID, nil)
	if err := os.Chmod(h.directory, 0500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(h.directory, 0700)
	})
	if _, err := manager.AcceptUnlock(file); !errors.Is(err, ErrStateNotSaved) {
		t.Fatalf("sin poder escribir estado.json: %v", err)
	}
	if err := os.Chmod(h.directory, 0700); err != nil {
		t.Fatal(err)
	}
	requireUnchanged(t, h, manager, unlockID)
	if restarted := h.start(); !restarted.TrustedTime().Equal(unlockFuture) || !restarted.Clock().Blocked {
		t.Fatalf("al reiniciar sigue la hora anterior: %s", restarted.TrustedTime())
	}
	// El mismo archivo se puede importar ahora.
	if _, err := manager.AcceptUnlock(file); err != nil || manager.Clock().Blocked {
		t.Fatalf("después de la falla, el archivo sigue sin usar: %v", err)
	}
}
