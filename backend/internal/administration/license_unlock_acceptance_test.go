//go:build integration && !windows

package administration_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/administration"
	"local/ad-el-pos/server/internal/database"
	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa L2, Fase B: POST license/time-unlock por la API v1 contra PostgreSQL, con el gestor de la licencia real
// (licensingtest, reloj simulado) y la copia de la base de los desbloqueos usados (0032):
//
//   - con la hora no confiable (la última actividad quedó en el futuro y el reloj ya está corregido) la puerta deja
//     pasar la ruta; desde la red es 409 LICENSE_LOCAL_ONLY, sin acceso denegado;
//   - cada rechazo es 400 LICENSE_UNLOCK_INVALID con su motivo (L2-D8) y queda en la auditoría
//     (license.time_unlock_rejected) sin cambiar nada: otra computadora, otra activación, vencido, antes de corregir el
//     reloj, alterado, llave no confiable y la respuesta de la herramienta de soporte de la L1;
//   - si no se puede guardar, 503 LICENSE_STATE_NOT_SAVED, la auditoría dice que no se aplicó y el archivo no se gasta;
//   - el válido baja la hora a su issued_at, quita el bloqueo, queda en la auditoría (license.time_unlocked) con lo que
//     trae el archivo y las dos horas, y en app.license_used_unlocks; el mismo archivo otra vez es «ya usado», también
//     dos importaciones a la vez;
//   - sin licencia (la ruta pasa la puerta en «Sin activar») es «sin licencia», y en una instalación copiada
//     LICENSE_INSTALLATION_COPIED (D-14).
func TestStageL2LicenseTimeUnlock(t *testing.T) {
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
	now := time.Now().UTC().Truncate(time.Second)
	clock := licensingtest.NewClock(now)
	licenses := licensingtest.New(t, clock)
	licenses.Database = licensing.PoolProbe{Pool: pool}
	manager := licenses.Start()
	service.License = manager
	service.Seats = administration.LicenseSeats(manager)
	created := env.call(pinActor{}, "POST", "setup", map[string]any{"name": "Restaurante desbloqueo", "timezone": "America/Monterrey",
		"currency": "MXN", "theme": "light", "terminal_name": "Caja principal"}, 200)
	desktop := pinActor{device: fmt.Sprint(created["device_id"]), secret: fmt.Sprint(created["device_token"])}
	admin := desktop
	admin.session = fmt.Sprint(env.call(desktop, "POST", "auth/login", map[string]string{"username": "admin", "password": "admin"}, 200)["session_token"])
	unlockBody := func(file string) map[string]string {
		return map[string]string{"unlock": file}
	}

	// Sin licencia: la ruta pasa la puerta y el archivo no tiene a qué aplicarse.
	problem := env.fails(admin, "POST", "license/time-unlock", unlockBody(licenses.SignUnlock(licensingtest.UnlockClaims{})), 400,
		"LICENSE_UNLOCK_INVALID")
	if details, _ := problem["details"].(map[string]any); details["reason"] != licensing.UnlockReasonNotActivated {
		t.Fatalf("sin licencia: %v", problem)
	}

	// La computadora tuvo la fecha adelantada tres días y registró algo; el reloj ya está corregido: hora no confiable.
	licenses.Accept(manager, licensingtest.Perpetual(3, 3, 3))
	future := now.Add(72 * time.Hour)
	manager.ObserveTime(future, licensing.TimeFromOperation)
	if err := manager.Flush(); err != nil {
		t.Fatal(err)
	}
	if !manager.Clock().Blocked {
		t.Fatal("preparación: hora no confiable")
	}
	env.fails(admin, "POST", "roles", map[string]any{"name": "Antes", "permissions": []string{"accounts.read"}}, 409, "SYSTEM_CLOCK_INVALID")

	// Desde la red: 409, sin acceso denegado.
	deniedBefore := env.scalar("SELECT count(*)::int FROM app.audit_events WHERE action='access.denied'")
	_, err = service.Execute(ctx, administration.Request{Method: "POST", Path: "/api/v1/license/time-unlock",
		Body: []byte(`{"unlock":"x"}`), DeviceID: admin.device, DeviceToken: admin.secret, SessionToken: admin.session, Local: false})
	var fault *administration.Fault
	if !errors.As(err, &fault) || fault.Status != 409 || fault.Code != "LICENSE_LOCAL_ONLY" ||
		!strings.Contains(fault.Message, "computadora principal") {
		t.Fatalf("desde la red: %v", err)
	}
	if denied := env.scalar("SELECT count(*)::int FROM app.audit_events WHERE action='access.denied'"); denied != deniedBefore {
		t.Fatal("desde la red quedó como acceso denegado")
	}
	env.fails(admin, "POST", "license/time-unlock", map[string]string{"unlock": ""}, 400, "VALIDATION_ERROR")
	env.fails(admin, "POST", "license/time-unlock", map[string]any{"unlock": "x", "source": "text"}, 400, "VALIDATION_ERROR")

	// Rechazos: cada uno con su motivo, en la auditoría y sin cambiar nada.
	valid := licenses.SignUnlock(licensingtest.UnlockClaims{UnlockID: "77777777-7777-4777-8777-0000000000b1"})
	parts := strings.Split(valid, ".")
	payload, _ := base64.RawURLEncoding.DecodeString(parts[1])
	altered := parts[0] + "." + base64.RawURLEncoding.EncodeToString([]byte(strings.Replace(string(payload),
		`"issued_at":"`, `"issued_at":"1`, 1))) + "." + parts[2]
	oldResponse := oldSupportResponseFixture(t)
	rejections := []struct {
		name   string
		file   string
		reason string
	}{
		{"otra computadora", licenses.SignUnlock(licensingtest.UnlockClaims{ServerID: "22222222-2222-4222-8222-999999999999"}),
			licensing.UnlockReasonOtherInstallation},
		{"otra activación", licenses.SignUnlock(licensingtest.UnlockClaims{ActivationID: "30000000-0000-4000-8000-000000000999"}),
			licensing.UnlockReasonOtherLicense},
		{"vencido", licenses.SignUnlock(licensingtest.UnlockClaims{IssuedAt: now.Add(-25 * time.Hour)}), licensing.UnlockReasonExpired},
		{"antes de corregir el reloj", licenses.SignUnlock(licensingtest.UnlockClaims{IssuedAt: now.Add(time.Hour)}),
			licensing.UnlockReasonNotYetValid},
		{"alterado", altered, licensing.UnlockReasonAltered},
		{"llave no confiable", licenses.SignUnlock(licensingtest.UnlockClaims{Untrusted: true}), licensing.UnlockReasonUntrustedKey},
		{"una licencia", licenses.Sign(licensingtest.Perpetual(3, 3, 3)), licensing.UnlockReasonAltered},
		{"respuesta de la herramienta de soporte de la L1", oldResponse, licensing.UnlockReasonUntrustedKey},
	}
	for _, item := range rejections {
		problem := env.fails(admin, "POST", "license/time-unlock", unlockBody(item.file), 400, "LICENSE_UNLOCK_INVALID")
		details, _ := problem["details"].(map[string]any)
		if details["reason"] != item.reason || problem["message"] == "" {
			t.Fatalf("%s: %v", item.name, problem)
		}
		if audited := env.scalar(`SELECT count(*)::int FROM app.audit_events WHERE action='license.time_unlock_rejected'
            AND NOT success AND after_state->>'reason'=$1`, item.reason); audited == 0 {
			t.Fatalf("%s: el rechazo no quedó en la auditoría", item.name)
		}
		if !manager.Clock().Blocked || !manager.TrustedTime().Equal(future) {
			t.Fatalf("%s: el rechazo cambió la hora", item.name)
		}
	}
	if used := env.scalar("SELECT count(*)::int FROM app.license_used_unlocks"); used != 0 {
		t.Fatalf("un rechazo no gasta nada: %d", used)
	}
	// El rechazo por destinatario lleva lo que trae el archivo (su firma es válida); el alterado no.
	if audited := env.scalar(`SELECT count(*)::int FROM app.audit_events WHERE action='license.time_unlock_rejected'
        AND after_state->>'reason'='other_license' AND after_state->>'activation_id'='30000000-0000-4000-8000-000000000999'
        AND after_state->>'code'='other_activation'`); audited != 1 {
		t.Fatal("el rechazo por activación lleva los datos del archivo")
	}

	// Sin poder guardar (identity/licencia de solo lectura): la auditoría dice que no se aplicó y el archivo no se gasta.
	if err := os.Chmod(licenses.Directory, 0500); err != nil {
		t.Fatal(err)
	}
	env.fails(admin, "POST", "license/time-unlock", unlockBody(valid), 503, "LICENSE_STATE_NOT_SAVED")
	if err := os.Chmod(licenses.Directory, 0700); err != nil {
		t.Fatal(err)
	}
	if notApplied := env.scalar(`SELECT count(*)::int FROM app.audit_events WHERE action='license.time_unlocked' AND NOT success
        AND after_state->>'applied'='false' AND after_state->>'reason'='not_saved'`); notApplied != 1 ||
		!manager.Clock().Blocked || env.scalar("SELECT count(*)::int FROM app.license_used_unlocks") != 0 {
		t.Fatal("la falla al guardar no gasta el archivo y lo deja en la auditoría")
	}

	// El válido: la hora baja a su issued_at y el sistema se desbloquea.
	reply := env.call(admin, "POST", "license/time-unlock", unlockBody(valid), 200)
	clockReply, _ := reply["clock"].(map[string]any)
	if reply["accepted"] != true || reply["unlock_id"] != "77777777-7777-4777-8777-0000000000b1" || clockReply["blocked"] != false ||
		reply["previous_last_activity_time"] != future.Format(time.RFC3339) {
		t.Fatalf("desbloqueo válido: %v", reply)
	}
	if manager.Clock().Blocked || !manager.TrustedTime().Equal(now) {
		t.Fatalf("la hora confiable es el issued_at: %s", manager.TrustedTime())
	}
	var auditBefore, auditAfter string
	if err := pool.QueryRow(ctx, `SELECT before_state::text, after_state::text FROM app.audit_events
        WHERE action='license.time_unlocked' AND success`).Scan(&auditBefore, &auditAfter); err != nil {
		t.Fatal(err)
	}
	var after map[string]any
	_ = json.Unmarshal([]byte(auditAfter), &after)
	if !strings.Contains(auditBefore, future.Format("2006-01-02T15:04:05")) || after["unlock_id"] != "77777777-7777-4777-8777-0000000000b1" ||
		after["license_id"] != licensingtest.LicenseID || after["activation_id"] != licensingtest.ActivationID ||
		after["issued_at"] == nil || after["expires_at"] == nil || after["kid"] == "" || after["last_activity_time"] == nil {
		t.Fatalf("auditoría del desbloqueo: %s → %s", auditBefore, auditAfter)
	}
	if used := env.scalar("SELECT count(*)::int FROM app.license_used_unlocks WHERE unlock_id='77777777-7777-4777-8777-0000000000b1'"); used != 1 {
		t.Fatal("el unlock_id queda en la base")
	}
	env.call(admin, "POST", "roles", map[string]any{"name": "Después", "permissions": []string{"accounts.read"}}, 200)

	// El mismo archivo otra vez.
	problem = env.fails(admin, "POST", "license/time-unlock", unlockBody(valid), 400, "LICENSE_UNLOCK_INVALID")
	if details, _ := problem["details"].(map[string]any); details["reason"] != licensing.UnlockReasonUsed {
		t.Fatalf("repetido: %v", problem)
	}

	// Dos importaciones a la vez de un archivo nuevo: una se acepta y la otra es «ya usado».
	manager.ObserveTime(future, licensing.TimeFromOperation)
	second := licenses.SignUnlock(licensingtest.UnlockClaims{UnlockID: "77777777-7777-4777-8777-0000000000b2"})
	var wait sync.WaitGroup
	codes := make(chan int, 2)
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			codes <- env.handler(admin, "POST", "license/time-unlock", unlockBody(second)).Code
		}()
	}
	wait.Wait()
	close(codes)
	results := map[int]int{}
	for code := range codes {
		results[code]++
	}
	if results[200] != 1 || results[400] != 1 || manager.Clock().Blocked {
		t.Fatalf("dos a la vez: %v", results)
	}
	if rejected := env.scalar(`SELECT count(*)::int FROM app.audit_events WHERE action='license.time_unlock_rejected'
        AND after_state->>'reason'='used' AND after_state->>'unlock_id'='77777777-7777-4777-8777-0000000000b2'`); rejected != 1 {
		t.Fatal("la segunda de las dos queda como rechazo «ya usado»")
	}

	// Una instalación copiada no acepta ninguno (D-14).
	licenses.SetMachine(licensingtest.OtherMachineID)
	copied := licenses.Start()
	service.License = copied
	env.fails(admin, "POST", "license/time-unlock", unlockBody(licenses.SignUnlock(licensingtest.UnlockClaims{})), 409,
		"LICENSE_INSTALLATION_COPIED")
	service.License = manager
}

// oldSupportResponseFixture arma una respuesta del desbloqueo de soporte retirado de la L1 con su formato (L1-D19: typ
// adelpos-unlock+jws, firmada con una llave de soporte que no es de licencias), sin el código de la L1.
func oldSupportResponseFixture(t *testing.T) string {
	t.Helper()
	content, _ := json.Marshal(map[string]string{
		"schema_version": "1.0", "product_id": licensing.ProductID, "environment": "test", "installation_tag": "0123456789",
		"request_nonce": "abcdef0123", "request_code": "0123-4567-89AB-CDEF-GHJK-MNPQ",
		"new_trusted_time": "2026-11-30T18:00:00Z", "issued_at": "2026-11-30T18:00:00Z",
	})
	encode := base64.RawURLEncoding.EncodeToString
	header := encode([]byte(`{"alg":"EdDSA","kid":"adelpos-soporte-development-20261123","typ":"adelpos-unlock+jws"}`))
	return header + "." + encode(content) + "." + encode(make([]byte, 64))
}
