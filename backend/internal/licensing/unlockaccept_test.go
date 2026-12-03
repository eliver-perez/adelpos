package licensing

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// Etapa L2, Fase B: el gestor acepta un desbloqueo de hora (.unlock, contrato §9.3) con la licencia aceptada más
// reciente, baja la última hora confiable a su issued_at en las dos copias y deja su unlock_id usado en las dos.

// --- La copia de la base simulada de los desbloqueos usados (fakeDatabase, manager_test.go) -------------------------

func (database *fakeDatabase) UsedUnlocks(context.Context) ([]UsedUnlock, error) {
	database.mutex.Lock()
	defer database.mutex.Unlock()
	if database.unlockReadFail != nil {
		return nil, database.unlockReadFail
	}
	list := []UsedUnlock{}
	for _, item := range database.unlocks {
		list = append(list, item)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].UnlockID < list[j].UnlockID
	})
	return list, nil
}

func (database *fakeDatabase) RecordUsedUnlock(_ context.Context, unlock UsedUnlock) error {
	database.mutex.Lock()
	defer database.mutex.Unlock()
	if database.unlockWriteFail != nil {
		return database.unlockWriteFail
	}
	if database.unlocks == nil {
		database.unlocks = map[string]UsedUnlock{}
	}
	if _, exists := database.unlocks[unlock.UnlockID]; !exists {
		database.unlocks[unlock.UnlockID] = unlock
	}
	return nil
}

// usedInDatabase indica si la copia de la base tiene ese unlock_id.
func (database *fakeDatabase) usedInDatabase(unlockID string) bool {
	database.mutex.Lock()
	defer database.mutex.Unlock()
	_, exists := database.unlocks[unlockID]
	return exists
}

// forgetUnlocks vacía la copia de la base (un respaldo de antes del desbloqueo restaurado).
func (database *fakeDatabase) forgetUnlocks() {
	database.mutex.Lock()
	defer database.mutex.Unlock()
	database.unlocks = nil
}

func (database *fakeDatabase) setUnlockFailures(read, write error) {
	database.mutex.Lock()
	defer database.mutex.Unlock()
	database.unlockReadFail = read
	database.unlockWriteFail = write
}

func (database *fakeDatabase) setCopyFail(err error) {
	database.mutex.Lock()
	defer database.mutex.Unlock()
	database.copyFail = err
}

// --- Desbloqueos de prueba ------------------------------------------------------------------------------------------

const (
	unlockLicenseName  = "cloud-by-plan" // licencia de la instalación A en los archivos de prueba
	unlockLicenseID    = "10000000-0000-4000-8000-000000000101"
	unlockActivationID = "30000000-0000-4000-8000-000000000101"
	unlockSigningKid   = "adelpos-test-fixture-a"
)

var (
	// unlockIssuedAt es la emisión de los desbloqueos de prueba; la hora local de la importación va 5 minutos después.
	unlockIssuedAt = time.Date(2026, 11, 30, 18, 0, 0, 0, time.UTC)
	// unlockFuture es la fecha adelantada que tuvo la computadora: la última hora confiable quedó ahí.
	unlockFuture = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
)

// unlockContent es el contenido de un desbloqueo para la instalación A y su licencia, con cambios (nil quita el campo).
func (h *harness) unlockContent(unlockID string, changes map[string]any) []byte {
	h.t.Helper()
	installation := h.fixtures.installations["installation-fixture-a"]
	content := map[string]any{
		"schema_version":          "1.1",
		"product_id":              ProductID,
		"environment":             "test",
		"unlock_id":               unlockID,
		"license_id":              unlockLicenseID,
		"activation_id":           unlockActivationID,
		"server_id":               installation.ServerID,
		"installation_public_key": installation.PublicKey,
		"issued_at":               unlockIssuedAt.Format("2006-01-02T15:04:05.000000Z"),
		"expires_at":              unlockIssuedAt.Add(24 * time.Hour).Format("2006-01-02T15:04:05.000000Z"),
	}
	for key, value := range changes {
		if value == nil {
			delete(content, key)
		} else {
			content[key] = value
		}
	}
	body, err := json.Marshal(content)
	if err != nil {
		h.t.Fatal(err)
	}
	return body
}

// signUnlock firma un desbloqueo de prueba con la llave de confianza de los archivos de prueba.
func (h *harness) signUnlock(unlockID string, changes map[string]any) string {
	h.t.Helper()
	return signUnlockFixture(unlockSigningKid, h.fixtures.signingKeys[unlockSigningKid], h.unlockContent(unlockID, changes))
}

// unlockHarness es una instalación con la licencia aceptada cuya última hora confiable quedó adelantada (la computadora
// tuvo la fecha en el futuro) y cuyo reloj ya está corregido: «Hora no confiable», como en la §9.3.
func unlockHarness(t *testing.T) (*harness, *Manager) {
	t.Helper()
	h := newHarness(t)
	manager := h.start()
	h.accept(manager, unlockLicenseName)
	h.clock.set(unlockFuture.Format(time.RFC3339))
	manager.tick(context.Background())
	h.clock.set("2026-11-30T18:05:00Z")
	if !manager.Clock().Blocked || !manager.TrustedTime().Equal(unlockFuture) || !h.database.trustedCopy().Equal(unlockFuture) {
		t.Fatalf("preparación: la hora confiable quedó adelantada en las dos copias: %s %s", manager.TrustedTime(),
			h.database.trustedCopy())
	}
	return h, manager
}

// requireUnlockReason comprueba un rechazo agrupado (y su motivo exacto, si se da).
func requireUnlockReason(t *testing.T, err error, reason, code string) *UnlockError {
	t.Helper()
	var rejected *UnlockError
	if !errors.As(err, &rejected) || rejected.Reason != reason || (code != "" && rejected.Code != code) {
		t.Fatalf("se esperaba el rechazo %s (%s) y resultó %v", reason, code, err)
	}
	return rejected
}

// requireUnchanged comprueba que un rechazo o una falla no cambió nada: la hora en las dos copias, el bloqueo y los
// usados de las dos copias.
func requireUnchanged(t *testing.T, h *harness, manager *Manager, unlockID string) {
	t.Helper()
	if !manager.TrustedTime().Equal(unlockFuture) || !manager.Clock().Blocked {
		t.Fatalf("la hora confiable cambió: %s", manager.TrustedTime())
	}
	if !h.database.trustedCopy().Equal(unlockFuture) {
		t.Fatalf("la copia de la base cambió: %s", h.database.trustedCopy())
	}
	state := h.readState()
	if !state.TrustedTime.Equal(unlockFuture) || len(state.UsedUnlocks) != 0 || h.database.usedInDatabase(unlockID) {
		t.Fatalf("estado.json o la base cambiaron: %+v", state)
	}
}

// --- Pruebas -------------------------------------------------------------------------------------------------------

// Un desbloqueo válido: la hora confiable pasa a su issued_at aunque sea menor, en las dos copias y con la fuente
// support_unlock (D-3); el bloqueo se quita en ese momento; el unlock_id queda usado en las dos copias (D-4). El mismo
// archivo ya no se acepta: tampoco tras reiniciar, con estado.json borrado (manda la base) ni con un respaldo viejo de la
// base (manda estado.json).
func TestAcceptUnlockReplacesTheTrustedTimeOnce(t *testing.T) {
	h, manager := unlockHarness(t)
	const unlockID = "77777777-7777-4777-8777-000000000001"
	file := h.signUnlock(unlockID, nil)

	checked, err := manager.CheckUnlock(file)
	if err != nil || checked.Unlock.UnlockID != unlockID || !checked.NewTrustedTime.Equal(unlockIssuedAt) {
		t.Fatalf("comprobación: %+v %v", checked, err)
	}
	requireUnchanged(t, h, manager, unlockID)

	// Con espacios, saltos de línea y la marca de orden de bytes de un editor, como un .lic.
	result, err := manager.AcceptUnlock("\ufeff  " + file + "\n")
	if err != nil {
		t.Fatalf("desbloqueo válido: %v", err)
	}
	if !result.PreviousTrustedTime.Equal(unlockFuture) || !result.NewTrustedTime.Equal(unlockIssuedAt) ||
		result.Unlock.Kid != unlockSigningKid || result.Unlock.SHA256 == "" ||
		!result.LocalTime.Equal(time.Date(2026, 11, 30, 18, 5, 0, 0, time.UTC)) {
		t.Fatalf("resultado: %+v", result)
	}
	if !manager.TrustedTime().Equal(unlockIssuedAt) || manager.Clock().Blocked {
		t.Fatalf("la hora baja y el bloqueo se quita: %s %+v", manager.TrustedTime(), manager.Clock())
	}
	state := h.readState()
	record, used := state.UsedUnlocks[unlockID]
	if !state.TrustedTime.Equal(unlockIssuedAt) || state.TrustedSource != string(ReplaceBySupportUnlock) || !used ||
		record.PreviousTrustedTime == nil || !record.PreviousTrustedTime.Equal(unlockFuture) ||
		!record.IssuedAt.Equal(unlockIssuedAt) || record.LicenseID != unlockLicenseID {
		t.Fatalf("estado.json: %+v", state)
	}
	if !h.database.trustedCopy().Equal(unlockIssuedAt) || h.database.trusted.Source != string(ReplaceBySupportUnlock) ||
		!h.database.usedInDatabase(unlockID) {
		t.Fatalf("copia de la base: %+v", h.database.trusted)
	}
	// La licencia no cambia.
	if status := manager.Status(); status.State != StateActive || status.LicenseID != record.LicenseID {
		t.Fatalf("el desbloqueo no cambia la licencia: %+v", status)
	}

	// El mismo archivo otra vez: ya usado, sin cambiar nada.
	h.clock.set("2026-11-30T19:00:00Z")
	manager.tick(context.Background())
	if _, err := manager.AcceptUnlock(file); err == nil {
		t.Fatal("el mismo archivo dos veces")
	} else {
		rejected := requireUnlockReason(t, err, UnlockReasonUsed, ErrUnlockReused)
		if rejected.Unlock == nil || rejected.Unlock.UnlockID != unlockID {
			t.Fatalf("el rechazo lleva el contenido para la auditoría: %+v", rejected)
		}
	}
	if !manager.TrustedTime().Equal(time.Date(2026, 11, 30, 19, 0, 0, 0, time.UTC)) {
		t.Fatalf("el rechazo no baja la hora: %s", manager.TrustedTime())
	}

	// Tras reiniciar.
	restarted := h.start()
	_, err = restarted.AcceptUnlock(file)
	requireUnlockReason(t, err, UnlockReasonUsed, ErrUnlockReused)

	// Con estado.json borrado: manda la copia de la base, y al arrancar estado.json la vuelve a tener.
	if err := os.Remove(filepath.Join(h.directory, stateFileName)); err != nil {
		t.Fatal(err)
	}
	restarted = h.start()
	_, err = restarted.AcceptUnlock(file)
	requireUnlockReason(t, err, UnlockReasonUsed, ErrUnlockReused)
	if _, used := h.readState().UsedUnlocks[unlockID]; !used {
		t.Fatal("al arrancar, estado.json recupera los usados de la base")
	}

	// Con un respaldo viejo de la base (sin la fila): manda estado.json, y Flush vuelve a copiar la fila.
	h.database.forgetUnlocks()
	restarted = h.start()
	_, err = restarted.AcceptUnlock(file)
	requireUnlockReason(t, err, UnlockReasonUsed, ErrUnlockReused)
	if err := restarted.Flush(); err != nil {
		t.Fatal(err)
	}
	if !h.database.usedInDatabase(unlockID) {
		t.Fatal("la copia de la base se completa desde estado.json")
	}
}

// Cada rechazo con su motivo agrupado (L2-D8) y sin cambiar nada: otra computadora, otra licencia o activación, vencido,
// antes de corregir el reloj, alterado, llave no confiable, contenido de más, de otro entorno, una licencia o un texto
// que no es un archivo de desbloqueo, y la respuesta de la herramienta de soporte de la L1.
func TestAcceptUnlockRejections(t *testing.T) {
	h, manager := unlockHarness(t)
	const unlockID = "77777777-7777-4777-8777-000000000002"
	other := h.fixtures.installations["installation-fixture-b"]
	valid := h.signUnlock(unlockID, nil)
	parts := strings.Split(valid, ".")
	altered := parts[0] + "." + encodeBase64URL(h.unlockContent(unlockID, map[string]any{
		"issued_at": unlockFuture.Format("2006-01-02T15:04:05.000000Z")})) + "." + parts[2]
	_, untrustedKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	oldSupportResponse, _ := json.Marshal(map[string]string{
		"schema_version": "1.0", "product_id": ProductID, "environment": "test", "installation_tag": "0123456789",
		"request_nonce": "abcdef0123", "request_code": "0123-4567-89AB-CDEF-GHJK-MNPQ",
		"new_trusted_time": "2026-11-30T18:00:00Z", "issued_at": "2026-11-30T18:00:00Z",
	})
	cases := []struct {
		name   string
		file   string
		reason string
		code   string
	}{
		{"otra computadora", h.signUnlock(unlockID, map[string]any{"server_id": other.ServerID,
			"installation_public_key": other.PublicKey}), UnlockReasonOtherInstallation, ErrOtherInstallation},
		{"otra licencia", h.signUnlock(unlockID, map[string]any{"license_id": "10000000-0000-4000-8000-000000000999"}),
			UnlockReasonOtherLicense, ErrOtherActivation},
		{"otra activación", h.signUnlock(unlockID, map[string]any{"activation_id": "30000000-0000-4000-8000-000000000999"}),
			UnlockReasonOtherLicense, ErrOtherActivation},
		{"alterado", altered, UnlockReasonAltered, ErrInvalidSignature},
		{"llave no confiable", signUnlockFixture("adelpos-test-no-confiable", untrustedKey, h.unlockContent(unlockID, nil)),
			UnlockReasonUntrustedKey, ErrUnknownKid},
		{"campo de más", h.signUnlock(unlockID, map[string]any{"motivo": "reloj adelantado"}), UnlockReasonAltered,
			ErrInvalidContent},
		{"sin un campo", h.signUnlock(unlockID, map[string]any{"expires_at": nil}), UnlockReasonAltered, ErrInvalidContent},
		{"otro entorno", h.signUnlock(unlockID, map[string]any{"environment": "production"}), UnlockReasonUntrustedKey,
			ErrEnvironment},
		{"una licencia", h.jws(unlockLicenseName), UnlockReasonAltered, ErrInvalidHeader},
		{"un texto cualquiera", "no es un archivo de desbloqueo", UnlockReasonAltered, ErrMalformed},
		{"vacío", " \n ", UnlockReasonAltered, ErrMalformed},
		{"demasiado grande", strings.Repeat("a", maxUnlockFile+1), UnlockReasonAltered, ErrMalformed},
		// Lo que producía la herramienta de soporte de la L1: el código de solicitud y la respuesta firmada con su llave
		// (su kid no es una llave de licencias) o, aunque alguien la firmara con una de licencias, otro contenido.
		{"código de la L1", "0123-4567-89AB-CDEF-GHJK-MNPQ", UnlockReasonAltered, ErrMalformed},
		{"respuesta de la L1", signUnlockFixture("adelpos-soporte-development-20261123", untrustedKey, oldSupportResponse),
			UnlockReasonUntrustedKey, ErrUnknownKid},
		{"respuesta de la L1 con una llave de licencias", signUnlockFixture(unlockSigningKid,
			h.fixtures.signingKeys[unlockSigningKid], oldSupportResponse), UnlockReasonAltered, ErrInvalidContent},
	}
	for _, item := range cases {
		_, checkErr := manager.CheckUnlock(item.file)
		_, err := manager.AcceptUnlock(item.file)
		requireUnlockReason(t, checkErr, item.reason, item.code)
		rejected := requireUnlockReason(t, err, item.reason, item.code)
		// El contenido solo se lee para la auditoría si la firma es de confianza.
		if (rejected.Unlock != nil) != (item.reason == UnlockReasonOtherInstallation || item.reason == UnlockReasonOtherLicense ||
			item.code == ErrEnvironment) {
			t.Fatalf("%s: contenido para la auditoría %+v", item.name, rejected.Unlock)
		}
		requireUnchanged(t, h, manager, unlockID)
	}

	// La hora local fuera de [issued_at − 10 min, expires_at): primero se corrige el reloj; vence a las 24 horas.
	h.clock.set("2026-11-30T17:49:59Z")
	_, err = manager.AcceptUnlock(valid)
	requireUnlockReason(t, err, UnlockReasonNotYetValid, ErrUnlockNotYetValid)
	h.clock.set("2026-12-01T18:00:00Z")
	_, err = manager.AcceptUnlock(valid)
	requireUnlockReason(t, err, UnlockReasonExpired, ErrUnlockExpired)
	h.clock.set("2026-12-04T09:00:00Z")
	_, err = manager.AcceptUnlock(valid)
	requireUnlockReason(t, err, UnlockReasonExpired, ErrUnlockExpired)
	if !manager.TrustedTime().Equal(unlockFuture) || h.database.usedInDatabase(unlockID) || len(h.readState().UsedUnlocks) != 0 {
		t.Fatal("un archivo vencido o anticipado no cambia nada")
	}
	// En los dos extremos: issued_at − 10 minutos se acepta (y no queda bloqueado).
	h.clock.set("2026-11-30T17:50:00Z")
	if _, err := manager.AcceptUnlock(valid); err != nil || manager.Clock().Blocked {
		t.Fatalf("en issued_at − 10 minutos: %v %+v", err, manager.Clock())
	}
}

// Sin licencia aceptada no hay a qué aplicarlo: «sin licencia», aunque el archivo sea válido para esta computadora.
func TestAcceptUnlockWithoutLicense(t *testing.T) {
	h := newHarness(t)
	manager := h.start()
	h.clock.set("2026-11-30T18:05:00Z")
	_, err := manager.AcceptUnlock(h.signUnlock("77777777-7777-4777-8777-000000000003", nil))
	requireUnlockReason(t, err, UnlockReasonNotActivated, ErrOtherActivation)
	if len(h.readState().UsedUnlocks) != 0 {
		t.Fatal("no se guardó nada")
	}
}

// Una instalación copiada de otra computadora, sin la huella comprobada o sin identidad no acepta ninguno (D-14), aunque
// el archivo sea para su identidad y su licencia: la copia tendría las dos.
func TestAcceptUnlockOnlyInTheOriginalInstallation(t *testing.T) {
	h, manager := unlockHarness(t)
	file := h.signUnlock("77777777-7777-4777-8777-000000000004", nil)
	h.machine = machineOther
	copied := h.start()
	if _, err := copied.AcceptUnlock(file); !errors.Is(err, ErrCopiedInstallation) {
		t.Fatalf("instalación copiada: %v", err)
	}
	if _, err := copied.CheckUnlock(file); !errors.Is(err, ErrCopiedInstallation) {
		t.Fatalf("instalación copiada (comprobación): %v", err)
	}
	unverified := NewManager(Options{
		Directory: h.directory, Installation: &Installation{ServerID: h.fixtures.installations["installation-fixture-a"].ServerID,
			PublicKey: h.fixtures.installations["installation-fixture-a"].PublicKey},
		Trust: h.fixtures.testTrust(), Now: h.clock.now, Database: h.database, MachineRetryDelay: time.Millisecond,
		MachineID: func() (string, error) {
			return "", errors.New("sin huella")
		},
	})
	_ = unverified.Load(context.Background())
	if _, err := unverified.AcceptUnlock(file); !errors.Is(err, ErrMachineUnverified) {
		t.Fatalf("sin huella: %v", err)
	}
	withoutIdentity := NewManager(Options{Directory: h.directory, Trust: h.fixtures.testTrust(), Now: h.clock.now})
	_ = withoutIdentity.Load(context.Background())
	if _, err := withoutIdentity.AcceptUnlock(file); !errors.Is(err, ErrIdentityUnavailable) {
		t.Fatalf("sin identidad: %v", err)
	}
	h.machine = machineOriginal
	requireUnchanged(t, h, manager, "77777777-7777-4777-8777-000000000004")
}

// Si algo no se puede guardar, el archivo no se gasta sin bajar la hora ni la hora baja sin gastar el archivo:
//
//   - sin poder leer la copia de la base de los usados, no se acepta (no se sabría si ya se usó);
//   - sin poder bajar la copia de la hora en la base, no cambia nada;
//   - sin poder escribir la segunda copia del unlock_id, el desbloqueo queda aplicado y gastado (estado.json lo tiene) y
//     la copia se completa después.
//
// La falla de estado.json después de bajar la copia de la base está en unlockaccept_unix_test.go.
func TestAcceptUnlockIsNotSpentWhenNotSaved(t *testing.T) {
	h, manager := unlockHarness(t)
	const unlockID = "77777777-7777-4777-8777-000000000005"
	file := h.signUnlock(unlockID, nil)

	h.database.setUnlockFailures(errors.New("base caída"), nil)
	if _, err := manager.CheckUnlock(file); !errors.Is(err, ErrStateNotSaved) {
		t.Fatalf("comprobación sin la base: %v", err)
	}
	if _, err := manager.AcceptUnlock(file); !errors.Is(err, ErrStateNotSaved) {
		t.Fatalf("sin leer la base: %v", err)
	}
	requireUnchanged(t, h, manager, unlockID)

	h.database.setUnlockFailures(nil, nil)
	h.database.setCopyFail(errors.New("lock_timeout"))
	if _, err := manager.AcceptUnlock(file); !errors.Is(err, ErrStateNotSaved) {
		t.Fatalf("sin bajar la copia de la hora: %v", err)
	}
	h.database.setCopyFail(nil)
	requireUnchanged(t, h, manager, unlockID)

	// La segunda copia del unlock_id falla: queda aplicado y gastado.
	h.database.setUnlockFailures(nil, errors.New("base caída"))
	if _, err := manager.AcceptUnlock(file); err != nil {
		t.Fatalf("aplicado aunque falte la segunda copia: %v", err)
	}
	if manager.Clock().Blocked || h.database.usedInDatabase(unlockID) {
		t.Fatal("aplicado, sin la fila de la base todavía")
	}
	if _, used := h.readState().UsedUnlocks[unlockID]; !used {
		t.Fatal("estado.json lo tiene usado")
	}
	_, err := manager.AcceptUnlock(file)
	requireUnlockReason(t, err, UnlockReasonUsed, ErrUnlockReused)
	// Flush lo vuelve a intentar cada minuto.
	_ = manager.Flush()
	if h.database.usedInDatabase(unlockID) {
		t.Fatal("la base sigue caída")
	}
	h.database.setUnlockFailures(nil, nil)
	_ = manager.Flush()
	if !h.database.usedInDatabase(unlockID) {
		t.Fatal("Flush completa la segunda copia")
	}
}

// Dos importaciones del mismo archivo a la vez: se acepta una sola y la otra es «ya usado». La hora baja una vez.
func TestAcceptUnlockTwiceAtTheSameTime(t *testing.T) {
	h, manager := unlockHarness(t)
	const unlockID = "77777777-7777-4777-8777-000000000006"
	file := h.signUnlock(unlockID, nil)
	const attempts = 8
	results := make(chan error, attempts)
	var start sync.WaitGroup
	start.Add(1)
	for range attempts {
		go func() {
			start.Wait()
			_, err := manager.AcceptUnlock(file)
			results <- err
		}()
	}
	start.Done()
	accepted := 0
	for range attempts {
		err := <-results
		if err == nil {
			accepted++
			continue
		}
		requireUnlockReason(t, err, UnlockReasonUsed, ErrUnlockReused)
	}
	if accepted != 1 || !manager.TrustedTime().Equal(unlockIssuedAt) || !h.database.usedInDatabase(unlockID) {
		t.Fatalf("aceptados %d", accepted)
	}
}

// Un estado.json con un desbloqueo usado mal formado (editado a mano) se aparta como dañado, como cualquier otro campo
// inválido; la copia de la base sigue valiendo y vuelve a estado.json al arrancar.
func TestUsedUnlocksInTheStateAreValidated(t *testing.T) {
	h, manager := unlockHarness(t)
	const unlockID = "77777777-7777-4777-8777-000000000007"
	file := h.signUnlock(unlockID, nil)
	if _, err := manager.AcceptUnlock(file); err != nil {
		t.Fatal(err)
	}
	state := h.readState()
	state.UsedUnlocks["no-es-un-uuid"] = usedUnlockRecord{}
	h.writeState(state)
	restarted := h.start()
	matches, _ := filepath.Glob(filepath.Join(h.directory, stateFileName+".danado-*"))
	if len(matches) != 1 {
		t.Fatalf("estado.json dañado apartado: %v", matches)
	}
	if _, used := h.readState().UsedUnlocks[unlockID]; !used {
		t.Fatal("la copia de la base vuelve a estado.json")
	}
	_, err := restarted.AcceptUnlock(file)
	requireUnlockReason(t, err, UnlockReasonUsed, ErrUnlockReused)
}

// Los motivos exactos del verificador y su grupo (L2-D8).
func TestUnlockReasonGroups(t *testing.T) {
	groups := map[string]string{
		ErrInvalidSignature: UnlockReasonAltered, ErrMalformed: UnlockReasonAltered, ErrInvalidHeader: UnlockReasonAltered,
		ErrInvalidContent: UnlockReasonAltered, ErrIncompatibleSchema: UnlockReasonAltered, ErrOtherProduct: UnlockReasonAltered,
		ErrUnknownKid: UnlockReasonUntrustedKey, ErrEnvironment: UnlockReasonUntrustedKey,
		ErrOtherInstallation: UnlockReasonOtherInstallation, ErrOtherActivation: UnlockReasonOtherLicense,
		ErrUnlockReused: UnlockReasonUsed, ErrUnlockNotYetValid: UnlockReasonNotYetValid, ErrUnlockExpired: UnlockReasonExpired,
	}
	for code, reason := range groups {
		if got := unlockReason(code, true); got != reason {
			t.Errorf("%s: %s", code, got)
		}
	}
	if unlockReason(ErrOtherActivation, false) != UnlockReasonNotActivated {
		t.Error("sin licencia")
	}
}
