//go:build integration

package operations_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
	"local/ad-el-pos/server/internal/payments"
)

// Revisión independiente R2 de la etapa L1 (la protección de la hora; ver docs/ETAPA_L1_AVANCE.md). El nombre
// «…Defect…» es el de la prueba que reprodujo el hallazgo; desde su corrección comprueba lo correcto.
//
// Hallazgo R2-1 (corregido en la L1): «Comprobar la hora con internet» (§6.3 de la L1) y el desbloqueo de soporte
// (§6.4) bajaban la última hora confiable en identity/licencia/estado.json antes de confirmar su auditoría; si la
// petición fallaba después (aquí: la inserción en audit_events espera un lock y se agota el plazo), la hora quedaba baja
// sin auditoría, la persona veía un error y la respuesta de soporte quedaba gastada. La corrección: la baja y su auditoría
// son una sola cosa (primero la auditoría en su transacción corta, después la baja; ver license_clock.go).
//
// Etapa L2: ya no queda ninguna de esas dos bajas. «Comprobar la hora con internet» solo compara y avisa (Fase C, D-9),
// así que la subprueba de abajo comprueba que, con la auditoría bloqueada, la hora no cambia ni al fallar ni al
// reintentar. El desbloqueo de soporte se retiró (Fase R) y su subprueba se fue con él; lo equivalente para el archivo
// .unlock (auditoría antes de aplicar, una falla al guardar que no gasta el archivo) está en las pruebas de la Fase B:
// administration/license_unlock_acceptance_test.go y licensing/unlockaccept_test.go.
func TestReviewR2DefectClockLoweringIsNotAtomicWithItsAudit(t *testing.T) {
	resetStage9GDatabase(t)
	fixture := &licenseGateFixture{restaurantFixture: newFixture(t)}
	fixture.seedCatalog(t)
	for _, method := range decodeResponse[[]payments.Method](t, fixture.adminCall(t, "GET", "payments/methods", nil, 200)) {
		if method.Code != nil && *method.Code == "cash" {
			fixture.cash = method.ID
		}
	}
	fixture.clock = licensingtest.NewClock(time.Now().UTC().Truncate(time.Second))
	fixture.licenses = licensingtest.New(t, fixture.clock)
	fixture.licenses.Database = licensing.PoolProbe{Pool: fixture.pool}
	fixture.manager = fixture.licenses.Start()
	fixture.use(fixture.manager)
	fixture.licenses.Accept(fixture.manager, licensingtest.Perpetual(3, 3, 3))

	// sendWhileAuditIsLocked hace la petición por la API v1 (ServeHTTP, con su plazo de 10 s) mientras otra conexión tiene
	// app.audit_events en modo EXCLUSIVE: las lecturas siguen, pero ninguna inserción en la auditoría termina antes de que
	// se agote el plazo (el de la petición, o el de la transacción corta de la auditoría donde la comprobación con
	// internet ya corre fuera de la petición). Devuelve la respuesta que vio la persona.
	sendWhileAuditIsLocked := func(t *testing.T, route string, body any) licenseReply {
		t.Helper()
		locker, err := fixture.pool.Begin(fixture.ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer locker.Rollback(context.Background())
		if _, err := locker.Exec(fixture.ctx, "LOCK TABLE app.audit_events IN EXCLUSIVE MODE"); err != nil {
			t.Fatal(err)
		}
		return fixture.send("POST", route, body)
	}

	// Etapa L2, Fase C (D-9): «Comprobar la hora con internet» ya no baja la hora confiable, así que R2-1 ya no le aplica.
	// Lo que queda de la prueba: aunque la auditoría no se pueda escribir, la hora no cambia, ni al fallar ni al
	// reintentar, y la subprueba siguiente parte con el reloj después de la última actividad.
	t.Run("§6.3: con la auditoría bloqueada la petición falla y la hora confiable no cambia", func(t *testing.T) {
		// La fecha saltó dos días al futuro, se registró actividad con esa fecha y después se corrigió el reloj.
		real := fixture.clock.Now()
		fixture.clock.Set(real.Add(48 * time.Hour))
		fixture.allowed(t, "POST", "catalog/categories", map[string]any{"name": "R2 futuro", "active": true}, 200)
		future := fixture.manager.TrustedTime()
		// Las operaciones con fecha se guardan cada minuto: aquí, en el momento, para comparar también estado.json.
		if err := fixture.manager.Flush(); err != nil {
			t.Fatal(err)
		}
		fixture.clock.Set(real)
		if !fixture.manager.Clock().Blocked {
			t.Fatal("preparación: el reloj corregido debía quedar bloqueado")
		}
		server := &serverClock{instant: real.Add(time.Minute)}
		fixture.service.LicenseServerClock = server
		defer func() { fixture.service.LicenseServerClock = nil }()

		failed := sendWhileAuditIsLocked(t, "license/time-check", map[string]any{})
		if failed.status == 200 {
			t.Fatalf("preparación: con la auditoría bloqueada la petición debía fallar: %s", failed.body)
		}
		if !fixture.manager.TrustedTime().Equal(future) || !fixture.licenses.Start().TrustedTime().Equal(future) {
			t.Fatalf("la petición falló y la hora confiable no cambió: en memoria %s, en estado.json %s",
				fixture.manager.TrustedTime().Format(time.RFC3339), fixture.licenses.Start().TrustedTime().Format(time.RFC3339))
		}
		retry := fixture.send("POST", "license/time-check", map[string]any{})
		if retry.status != 200 || !strings.Contains(string(retry.body), `"unlock_required":true`) ||
			!fixture.manager.TrustedTime().Equal(future) || !fixture.licenses.Start().TrustedTime().Equal(future) {
			t.Fatalf("al reintentar, solo avisa: %d %s", retry.status, retry.body)
		}
		// Sin el archivo de desbloqueo, la subprueba siguiente parte con el reloj después de la última actividad.
		fixture.clock.Set(future.Add(time.Minute))
	})
}
