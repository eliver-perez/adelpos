//go:build integration

package administration_test

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/administration"
	"local/ad-el-pos/server/internal/database"
	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa L2, Fase D (L2-D2 y D-8; §7 del contrato v1.1.1, B6, y prueba n.º 23 de la guía de integración), por la API
// real (httpapi + administration + payments) contra PostgreSQL y con los cupos de una licencia firmada y aceptada por el
// gestor (administration.LicenseSeats, como en main.go):
//
//   - dos terminales de la misma caja física sobre el mismo turno con cash_registers: 1: la que abrió el turno cobra y
//     registra efectivo; la segunda recibe 409 LICENSE_SEAT_UNAVAILABLE (cash_registers, 1 de 1) y no se guarda nada;
//     un error propio de la operación (el cajón sin configurar) se informa antes que el cupo;
//   - una licencia nueva con más cajas deja entrar a la segunda; otra con menos no interrumpe a ninguna de las dos y no
//     deja entrar a una tercera;
//   - revocar una terminal libera su caja en ese momento, también la que abrió el turno, que sigue abierto;
//   - Terminales no deja cambiar de caja a una terminal con el turno de su caja activo (SHIFT_OPEN);
//   - cerrar el turno desde otra computadora libera las cajas.
func TestStageL2CashSeatsPerTerminal(t *testing.T) {
	dsn := os.Getenv("ADEL_TEST_DATABASE_URL")
	parsed, err := url.Parse(dsn)
	if err != nil || !strings.HasPrefix(parsed.Path, "/adel_pos_test_") {
		t.Fatal("Se requiere una base temporal exclusiva")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	reset := func() {
		if _, err := pool.Exec(context.Background(), "DROP SCHEMA IF EXISTS app CASCADE; DROP TABLE IF EXISTS public.schema_migrations"); err != nil {
			t.Fatal(err)
		}
	}
	reset()
	defer reset()
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	env, service := newPinEnvironment(t, ctx, pool)
	clock := licensingtest.NewClock(time.Now().UTC().Truncate(time.Second))
	licenses := licensingtest.New(t, clock)
	licenses.Database = licensing.PoolProbe{Pool: pool}
	manager := licenses.Start()
	service.License = manager
	service.Seats = administration.LicenseSeats(manager)

	// La computadora principal con su caja («Caja 1», del asistente) y la licencia con una sola caja.
	created := env.call(pinActor{}, "POST", "setup", map[string]any{"name": "Restaurante cajas L2", "timezone": "America/Monterrey",
		"currency": "MXN", "theme": "light", "terminal_name": "Caja principal"}, 200)
	cashier := pinActor{device: fmt.Sprint(created["device_id"]), secret: fmt.Sprint(created["device_token"])}
	cashier.session = fmt.Sprint(env.call(cashier, "POST", "auth/login", map[string]string{"username": "admin", "password": "admin"}, 200)["session_token"])
	licenses.Accept(manager, licensingtest.Perpetual(1, 3, 3))
	var registerID string
	if err := pool.QueryRow(ctx, "SELECT register_id::text FROM app.devices WHERE id=$1", cashier.device).Scan(&registerID); err != nil {
		t.Fatal(err)
	}
	// Turno compartido: las terminales de la caja cobran en el turno que abrió otra.
	settings := env.call(cashier, "GET", "payments/settings", nil, 200)
	env.call(cashier, "PUT", "payments/settings", map[string]any{"operation_id": pinTestID(), "revision": settings["revision"],
		"shared_shifts": true, "print_receipt_default": settings["print_receipt_default"],
		"receipt_printer_id":             settings["receipt_printer_id"],
		"refund_authorization_threshold": settings["refund_authorization_threshold"]}, 200)

	// desktop registra una terminal de escritorio (con la caja indicada o sin caja) e inicia la sesión del administrador.
	desktop := func(name, register string) pinActor {
		t.Helper()
		secret := administration.NewToken()
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO app.devices(name,secret_hash,register_id) VALUES ($1,$2,nullif($3,'')::uuid)
            RETURNING id::text`, name, administration.TokenHash(secret), register).Scan(&id); err != nil {
			t.Fatal(err)
		}
		actor := pinActor{device: id, secret: secret}
		actor.session = fmt.Sprint(env.call(actor, "POST", "auth/login", map[string]string{"username": "admin", "password": "admin"},
			200)["session_token"])
		return actor
	}
	control := desktop("Administración sin caja", "")
	partner := desktop("Segunda terminal de la caja 1", registerID)
	third := desktop("Tercera terminal de la caja 1", registerID)
	// cashSeats es el cupo de cajas de sessions-summary: en uso y límite.
	cashSeats := func() (int, int) {
		t.Helper()
		summary := env.call(control, "GET", "devices/sessions-summary", nil, 200)
		seats, _ := summary["seats"].(map[string]any)
		cash, _ := seats["cash_registers"].(map[string]any)
		inUse, _ := cash["in_use"].(float64)
		limit, _ := cash["limit"].(float64)
		return int(inUse), int(limit)
	}
	expectCash := func(inUse, limit int) {
		t.Helper()
		if gotInUse, gotLimit := cashSeats(); gotInUse != inUse || gotLimit != limit {
			t.Fatalf("cajas en uso: %d de %d; esperadas %d de %d", gotInUse, gotLimit, inUse, limit)
		}
	}
	shift := fmt.Sprint(env.call(cashier, "POST", "payments/shifts", map[string]any{"operation_id": pinTestID(), "opening_float": "0"}, 200)["id"])
	expectCash(1, 1)
	income := func() map[string]any {
		return map[string]any{"operation_id": pinTestID(), "type": "other", "amount": "10", "concept": "Prueba de cupos de caja"}
	}
	route := "payments/shifts/" + shift + "/income"
	// noCashSeat exige el rechazo por la caja con sus números y que no se haya guardado nada.
	noCashSeat := func(actor pinActor, inUse, limit int) {
		t.Helper()
		operations := env.scalar("SELECT count(*)::int FROM app.cash_operations WHERE shift_id=$1", shift)
		body := income()
		problem := env.fails(actor, "POST", route, body, 409, "LICENSE_SEAT_UNAVAILABLE")
		details, _ := problem["details"].(map[string]any)
		if details["seat"] != "cash_registers" || details["in_use"] != float64(inUse) || details["limit"] != float64(limit) {
			t.Fatalf("sin cupo de caja (%d de %d): %v", inUse, limit, problem)
		}
		if env.scalar("SELECT count(*)::int FROM app.cash_operations WHERE shift_id=$1", shift) != operations ||
			env.scalar("SELECT count(*)::int FROM app.restaurant_operations WHERE id=$1", body["operation_id"]) != 0 {
			t.Fatal("la operación de efectivo rechazada por cupo se guardó")
		}
	}

	// 1. Dos terminales sobre el mismo turno con una caja: la segunda no obtiene cupo (prueba n.º 23).
	env.call(cashier, "POST", route, income(), 200)
	noCashSeat(partner, 1, 1)
	// El error propio de la operación va antes que el cupo: el cajón de la caja 1 no está configurado.
	env.fails(partner, "POST", "payments/cash/open-drawer", map[string]any{"operation_id": pinTestID(),
		"reason": "Prueba del cajón sin cupo"}, 409, "DRAWER_DISABLED")
	expectCash(1, 1)

	// 2. Una licencia con dos cajas deja entrar a la segunda; la tercera ya no cabe.
	licenses.Accept(manager, licensingtest.Perpetual(2, 3, 3))
	env.call(partner, "POST", route, income(), 200)
	expectCash(2, 2)
	noCashSeat(third, 2, 2)

	// 3. Una licencia con menos cajas no interrumpe a quien ya tiene la suya.
	licenses.Accept(manager, licensingtest.Perpetual(1, 3, 3))
	env.call(cashier, "POST", route, income(), 200)
	env.call(partner, "POST", route, income(), 200)
	expectCash(2, 1)
	noCashSeat(third, 2, 1)

	// 4. Revocar una terminal libera su caja en ese momento; también la que abrió el turno, que sigue abierto.
	env.call(control, "POST", "devices/"+partner.device+"/revoke", map[string]any{}, 200)
	expectCash(1, 1)
	noCashSeat(third, 1, 1)
	env.call(control, "POST", "devices/"+cashier.device+"/revoke", map[string]any{}, 200)
	expectCash(0, 1)
	env.call(third, "POST", route, income(), 200)
	expectCash(1, 1)
	if state := env.scalar("SELECT count(*)::int FROM app.cash_shifts WHERE id=$1 AND state='open'", shift); state != 1 {
		t.Fatal("revocar la terminal que abrió el turno no cierra el turno")
	}

	// 5. Con el turno de su caja activo, Terminales no deja cambiar de caja a la terminal.
	other := fmt.Sprint(env.call(control, "POST", "registers", map[string]any{"name": "Caja 2", "description": "", "active": true}, 200)["id"])
	env.fails(control, "PATCH", "devices/"+third.device, map[string]any{"name": "Tercera terminal de la caja 1",
		"register_id": other, "keyboard_mode": "auto"}, 409, "SHIFT_OPEN")

	// 6. Cerrar el turno desde otra computadora libera las cajas.
	shiftRoute := "payments/shifts/" + shift
	env.call(control, "POST", shiftRoute+"/closing", map[string]any{"operation_id": pinTestID()}, 200)
	closing := env.call(control, "GET", shiftRoute+"/closing", nil, 200)
	count, _ := closing["count"].(map[string]any)
	env.call(control, "PUT", shiftRoute+"/closing/count", map[string]any{"operation_id": pinTestID(), "revision": count["revision"],
		"lines": []map[string]any{}, "extra_mxn": "30", "extra_note": "Conteo de la prueba de cajas", "notes": ""}, 200)
	closing = env.call(control, "GET", shiftRoute+"/closing", nil, 200)
	count, _ = closing["count"].(map[string]any)
	env.call(control, "POST", shiftRoute+"/closing/confirm", map[string]any{"operation_id": pinTestID(),
		"count_revision": count["revision"]}, 200)
	expectCash(0, 1)
}
