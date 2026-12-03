//go:build integration

package administration_test

import (
	"context"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/administration"
	"local/ad-el-pos/server/internal/database"
	"local/ad-el-pos/server/internal/httpapi"
	"local/ad-el-pos/server/internal/licensetest"
	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
	"local/ad-el-pos/server/internal/localsetup"
)

// Etapa L2, Fase C (especificación §3 y §7; L2-D1 y D-9): «Comprobar la hora con internet» solo compara y avisa, con y
// sin activación, por la API v1 y con el cliente real contra el servidor de licencias simulado (httptest con TLS, en
// loopback). Nunca baja ni sube la última hora confiable: ni cuando coincide y sigue bloqueado (hace falta el archivo de
// desbloqueo), ni cuando la hora de internet va adelante o atrás. En cambio, el server_time de una respuesta de
// «Buscar actualización» con su licencia aceptada sí la sube, como en la L1. El reloj del gestor es simulado; el del
// servidor simulado es el real con un desfase.
func TestStageL2TimeCheckOnlyWarns(t *testing.T) {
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

	fixtures, err := licensetest.LoadFixtures(licenseVectors)
	if err != nil {
		t.Fatal(err)
	}
	simulated := licensetest.NewServer(fixtures)
	listener, roots := simulated.StartTLS()
	defer listener.Close()
	installation := fixtures.Installations["installation-fixture-a"]
	identityDir := filepath.Join(t.TempDir(), localsetup.IdentityFolder)
	machine := "eeeeeeee-1111-2222-3333-555555555555"
	if err := os.MkdirAll(identityDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := licensing.WriteMachineRecord(identityDir, installation.PrivateKey, installation.ServerID, licensing.MachineFingerprint(machine), time.Now()); err != nil {
		t.Fatal(err)
	}
	clock := licensingtest.NewClock(time.Now().UTC().Truncate(time.Second))
	trust := fixtures.Trust()
	manager := licensing.NewManager(licensing.Options{
		Directory:    filepath.Join(identityDir, localsetup.LicenseStateFolder),
		Installation: &licensing.Installation{ServerID: installation.ServerID, PublicKey: installation.PublicKey},
		PrivateKey:   installation.PrivateKey,
		Trust:        &trust,
		Now:          clock.Now,
		MachineID: func() (string, error) {
			return machine, nil
		},
		Database: licensing.PoolProbe{Pool: pool},
	})
	if err := manager.Load(ctx); err != nil {
		t.Fatal(err)
	}
	client := licensing.NewClient(manager, licensing.ClientOptions{
		BaseURL: listener.URL, AppVersion: "0.19.0", TestMode: true, RootCAs: roots,
		Sleep: func(context.Context, time.Duration) error { return nil },
	})
	provisioning := administration.NewToken()
	tokenFile := filepath.Join(t.TempDir(), "provisioning-token")
	if err := os.WriteFile(tokenFile, []byte(provisioning), 0600); err != nil {
		t.Fatal(err)
	}
	service := &administration.Service{Pool: pool, ProvisioningFile: tokenFile, License: manager,
		Seats: administration.LicenseSeats(manager), LicenseServer: client,
		LicenseServerClock: administration.LicenseClientClock(client)}
	handler := httpapi.New(func(ctx context.Context) database.Health {
		return database.Probe(ctx, pool)
	}, nil, slog.New(slog.NewJSONHandler(io.Discard, nil)), service)
	env := &licenseEnvironment{t: t, pool: pool, service: service, handler: handler, provisioning: provisioning}
	created := env.call(licenseActor{}, "POST", "setup", map[string]any{"name": "Hora L2", "timezone": "America/Monterrey",
		"currency": "MXN", "theme": "light", "terminal_name": "Caja principal"}, 200, "")
	admin := licenseActor{device: created["device_id"].(string), secret: created["device_token"].(string)}
	admin.session = env.call(admin, "POST", "auth/login", map[string]string{"username": "admin", "password": "admin"}, 200, "")["session_token"].(string)

	calls := func(action string) int {
		total := 0
		for _, call := range simulated.Calls() {
			if call.Action == action {
				total++
			}
		}
		return total
	}
	// checkTime hace «Comprobar la hora con internet» y comprueba que la última hora confiable no cambió y que no hubo
	// más que un desafío.
	checkTime := func(what string, status int, code string) map[string]any {
		t.Helper()
		trusted := manager.TrustedTime()
		challenges, operations := calls("challenge"), len(simulated.Calls())
		result := env.call(admin, "POST", "license/time-check", map[string]any{}, status, code)
		if !manager.TrustedTime().Equal(trusted) {
			t.Fatalf("%s: la última hora confiable cambió de %s a %s", what, trusted, manager.TrustedTime())
		}
		if calls("challenge") != challenges+1 || len(simulated.Calls()) != operations+1 {
			t.Fatalf("%s: solo se pide un desafío (D-9)", what)
		}
		return result
	}
	// blockAfterJump simula que la computadora tuvo la fecha dos días adelantada (el reloj local cada minuto subió la
	// última hora confiable) y después se corrigió.
	blockAfterJump := func() time.Time {
		t.Helper()
		real := clock.Now()
		clock.Set(real.Add(48 * time.Hour))
		manager.ObserveTime(clock.Now(), licensing.TimeFromClock)
		clock.Set(real)
		if !manager.Clock().Blocked {
			t.Fatal("preparación: el reloj corregido debía quedar bloqueado")
		}
		return manager.TrustedTime()
	}

	// Sin activación: un desafío de activate.
	if manager.Status().HasLicense() {
		t.Fatal("preparación: sin licencia")
	}
	future := blockAfterJump()
	checked := checkTime("sin activación, coincide", 200, "")
	if checked["matches"] != true || checked["replaced"] != false || checked["unlock_required"] != true ||
		checked["clock"].(map[string]any)["blocked"] != true || !manager.Clock().Blocked {
		t.Fatalf("sin activación, coincide pero sigue bloqueado: %v", checked)
	}
	for _, offset := range []time.Duration{72 * time.Hour, -5 * time.Hour} {
		simulated.SetOffset(offset)
		mismatch := checkTime("sin activación, no coincide", 409, "LICENSE_TIME_MISMATCH")
		if details := mismatch["details"].(map[string]any); details["server_time_text"] == "" {
			t.Fatalf("no coincide: %v", mismatch)
		}
	}
	simulated.SetOffset(0)

	// Con activación (se activa con la hora real del servidor simulado, anterior a la última hora confiable): un desafío
	// de refresh, sin la consulta, así que tampoco instala la revisión nueva que espera.
	env.call(admin, "POST", "license/activate", map[string]string{"license_key": "MNS-2222-2222-2222"}, 200, "")
	if !manager.TrustedTime().Equal(future) || !manager.Clock().Blocked {
		t.Fatal("preparación: activar no cambia la hora confiable que ya iba adelante")
	}
	if err := simulated.Renew("MNS-2222-2222-2222", 1); err != nil {
		t.Fatal(err)
	}
	revision := manager.Status().Revision
	refreshes := calls(licensing.ActionRefresh)
	checked = checkTime("con activación, coincide", 200, "")
	if checked["unlock_required"] != true || checked["replaced"] != false || manager.Status().Revision != revision ||
		calls(licensing.ActionRefresh) != refreshes {
		t.Fatalf("con activación, coincide pero sigue bloqueado, sin la consulta: %v", checked)
	}
	simulated.SetOffset(72 * time.Hour)
	checkTime("con activación, internet 3 días adelante", 409, "LICENSE_TIME_MISMATCH")
	if env.scalar("SELECT count(*)::int FROM app.audit_events WHERE action='license.clock_corrected'") != 0 ||
		env.scalar("SELECT count(*)::int FROM app.audit_events WHERE action='license.clock_internet_check' AND success") != 2 ||
		env.scalar("SELECT count(*)::int FROM app.audit_events WHERE action='license.clock_internet_check' AND NOT success") != 3 {
		t.Fatal("cada comprobación queda en la auditoría, sin ninguna corrección")
	}

	// En cambio, «Buscar actualización» sí sube la última hora confiable con el server_time de su respuesta aceptada
	// (L2-D1), como en la L1: aquí, 3 días adelante.
	env.call(admin, "POST", "license/refresh", nil, 200, "")
	if trusted := manager.TrustedTime(); trusted.Before(clock.Now().Add(72*time.Hour - time.Minute)) {
		t.Fatalf("la respuesta aceptada sube la hora confiable: %s", trusted)
	}
	simulated.SetOffset(0)

	// Con el reloj correcto y la hora confiable ya alcanzada (aquí, moviendo el reloj simulado), coincide y no hace falta
	// nada.
	clock.Set(manager.TrustedTime().Add(time.Minute))
	simulated.SetOffset(clock.Now().Sub(time.Now()))
	checked = checkTime("coincide y no está bloqueado", 200, "")
	if checked["matches"] != true || checked["unlock_required"] != false || manager.Clock().Blocked {
		t.Fatalf("coincide y ya no está bloqueado: %v", checked)
	}
}
