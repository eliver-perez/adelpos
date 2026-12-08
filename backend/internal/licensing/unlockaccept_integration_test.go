//go:build integration

package licensing

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Etapa L2, Fase B: la copia de la base de los desbloqueos usados (app.license_used_unlocks, 0032) con PostgreSQL: se
// lee y se agrega sin cambiar nunca una fila; y el gestor con la base real: el desbloqueo baja las dos copias de la hora y
// deja el unlock_id en las dos, y ni borrar estado.json ni restaurar la tabla vacía vuelven a habilitar el archivo.
func TestDatabaseUsedUnlocksCopy(t *testing.T) {
	pool := testDatabase(t)
	ctx := context.Background()
	probe := PoolProbe{Pool: pool}
	if used, err := probe.UsedUnlocks(ctx); err != nil || len(used) != 0 {
		t.Fatalf("nace vacía: %v %v", used, err)
	}
	first := UsedUnlock{UnlockID: "77777777-7777-4777-8777-000000000101", LicenseID: unlockLicenseID,
		ActivationID: unlockActivationID, IssuedAt: unlockIssuedAt, ExpiresAt: unlockIssuedAt.Add(24 * time.Hour),
		AcceptedAt: unlockIssuedAt.Add(5 * time.Minute), PreviousTrustedTime: unlockFuture}
	if err := probe.RecordUsedUnlock(ctx, first); err != nil {
		t.Fatal(err)
	}
	// Un reintento con otros datos no cambia la fila (nunca se reescribe).
	changed := first
	changed.AcceptedAt = first.AcceptedAt.Add(time.Hour)
	changed.PreviousTrustedTime = time.Time{}
	if err := probe.RecordUsedUnlock(ctx, changed); err != nil {
		t.Fatal(err)
	}
	second := first
	second.UnlockID = "77777777-7777-4777-8777-000000000102"
	second.PreviousTrustedTime = time.Time{}
	if err := probe.RecordUsedUnlock(ctx, second); err != nil {
		t.Fatal(err)
	}
	used, err := probe.UsedUnlocks(ctx)
	if err != nil || len(used) != 2 || !sameUsedUnlock(used[0], first) || !sameUsedUnlock(used[1], second) {
		t.Fatalf("lo guardado: %+v %v", used, err)
	}
}

func TestAcceptUnlockWithTheDatabase(t *testing.T) {
	// Sin la hora real en la base: con ella, la semilla de la auditoría quedaba por encima de unlockFuture desde el
	// 5/12/2026 y el previous_trusted_time guardado era la hora real (testDatabaseInHarnessTime).
	pool := testDatabaseInHarnessTime(t)
	ctx := context.Background()
	h := newHarness(t)
	probe := PoolProbe{Pool: pool}
	installation := h.fixtures.installations["installation-fixture-a"]
	start := func() *Manager {
		manager := NewManager(Options{
			Directory: h.directory, Installation: &installation, Trust: h.fixtures.testTrust(), Now: h.clock.now,
			MachineID: func() (string, error) {
				return h.machine, nil
			},
			Database: probe,
		})
		if err := manager.Load(ctx); err != nil {
			t.Fatal(err)
		}
		return manager
	}
	manager := start()
	h.accept(manager, unlockLicenseName)
	h.clock.set(unlockFuture.Format(time.RFC3339))
	manager.tick(ctx)
	h.clock.set("2026-11-30T18:05:00Z")
	if !manager.Clock().Blocked || !manager.TrustedTime().Equal(unlockFuture) {
		t.Fatalf("preparación: la hora confiable quedó adelantada en unlockFuture: %s", manager.TrustedTime())
	}
	const unlockID = "77777777-7777-4777-8777-000000000103"
	file := h.signUnlock(unlockID, nil)
	if _, err := manager.AcceptUnlock(file); err != nil || manager.Clock().Blocked {
		t.Fatalf("desbloqueo válido: %v", err)
	}
	copied, found, err := probe.TrustedTimeCopy(ctx)
	if err != nil || !found || !copied.Time.Equal(unlockIssuedAt) || copied.Source != string(ReplaceBySupportUnlock) {
		t.Fatalf("la copia de la base de la hora: %+v %v", copied, err)
	}
	used, err := probe.UsedUnlocks(ctx)
	if err != nil || len(used) != 1 || used[0].UnlockID != unlockID || !used[0].PreviousTrustedTime.Equal(unlockFuture) ||
		!used[0].AcceptedAt.Equal(time.Date(2026, 11, 30, 18, 5, 0, 0, time.UTC)) {
		t.Fatalf("la copia de la base del unlock_id: %+v %v", used, err)
	}
	// Sin estado.json: manda la base.
	if err := os.Remove(filepath.Join(h.directory, stateFileName)); err != nil {
		t.Fatal(err)
	}
	restarted := start()
	_, err = restarted.AcceptUnlock(file)
	requireUnlockReason(t, err, UnlockReasonUsed, ErrUnlockReused)
	// Con la tabla vacía (un respaldo de antes): manda estado.json, que al arrancar recuperó el unlock_id de la base.
	if _, err := pool.Exec(ctx, "DELETE FROM app.license_used_unlocks"); err != nil {
		t.Fatal(err)
	}
	restarted = start()
	_, err = restarted.AcceptUnlock(file)
	requireUnlockReason(t, err, UnlockReasonUsed, ErrUnlockReused)
	if err := restarted.Flush(); err != nil {
		t.Fatal(err)
	}
	if used, err := probe.UsedUnlocks(ctx); err != nil || len(used) != 1 || used[0].UnlockID != unlockID {
		t.Fatalf("Flush completa la copia de la base: %+v %v", used, err)
	}
}

// sameUsedUnlock compara dos desbloqueos guardados (las horas, por su instante).
func sameUsedUnlock(a, b UsedUnlock) bool {
	return a.UnlockID == b.UnlockID && a.LicenseID == b.LicenseID && a.ActivationID == b.ActivationID &&
		a.IssuedAt.Equal(b.IssuedAt) && a.ExpiresAt.Equal(b.ExpiresAt) && a.AcceptedAt.Equal(b.AcceptedAt) &&
		a.PreviousTrustedTime.Equal(b.PreviousTrustedTime)
}
