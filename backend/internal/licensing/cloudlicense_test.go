package licensing_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa N1, Fase E: la licencia que se entrega a la nube es la vigente del gestor (nunca vigente.lic), y cada revisión
// nueva aceptada avisa, sin bloquear, para que el trabajo de envío la entregue en su ciclo.
func TestCloudLicenseIsTheManagersCurrentLicense(t *testing.T) {
	fixture := licensingtest.New(t, nil)
	manager := fixture.Start()
	if _, ok := manager.CloudLicense(); ok {
		t.Fatal("sin licencia no hay nada que entregar")
	}
	notices := 0
	manager.OnLicenseAccepted(func() {
		notices++
	})
	manager.OnLicenseAccepted(nil)

	first := fixture.Sign(licensingtest.Perpetual(1, 1, 0))
	if _, err := manager.Accept(first); err != nil {
		t.Fatal(err)
	}
	current, ok := manager.CloudLicense()
	digest := sha256.Sum256([]byte(first))
	if !ok || current.JWS != first || current.SHA256 != hex.EncodeToString(digest[:]) || current.Revision != 1 ||
		current.LicenseID != licensingtest.LicenseID || current.Environment != "test" {
		t.Fatalf("licencia vigente: %+v %v", current, ok)
	}
	if notices != 1 {
		t.Fatalf("avisos tras la primera licencia: %d", notices)
	}
	// La misma licencia otra vez (un reintento) no avisa; una rechazada tampoco.
	if _, err := manager.Accept(first); err != nil || notices != 1 {
		t.Fatalf("la misma licencia: %v %d", err, notices)
	}
	if _, err := manager.Accept("no.es.licencia"); err == nil || notices != 1 {
		t.Fatalf("una licencia rechazada: %v %d", err, notices)
	}
	// Una revisión nueva, por un archivo .lic (ImportLicense también pasa por Accept), avisa.
	second := fixture.Sign(licensingtest.Perpetual(2, 2, 1))
	if _, err := manager.ImportLicense(second); err != nil {
		t.Fatal(err)
	}
	if current, _ := manager.CloudLicense(); current.JWS != second || current.Revision != 2 || notices != 2 {
		t.Fatalf("revisión nueva: %+v %d", current, notices)
	}

	// vigente.lic es solo una copia para soporte: si alguien la cambia, lo que se entrega sigue siendo la del gestor.
	if err := os.WriteFile(filepath.Join(fixture.Directory, "vigente.lic"), []byte(first), 0600); err != nil {
		t.Fatal(err)
	}
	if current, _ := manager.CloudLicense(); current.JWS != second {
		t.Fatal("la licencia para la nube se leyó de vigente.lic")
	}

	// Una carpeta copiada a otra computadora ignora su licencia: no se entrega nada.
	fixture.SetMachine(licensingtest.OtherMachineID)
	copied := fixture.Start()
	if _, ok := copied.CloudLicense(); ok {
		t.Fatal("una instalación copiada no entrega su licencia")
	}
	if status := copied.Status(); !status.Copied || status.State == licensing.StateActive {
		t.Fatalf("la copia: %+v", status)
	}
}
