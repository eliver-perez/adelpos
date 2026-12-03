package licensing

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Etapa L2, Fase R (especificación §2.2 y §7): el desbloqueo de soporte de la L1 se retiró. Un código o una respuesta de
// la herramienta vieja ya no se acepta en ninguna versión nueva, lo que ya hay guardado de él se sigue leyendo sin
// error, y ni la herramienta ni su llave pública vuelven al código ni al servidor compilado.

// oldSupportKid es el `kid` de la llave pública de soporte de desarrollo que llevaba la L1. Las pruebas firman con una
// llave propia, nunca con la privada de ~/.adel-pos-dev/soporte.
const oldSupportKid = "adelpos-soporte-development-20261123"

// oldSupportResponse arma una respuesta del desbloqueo de soporte retirado con su formato exacto (L1-D19): el
// encabezado {"alg":"EdDSA","kid":…,"typ":"adelpos-unlock+jws"} y el contenido de la §6.4 de la L1, firmada con la
// llave que se le pase.
func oldSupportResponse(t *testing.T, private ed25519.PrivateKey, kid, serverID string, newTrusted time.Time) string {
	t.Helper()
	tag := sha256.Sum256([]byte("ADELPOS-SOPORTE-V1\n" + serverID))
	content, err := json.Marshal(map[string]string{
		"schema_version": "1.0", "product_id": ProductID, "environment": BuildEnvironment,
		"installation_tag": hex.EncodeToString(tag[:5]), "request_nonce": "0102030405",
		"request_code": "10G2-0G40-C0A0-0000-0000-0000", "new_trusted_time": newTrusted.UTC().Format(time.RFC3339),
		"issued_at": newTrusted.UTC().Format(time.RFC3339),
	})
	if err != nil {
		t.Fatal(err)
	}
	kidJSON, _ := json.Marshal(kid)
	header := encodeBase64URL([]byte(`{"alg":"EdDSA","kid":` + string(kidJSON) + `,"typ":"adelpos-unlock+jws"}`))
	body := encodeBase64URL(content)
	return header + "." + body + "." + encodeBase64URL(ed25519.Sign(private, []byte(header+"."+body)))
}

// Una respuesta de la herramienta vieja, con el reloj bloqueado, firmada con una llave de soporte de prueba o con la
// llave de licencias de prueba (su `kid` sí es de confianza), no se acepta como licencia (Accept ni importar un .lic):
// la última hora confiable, el bloqueo, la licencia y estado.json no cambian. Las rutas que la aceptaban ya no existen
// (lo comprueban las pruebas de integración de administration y operations, con 404).
func TestOldSupportResponseUnlocksNothing(t *testing.T) {
	h, manager := blockedHarness(t)
	_, supportKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	licenseKid := "adelpos-test-fixture-a"
	licenseKey, known := h.fixtures.signingKeys[licenseKid]
	if !known {
		t.Fatalf("no existe la llave de prueba %s", licenseKid)
	}
	serverID := h.fixtures.installations["installation-fixture-a"].ServerID
	now := h.clock.now()
	responses := map[string]string{
		"con una llave de soporte de prueba":  oldSupportResponse(t, supportKey, oldSupportKid, serverID, now),
		"con la llave de licencias de prueba": oldSupportResponse(t, licenseKey, licenseKid, serverID, now),
	}
	trusted := manager.TrustedTime()
	state, licenseFile := h.readState(), h.licenseFile()
	if !manager.Clock().Blocked {
		t.Fatal("preparación: el reloj debía estar bloqueado")
	}
	for name, response := range responses {
		for _, attempt := range []func() error{
			func() error { _, err := manager.Accept(response); return err },
			func() error { _, err := manager.ImportLicense(response + "\n"); return err },
		} {
			var rejected *VerifyError
			if err := attempt(); !errors.As(err, &rejected) {
				t.Fatalf("%s: debía rechazarse como licencia y resultó %v", name, err)
			}
		}
		if !manager.TrustedTime().Equal(trusted) || !manager.Clock().Blocked {
			t.Fatalf("%s: cambió la hora confiable (%s) o quitó el bloqueo", name, manager.TrustedTime())
		}
	}
	after := h.readState()
	if after.License != state.License || !after.TrustedTime.Equal(*state.TrustedTime) || h.licenseFile() != licenseFile {
		t.Fatal("una respuesta de la herramienta vieja cambió estado.json o vigente.lic")
	}
	if restarted := h.start(); !restarted.Clock().Blocked || !restarted.TrustedTime().Equal(trusted) {
		t.Fatal("después de reiniciar sigue igual: bloqueado y con la misma hora confiable")
	}
}

// Una instalación que tenía una solicitud de desbloqueo pendiente (la clave support_unlock de estado.json) arranca sin
// error y con su licencia y su hora; la clave ya no se escribe: desaparece con la siguiente escritura.
func TestOldSupportStateIsStillRead(t *testing.T) {
	h := newHarness(t)
	manager := h.start()
	h.accept(manager, "perpetual-0-months")
	if err := manager.Flush(); err != nil {
		t.Fatal(err)
	}
	filename := filepath.Join(h.directory, stateFileName)
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]any
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	saved["support_unlock"] = map[string]any{
		"pending": map[string]any{"code": "10G2-0G40-C0A0-0000-0000-0000", "nonce": "0102030405",
			"created_at": "2026-11-21T11:00:00Z", "last_trusted_time": "2026-11-25T12:00:00Z"},
		"used_nonces": []string{"0a0b0c0d0e"},
	}
	edited, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, edited, 0600); err != nil {
		t.Fatal(err)
	}
	trusted := manager.TrustedTime()

	restarted := h.start()
	status := restarted.Status()
	if !status.HasLicense() || status.State != StateActive || !restarted.TrustedTime().Equal(trusted) {
		t.Fatalf("el estado con la solicitud vieja debía leerse completo: %+v, hora %s", status, restarted.TrustedTime())
	}
	if damaged, _ := filepath.Glob(filename + ".danado-*"); len(damaged) != 0 {
		t.Fatalf("el estado con la solicitud vieja se apartó como dañado: %v", damaged)
	}
	h.clock.set("2026-11-21T13:00:00Z")
	restarted.ObserveTime(h.clock.now(), TimeFromServer)
	raw, err = os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("support_unlock")) || !restarted.TrustedTime().Equal(h.clock.now()) {
		t.Fatalf("después de escribir, la solicitud vieja ya no está en estado.json:\n%s", raw)
	}
}

// La herramienta, su llave pública y sus rutas no vuelven: ni en el código que se compila o se embebe (todo lo que no es
// prueba en backend/), ni en el escritorio, los scripts o la configuración, ni en el servidor compilado. Es la misma
// comprobación que la Fase G hace sobre el .pkg (strings del servidor dentro de la aplicación).
func TestRetiredSupportToolLeavesNoTrace(t *testing.T) {
	repository := filepath.Join("..", "..", "..")
	for _, gone := range []string{"tools/soporte-desbloqueo", "backend/cmd/soporte-desbloqueo"} {
		if _, err := os.Stat(filepath.Join(repository, gone)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s volvió a aparecer", gone)
		}
	}
	for _, pattern := range []string{"config/licencias/soporte-*", "backend/internal/licensing/soporte-*"} {
		if found, _ := filepath.Glob(filepath.Join(repository, pattern)); len(found) != 0 {
			t.Errorf("volvió una llave de soporte: %v", found)
		}
	}
	// Lo que identifica a la herramienta y a su llave. Las rutas, entre comillas: así solo cuenta una ruta en el código.
	forbidden := []string{
		"adelpos-soporte-", "k4dgb1b8apc8QfDQparWJ2ZgZOxjmE_CNUvj64hwb5c", "soporte-desbloqueo", "ADELPOS-SOPORTE-V1",
		`license/support-request"`, `license/support-unlock"`, `license/support-request'`, `license/support-unlock'`,
		"license_support_request", "license_support_unlock", ".desbloqueo", "soporte-development.pub", "soporte-production.pub",
		"SupportTrust", "SignSupportResponse", "ParseSupportCode", "EncodeSupportPublicKey", "SupportKey",
	}
	skipped := map[string]bool{"node_modules": true, "target": true, "dist": true, "gen": true, ".cache": true}
	scanned := 0
	for _, folder := range []string{
		"backend", "config", "scripts", "ops", "desktop/src", "desktop/e2e", "desktop/src-tauri/src",
		"desktop/src-tauri/permissions", "desktop/src-tauri/capabilities", "desktop/src-tauri/build.rs",
	} {
		err := filepath.WalkDir(filepath.Join(repository, folder), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if skipped[entry.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			// Las pruebas sí pueden nombrarlos (por ejemplo, esta y las que fabrican una respuesta vieja para comprobar
			// que se rechaza).
			name := entry.Name()
			if !entry.Type().IsRegular() || strings.HasSuffix(name, "_test.go") || strings.Contains(name, ".test.") {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			scanned++
			for _, text := range forbidden {
				if bytes.Contains(raw, []byte(text)) {
					t.Errorf("%s nombra %q del desbloqueo de soporte retirado", path, text)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("%s: %v", folder, err)
		}
	}
	if scanned < 500 {
		t.Fatalf("solo se revisaron %d archivos: la búsqueda no encontró el repositorio", scanned)
	}
	if raw, err := os.ReadFile(filepath.Join(repository, "scripts", "sync-metadata.mjs")); err != nil ||
		bytes.Contains(raw, []byte("soporte-")) {
		t.Errorf("sync-metadata.mjs vuelve a copiar llaves de soporte (%v)", err)
	}

	// El servidor compilado, como el que va en el .pkg (build-macos-pkg.sh: go build -trimpath ./cmd/ad-el-pos-server).
	if testing.Short() {
		t.Skip("compila el servidor")
	}
	goBinary := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		goBinary += ".exe"
	}
	if _, err := os.Stat(goBinary); err != nil {
		t.Skipf("no está el compilador de Go: %v", err)
	}
	server := filepath.Join(t.TempDir(), "ad-el-pos-server")
	command := exec.Command(goBinary, "build", "-trimpath", "-o", server, "./cmd/ad-el-pos-server")
	command.Dir = filepath.Join("..", "..")
	command.Env = os.Environ()
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("no se pudo compilar el servidor: %v\n%s", err, output)
	}
	binary, err := os.ReadFile(server)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"adelpos-soporte", "k4dgb1b8apc8QfDQparWJ2ZgZOxjmE_CNUvj64hwb5c", "soporte-desbloqueo",
		"ADELPOS-SOPORTE-V1", "license/support-request", "license/support-unlock", "SUPPORT_UNLOCK_INVALID"} {
		if bytes.Contains(binary, []byte(text)) {
			t.Errorf("el servidor compilado lleva %q del desbloqueo de soporte retirado", text)
		}
	}
}
