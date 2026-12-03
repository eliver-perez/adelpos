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

// Etapa L2, Fase E (§5 de la especificación): un cambio de «Reportes en línea» en el panel llega como cualquier cambio de
// licencia, con una revisión nueva, por «Buscar actualización» (POST license/refresh) o por la consulta diaria
// (Client.RunBackground, y el vigilante publica el aviso); y la función también cambia con el tiempo (su tolerancia).
// Cada cambio se ve en license.cloud de GET license/status y publica license.changed. Con el cliente real del servidor
// de licencias contra el servidor simulado (httptest con TLS, en loopback, con las llaves de vectors.json): nunca un
// servidor de licencias real. El reloj del gestor es simulado; el del servidor simulado es el real.
func TestStageL2CloudFeatureFromTheLicensePanel(t *testing.T) {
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
	machine := "dddddddd-1111-2222-3333-444444444444"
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
	created := env.call(licenseActor{}, "POST", "setup", map[string]any{"name": "Licencias E", "timezone": "America/Monterrey",
		"currency": "MXN", "theme": "light", "terminal_name": "Caja principal"}, 200, "")
	device := licenseActor{device: created["device_id"].(string), secret: created["device_token"].(string)}
	admin := device
	admin.session = env.call(device, "POST", "auth/login", map[string]string{"username": "admin", "password": "admin"}, 200, "")["session_token"].(string)

	// El vigilante toma la referencia al arrancar (aquí, a mano).
	if err := service.CheckLicense(ctx); err != nil {
		t.Fatal(err)
	}
	notices := func() int {
		return env.scalar("SELECT count(*)::int FROM app.realtime_events WHERE kind='license.changed'")
	}
	expectNotice := func(what string, before int) int {
		t.Helper()
		after := notices()
		if after != before+1 {
			t.Fatalf("%s: se esperaba un license.changed y hubo %d", what, after-before)
		}
		return after
	}
	// cloudOf es license.cloud de una respuesta con el estado (license/status o la de una ruta de la licencia).
	cloudOf := func(what string, status map[string]any) map[string]any {
		t.Helper()
		license, _ := status["license"].(map[string]any)
		cloud, _ := license["cloud"].(map[string]any)
		if cloud == nil {
			t.Fatalf("%s: sin license.cloud: %v", what, status)
		}
		return cloud
	}
	current := func(what string) map[string]any {
		t.Helper()
		return cloudOf(what, env.call(admin, "GET", "license/status", nil, 200, ""))
	}
	const key = "PRP-2222-2222-2222"
	count := notices()

	// Una perpetua sin la función.
	env.call(admin, "POST", "license/activate", map[string]string{"license_key": key}, 200, "")
	count = expectNotice("activar", count)
	if cloud := current("sin la función"); cloud["active"] != false || cloud["reason"] != licensing.FeatureNotInFeatures {
		t.Fatalf("sin la función: %v", cloud)
	}

	stateChanges := env.scalar("SELECT count(*)::int FROM app.audit_events WHERE action='license.state_changed'")

	// 1. El panel le agrega el agregado y «Buscar actualización» lo trae: la respuesta ya lo muestra.
	if err := simulated.SetCloud(key, &licensetest.CloudOptions{Source: licensing.FeatureSourceAddon}); err != nil {
		t.Fatal(err)
	}
	refreshed := env.call(admin, "POST", "license/refresh", nil, 200, "")
	if cloud := cloudOf("buscar actualización", refreshed); cloud["active"] != true || cloud["source"] != "addon" ||
		cloud["reason"] != licensing.FeatureActive || cloud["until"] == nil {
		t.Fatalf("con el agregado: %v", cloud)
	}
	count = expectNotice("buscar actualización con el agregado", count)

	// 2. El panel lo quita y la consulta diaria lo trae; el vigilante avisa en su siguiente revisión.
	if err := simulated.SetCloud(key, nil); err != nil {
		t.Fatal(err)
	}
	revision := manager.Status().Revision
	background, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		client.RunBackground(background, licensing.Schedule{
			First:   func() time.Duration { return time.Millisecond },
			Next:    func() time.Duration { return time.Hour },
			Failure: time.Hour,
		})
	}()
	deadline := time.Now().Add(30 * time.Second)
	for manager.Status().Revision == revision && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	stop()
	<-done
	if manager.Status().Revision == revision {
		t.Fatal("la consulta diaria no trajo la revisión nueva")
	}
	if notices() != count {
		t.Fatal("la consulta en segundo plano no publica nada: lo hace el vigilante")
	}
	if err := service.CheckLicense(ctx); err != nil {
		t.Fatal(err)
	}
	count = expectNotice("consulta diaria sin el agregado", count)
	if cloud := current("sin el agregado"); cloud["active"] != false || cloud["reason"] != licensing.FeatureNotInFeatures ||
		cloud["source"] != nil {
		t.Fatalf("sin el agregado: %v", cloud)
	}

	// 3. Otra vez el agregado, por un día y 5 de tolerancia; sin revisión nueva, la función cambia con el tiempo.
	grace := 5
	if err := simulated.SetCloud(key, &licensetest.CloudOptions{Source: licensing.FeatureSourceAddon,
		Until: time.Now().Add(24 * time.Hour), GraceDays: &grace}); err != nil {
		t.Fatal(err)
	}
	env.call(admin, "POST", "license/refresh", nil, 200, "")
	count = expectNotice("buscar actualización con el agregado por un día", count)
	// Una revisión del vigilante sin cambios no avisa.
	if err := service.CheckLicense(ctx); err != nil {
		t.Fatal(err)
	}
	if notices() != count {
		t.Fatal("sin cambios no hay aviso")
	}
	clock.Advance(25 * time.Hour)
	if err := service.CheckLicense(ctx); err != nil {
		t.Fatal(err)
	}
	count = expectNotice("el agregado entra en su tolerancia", count)
	if cloud := current("en su tolerancia"); cloud["active"] != true || cloud["reason"] != licensing.FeatureGrace ||
		cloud["grace_ends_at"] == nil {
		t.Fatalf("en su tolerancia: %v", cloud)
	}
	clock.Advance(5 * 24 * time.Hour)
	if err := service.CheckLicense(ctx); err != nil {
		t.Fatal(err)
	}
	expectNotice("el agregado termina su tolerancia", count)
	if cloud := current("vencido"); cloud["active"] != false || cloud["reason"] != licensing.FeatureExpired {
		t.Fatalf("vencido: %v", cloud)
	}
	// La función no es un estado de la licencia: la perpetua sigue vigente y nada de esto es license.state_changed.
	if state := env.call(admin, "GET", "license/status", nil, 200, "")["state"]; state != "active" {
		t.Fatalf("la licencia sigue vigente: %v", state)
	}
	if env.scalar("SELECT count(*)::int FROM app.audit_events WHERE action='license.state_changed'") != stateChanges {
		t.Fatal("un cambio de la función no es un cambio de estado de la licencia")
	}
}
