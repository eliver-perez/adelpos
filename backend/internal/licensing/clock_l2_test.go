package licensing

import (
	"context"
	"testing"
	"time"
)

// Pruebas de la etapa L2, Fase C (la hora: `server_time` solo como aviso; L2-D1, D-5 y D-9) que necesitan el gestor por
// dentro. Las del cliente en línea están en client_time_test.go.

// Una instalación que bajó su hora con «Comprobar la hora con internet» de la L1 conserva lo que tiene (especificación
// §3; D16 de la Fase 0): la hora y su fuente internet_check se leen de las dos copias sin reescribirlas, la semilla de la
// auditoría no la vuelve a subir aunque la base tenga la actividad que quedó en el futuro antes de la corrección, y
// después sube como siempre con el reloj local.
func TestL2LegacyInternetCheckTimeIsKept(t *testing.T) {
	h := newHarness(t)
	manager := h.start()
	h.accept(manager, "perpetual-0-months")
	if err := manager.Flush(); err != nil {
		t.Fatal(err)
	}

	// Lo que dejó la §6.3 de la L1 en las dos copias.
	lowered := time.Date(2026, 11, 21, 11, 59, 0, 0, time.UTC)
	state := h.readState()
	state.TrustedTime = &lowered
	state.TrustedSource = legacyInternetCheckSource
	h.writeState(state)
	h.database.mutex.Lock()
	h.database.trusted = &TrustedCopy{Time: lowered, Source: legacyInternetCheckSource}
	h.database.latest = lowered.Add(48 * time.Hour)
	writes := h.database.copyWrites
	h.database.mutex.Unlock()

	restarted := h.start()
	if !restarted.TrustedTime().Equal(lowered) || restarted.Clock().Blocked {
		t.Fatalf("la hora que bajó la L1 se conserva y no bloquea: %s", restarted.TrustedTime())
	}
	if err := restarted.Flush(); err != nil {
		t.Fatal(err)
	}
	saved := h.readState()
	if saved.TrustedTime == nil || !saved.TrustedTime.Equal(lowered) || saved.TrustedSource != legacyInternetCheckSource {
		t.Fatalf("estado.json no se reescribe: %v %q", saved.TrustedTime, saved.TrustedSource)
	}
	h.database.mutex.Lock()
	copied, copyWrites := *h.database.trusted, h.database.copyWrites
	h.database.mutex.Unlock()
	if !copied.Time.Equal(lowered) || copied.Source != legacyInternetCheckSource || copyWrites != writes {
		t.Fatalf("la copia de la base no se reescribe: %+v, %d escrituras", copied, copyWrites-writes)
	}

	// Después sube como siempre: el reloj local cada minuto.
	h.clock.set("2026-11-21T12:05:00Z")
	restarted.tick(context.Background())
	if saved := h.readState(); !saved.TrustedTime.Equal(h.clock.now()) || saved.TrustedSource != string(TimeFromClock) {
		t.Fatalf("después sube con el reloj local: %v %q", saved.TrustedTime, saved.TrustedSource)
	}
}

// «Hora no confiable» (§6 del contrato) contra el bloqueo de la L1 (D17 de la Fase 0, D-5): las operaciones de cada fila
// de la tabla se permiten o no exactamente como dice su columna «Hora no confiable»; también el cobro, que es la regla
// firme del contrato. La puerta bloquea con la hora no confiable lo que registra con fecha (Dated), con prioridad sobre
// el estado de la licencia (administration/license_gate.go).
func TestL2UntrustedTimeColumnOfTheContract(t *testing.T) {
	id := "11111111-2222-4333-8444-555555555555"
	rows := []struct {
		row        string
		allowed    bool
		operations [][2]string
	}{
		{"Crear pedidos y agregar productos a cuentas abiertas", false, [][2]string{
			{"POST", "restaurant/accounts"}, {"POST", "restaurant/accounts/" + id + "/confirm"},
			{"POST", "restaurant/offline-orders"}}},
		{"Cobrar, cancelar y aplicar descuentos a lo ya capturado", false, [][2]string{
			{"POST", "payments/accounts/" + id + "/payments"}, {"POST", "restaurant/accounts/" + id + "/cancel"},
			{"POST", "payments/accounts/" + id + "/discounts"}}},
		{"Abrir turno de caja", false, [][2]string{{"POST", "payments/shifts"}}},
		{"Cerrar turno y hacer el corte", false, [][2]string{{"POST", "payments/shifts/" + id + "/closing/confirm"}}},
		{"KDS: mostrar pedidos ya enviados", true, [][2]string{
			{"GET", "kitchen-display/orders"}, {"GET", "kitchen/board"}}},
		{"Reportes, historial y respaldos", true, [][2]string{
			{"GET", "reports/run/sales.by_day"}, {"GET", "restaurant/accounts/" + id + "/history"},
			{"POST", "maintenance/backups/run"}}},
		{"Administración (usuarios, catálogo, configuración)", false, [][2]string{
			{"PATCH", "users/" + id}, {"POST", "catalog/products"}, {"PUT", "payments/settings"}}},
		{"Activar, transferir, renovar o importar un .lic", true, [][2]string{
			{"POST", "license/activate"}, {"POST", "license/transfer"}, {"POST", "license/refresh"},
			{"POST", "license/import"}}},
	}
	for _, row := range rows {
		for _, operation := range row.operations {
			classified := ClassifyOperation(operation[0], operation[1])
			if allowed := !classified.Dated; allowed != row.allowed {
				t.Errorf("%s (%s %s): con la hora no confiable se permite=%v, el contrato dice %v", row.row, operation[0],
					operation[1], allowed, row.allowed)
			}
		}
	}
	// «Comprobar la hora con internet» también se permite: es la forma de saber qué corregir.
	if ClassifyOperation("POST", "license/time-check").Dated {
		t.Error("«Comprobar la hora con internet» se permite con la hora no confiable")
	}
}
