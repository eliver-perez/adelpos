package client

import (
	"errors"
	"testing"
)

// Revisión N2, R-5: con AllowRemote, dentro de una prueba de Go, client.New solo acepta loopback o 0.0.0.0 (también la
// dirección de la compilación queda negada, sin conectarse); un servidor de verdad («serve», el servicio: no es una
// prueba de Go) puede usar cualquiera, como la Fase D contra la nube de pruebas real. Solo arma clientes: ninguna
// petición sale (por eso está en la lista de TestNoAutomatedTestEnablesTheRealCloud).
func TestAllowRemoteInsideGoTests(t *testing.T) {
	if !insideGoTest() {
		t.Fatal("testing.Testing() debería ser verdadero en una prueba")
	}
	previous := insideGoTest
	t.Cleanup(func() { insideGoTest = previous })
	addresses := map[string]bool{
		// Dirección → se acepta dentro de una prueba.
		"https://192.0.2.10/api/v1":       false,
		"https://nube.example/api/v1":     false,
		"https://127.0.0.1.nip.io/api/v1": false,
		"https://127.0.0.1:9/api/v1":      true,
		"https://localhost:9/api/v1":      true,
		"https://[::1]:9/api/v1":          true,
		"https://0.0.0.0:9/api/v1":        true,
		"https://[::]:9/api/v1":           true,
	}
	// La de la compilación (la nube de pruebas real en desarrollo; la de producción no trae ninguna).
	if compiled, err := NormalizeBaseURL(""); err == nil {
		addresses[compiled] = false
	}
	for _, inside := range []bool{true, false} {
		insideGoTest = func() bool { return inside }
		for address, acceptedInside := range addresses {
			api := New(Options{BaseURL: address, Environment: "test", TestMode: true, AllowRemote: true})
			accepted := api.problem == nil
			if want := acceptedInside || !inside; accepted != want {
				t.Errorf("dentro de una prueba %v, %s: aceptada %v, se esperaba %v (%v)", inside, address, accepted, want, api.problem)
			}
			if !accepted && api.problem.Reason != ReasonRemoteNotAllowed {
				t.Errorf("%s: %v", address, api.problem)
			}
		}
	}
	insideGoTest = previous
	// Sin AllowRemote, test_mode sigue igual: solo loopback (0.0.0.0 tampoco).
	if api := New(Options{BaseURL: "https://0.0.0.0:9/api/v1", Environment: "test", TestMode: true}); api.problem == nil ||
		api.problem.Reason != ReasonRemoteNotAllowed {
		t.Fatalf("0.0.0.0 sin AllowRemote: %v", api.problem)
	}
	// El control de la conexión dentro de una prueba: loopback o 0.0.0.0, ya resueltos.
	for address, allowed := range map[string]bool{
		"127.0.0.1:443": true, "[::1]:443": true, "0.0.0.0:443": true, "[::]:443": true,
		"192.0.2.10:443": false, "10.0.0.1:443": false, "sin-puerto": false,
	} {
		err := loopbackOrUnspecifiedOnly("tcp", address, nil)
		if (err == nil) != allowed || (err != nil && !errors.Is(err, errRemoteNotAllowed)) {
			t.Errorf("conexión a %s: %v", address, err)
		}
	}
}
