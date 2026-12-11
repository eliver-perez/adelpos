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
	"local/ad-el-pos/server/internal/cloudsync"
	"local/ad-el-pos/server/internal/cloudsync/cloudsynctest"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/cloudsync/engine"
	"local/ad-el-pos/server/internal/database"
	"local/ad-el-pos/server/internal/httpapi"
	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa N1, Fase E: las rutas cloud/* de punta a punta (httpapi + administration + cloudsync + PostgreSQL) contra una
// nube simulada en loopback que verifica cada firma (cloudtest), con el gestor real de la licencia de una instalación de
// prueba y el motor simulado (cloudsynctest; la Fase C hace el real). Vincular, incluso sin la función cloud y después
// entregar una licencia que la tenga; el entorno equivocado no gasta la clave; el estado; la época nueva por indicación
// de soporte; desconectar; el permiso cloud.manage y la auditoría. La red va después de confirmar la transacción de la
// petición.
func TestCloudRoutes(t *testing.T) {
	cloudRoutesScenario(t, func(*pgxpool.Pool) cloudsync.Engine {
		return cloudsynctest.NewEngine(1)
	})
}

// Lo mismo con el motor real de la Fase C y los registros reales de la Fase D, sobre la base que deja el asistente.
func TestCloudRoutesWithTheRealEngine(t *testing.T) {
	cloudRoutesScenario(t, func(jobPool *pgxpool.Pool) cloudsync.Engine {
		return cloudsync.NewEngine(jobPool, engine.Options{AppVersion: "0.20.0"})
	})
}

func cloudRoutesScenario(t *testing.T, newEngine func(*pgxpool.Pool) cloudsync.Engine) {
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

	clock := licensingtest.NewClock(time.Now().UTC().Truncate(time.Second))
	fixture := licensingtest.New(t, clock)
	manager := fixture.Start()
	fixture.Accept(manager, licensingtest.Perpetual(2, 2, 1))
	jobPool, err := cloudsync.OpenPool(pool)
	if err != nil {
		t.Fatal(err)
	}
	defer jobPool.Close()
	sender := newEngine(jobPool)
	pending := func() (int, int) {
		state, err := sender.State(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return state.PendingLive, state.PendingHistory
	}
	linkFile := filepath.Join(t.TempDir(), cloudsync.LinkFileName)
	cloud := cloudsync.New(cloudsync.Options{Pool: jobPool, Engine: sender, License: manager, LinkFile: linkFile,
		AppVersion: "0.20.0", TestMode: true, Now: clock.Now, RequestTimeout: 10 * time.Second})
	provisioning := administration.NewToken()
	tokenFile := filepath.Join(t.TempDir(), "provisioning-token")
	if err := os.WriteFile(tokenFile, []byte(provisioning), 0600); err != nil {
		t.Fatal(err)
	}
	service := &administration.Service{Pool: pool, ProvisioningFile: tokenFile, License: manager,
		Seats: administration.LicenseSeats(manager), Cloud: cloud}
	handler := httpapi.New(func(ctx context.Context) database.Health {
		return database.Probe(ctx, pool)
	}, nil, slog.New(slog.NewJSONHandler(io.Discard, nil)), service)
	env := &licenseEnvironment{t: t, pool: pool, service: service, handler: handler, provisioning: provisioning}
	created := env.call(licenseActor{}, "POST", "setup", map[string]any{"name": "Reportes en línea", "timezone": "America/Monterrey",
		"currency": "MXN", "theme": "light", "terminal_name": "Caja principal"}, 200, "")
	device := licenseActor{device: created["device_id"].(string), secret: created["device_token"].(string)}
	login := func(username, password string) licenseActor {
		actor := device
		actor.session = env.call(device, "POST", "auth/login", map[string]string{"username": username, "password": password}, 200, "")["session_token"].(string)
		return actor
	}
	admin := login("admin", "admin")
	audits := func(action string) int {
		return env.scalar("SELECT count(*)::int FROM app.audit_events WHERE action=$1", action)
	}

	// Sin vincular.
	status := env.call(admin, "GET", "cloud/status", nil, 200, "")
	if status["available"] != true || status["state"] != cloudsync.StateNotLinked || status["linked"] != false ||
		status["default_address"] != "https://cloud.sicrat.com" {
		t.Fatalf("sin vincular: %v", status)
	}
	// El corte comparado (etapa N2, N2-D3) siempre viene, null sin vincular.
	if checkpoint, present := status["checkpoint"]; !present || checkpoint != nil {
		t.Fatalf("checkpoint sin vincular: %v", status)
	}

	// El permiso: solo el Administrador de fábrica. Sin él, 403 y la denegación queda en la auditoría.
	if env.scalar(`SELECT count(*)::int FROM app.role_permissions rp JOIN app.roles r ON r.id=rp.role_id
        WHERE rp.permission_key='cloud.manage' AND r.code<>'administrator'`) != 0 ||
		env.scalar("SELECT count(*)::int FROM app.role_permissions WHERE permission_key='cloud.manage'") != 1 {
		t.Fatal("cloud.manage solo es del administrador")
	}
	var supervisorRole string
	if err := pool.QueryRow(ctx, "SELECT id FROM app.roles WHERE code='supervisor'").Scan(&supervisorRole); err != nil {
		t.Fatal(err)
	}
	env.call(admin, "POST", "users", map[string]any{"username": "supervisora", "display_name": "Supervisora", "role_id": supervisorRole,
		"active": true, "password": "clave-supervisora"}, 200, "")
	supervisor := login("supervisora", "clave-supervisora")
	denied := audits("access.denied")
	env.call(supervisor, "GET", "cloud/status", nil, 403, "PERMISSION_DENIED")
	env.call(supervisor, "POST", "cloud/link", map[string]any{"link_code": "CLD-7K9M-2XQ4-HT6B", "notice_accepted": true,
		"notice_version": "1"}, 403, "PERMISSION_DENIED")
	env.call(supervisor, "POST", "cloud/unlink", map[string]any{"confirmed": true}, 403, "PERMISSION_DENIED")
	env.call(supervisor, "POST", "cloud/new-epoch", map[string]any{"confirmed": true}, 403, "PERMISSION_DENIED")
	if audits("access.denied") != denied+4 {
		t.Fatal("las denegaciones de cloud/* no quedaron en la auditoría")
	}
	env.call(admin, "GET", "cloud/otra", nil, 404, "NOT_FOUND")
	env.call(admin, "GET", "cloud/link", nil, 405, "METHOD_NOT_ALLOWED")

	// La época nueva por indicación de soporte: con confirmación, y sin vinculación no hace nada (CLOUD_NOT_LINKED,
	// auditado).
	env.call(admin, "GET", "cloud/new-epoch", nil, 405, "METHOD_NOT_ALLOWED")
	env.call(admin, "POST", "cloud/new-epoch", map[string]any{}, 400, "VALIDATION_ERROR")
	env.call(admin, "POST", "cloud/new-epoch", map[string]any{"confirmed": true}, 409, "CLOUD_NOT_LINKED")
	if state, err := sender.State(ctx); err != nil || state.EpochReason != "" || audits("cloud.new_epoch_failed") != 1 {
		t.Fatalf("época nueva sin vinculación: %+v %v", state, err)
	}

	// Lo que se revisa sin la red: el aviso aceptado con la versión de su texto (etapa N2, N2-D2), la clave y la
	// dirección.
	nube := cloudtest.New(t, cloudtest.Options{})
	linkBody := func(address, code string) map[string]any {
		return map[string]any{"address": address, "link_code": code, "notice_accepted": true, "notice_version": "1"}
	}
	env.call(admin, "POST", "cloud/link", map[string]any{"address": nube.Address(), "link_code": "CLD-7K9M-2XQ4-HT6B"}, 400, "CLOUD_NOTICE_REQUIRED")
	for _, notice := range []map[string]any{
		{"notice_version": "1"},
		{"notice_accepted": false, "notice_version": "1"},
		{"notice_accepted": true},
		{"notice_accepted": true, "notice_version": ""},
		{"notice_accepted": true, "notice_version": "versión 1"},
		{"notice_accepted": true, "notice_version": "1\n"},
		{"notice_accepted": true, "notice_version": strings.Repeat("9", 33)},
	} {
		body := map[string]any{"address": nube.Address(), "link_code": "CLD-7K9M-2XQ4-HT6B"}
		for key, value := range notice {
			body[key] = value
		}
		env.call(admin, "POST", "cloud/link", body, 400, "CLOUD_NOTICE_REQUIRED")
	}
	env.call(admin, "POST", "cloud/link", map[string]any{"address": nube.Address(), "link_code": "CLD-7K9M-2XQ4-HT6B",
		"notice_accepted": true, "notice_version": 1}, 400, "VALIDATION_ERROR")
	env.call(admin, "POST", "cloud/link", linkBody(nube.Address(), "CLD-7K9M-2XQ4-HT6U"), 400, "CLOUD_LINK_CODE_INVALID")
	env.call(admin, "POST", "cloud/link", linkBody("ftp://nube.example", "CLD-7K9M-2XQ4-HT6B"), 400, "CLOUD_ADDRESS_INVALID")
	env.call(admin, "POST", "cloud/link", linkBody("http://nube.example", "CLD-7K9M-2XQ4-HT6B"), 400, "CLOUD_ADDRESS_INVALID")
	if len(nube.Requests()) != 0 {
		t.Fatal("una clave o dirección inválida llamó a la nube")
	}

	// Una nube de otro entorno: «Esta dirección es de otro entorno», sin presentar la clave (C10), auditado.
	other := cloudtest.New(t, cloudtest.Options{Environment: "production"})
	failed := audits("cloud.link_failed")
	environment := env.call(admin, "POST", "cloud/link", linkBody(other.Address(), "CLD-7K9M-2XQ4-HT6B"), 409, "CLOUD_OTHER_ENVIRONMENT")
	if environment["message"] != "Esta dirección es de otro entorno." ||
		environment["details"].(map[string]any)["cloud_environment"] != "production" {
		t.Fatalf("otro entorno: %v", environment)
	}
	if other.Count(cloudtest.RouteHealth) != 1 || other.Count(cloudtest.RouteLinks) != 0 || audits("cloud.link_failed") != failed+1 {
		t.Fatal("contra otro entorno se presentó la clave o no se auditó")
	}
	// La versión del aviso queda también en el intento que falló (N2-D2).
	var failedNotice string
	if err := pool.QueryRow(ctx, `SELECT after_state->>'notice_version' FROM app.audit_events WHERE action='cloud.link_failed'
        ORDER BY occurred_at DESC LIMIT 1`).Scan(&failedNotice); err != nil || failedNotice != "1" {
		t.Fatalf("versión del aviso en cloud.link_failed: %q %v", failedNotice, err)
	}

	// La nube rechaza la clave: su texto, tal cual, con su código.
	nube.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteLinks {
			return cloudtest.ErrorReply(422, "link_code_invalid", false, nil)
		}
		return nil
	})
	rejected := env.call(admin, "POST", "cloud/link", linkBody(nube.Address(), "CLD-7K9M-2XQ4-HT6B"), 409, "CLOUD_REJECTED")
	if !strings.HasPrefix(rejected["message"].(string), "Mensaje de la nube simulada") ||
		rejected["details"].(map[string]any)["cloud_code"] != "link_code_invalid" {
		t.Fatalf("clave rechazada: %v", rejected)
	}

	// Vincular sin la función cloud: queda conectada (contrato 5.4). La red va con la transacción de la petición ya
	// confirmada: mientras la nube atiende, la base no tiene ninguna transacción abierta.
	nube.SetCloudActive(false)
	openDuringLink := -1
	nube.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteLinks {
			_ = pool.QueryRow(context.Background(), `SELECT count(*)::int FROM pg_stat_activity
                WHERE datname=current_database() AND state LIKE 'idle in transaction%'`).Scan(&openDuringLink)
		}
		return nil
	})
	linked := env.call(admin, "POST", "cloud/link", linkBody(nube.Address(), "cld 7k9m 2xq4 ht6b"), 200, "")
	if openDuringLink != 0 {
		t.Fatalf("transacciones abiertas mientras se hablaba con la nube: %d", openDuringLink)
	}
	link, _ := linked["link"].(map[string]any)
	cloudObject, _ := linked["cloud"].(map[string]any)
	if linked["linked"] != true || link == nil || link["branch_name"] != "Centro" || cloudObject["active"] != false ||
		linked["cloud_url"] != nube.BaseURL() {
		t.Fatalf("vinculada sin la función: %v", linked)
	}
	// La auditoría de vincular: la versión del aviso aceptado, con quién (el actor) y cuándo (la hora de la fila)
	// (N2-D2); nunca la clave.
	var auditText, notice, actor string
	var auditedAt time.Time
	if err := pool.QueryRow(ctx, `SELECT e.after_state::text, e.after_state->>'notice_version', u.username, e.occurred_at
        FROM app.audit_events e JOIN app.users u ON u.id=e.actor_id
        WHERE e.action='cloud.linked' AND e.success`).Scan(&auditText, &notice, &actor, &auditedAt); err != nil ||
		!strings.Contains(auditText, link["link_id"].(string)) || strings.Contains(strings.ToUpper(auditText), "7K9M") ||
		notice != "1" || actor != "admin" || auditedAt.IsZero() {
		t.Fatalf("auditoría de vincular (nunca con la clave): %s %q %q %v", auditText, notice, actor, err)
	}
	if _, err := os.Stat(linkFile); err != nil {
		t.Fatalf("la dirección no quedó fuera de la base: %v", err)
	}
	env.call(admin, "POST", "cloud/link", linkBody(nube.Address(), "CLD-7K9M-2XQ4-HT6B"), 409, "CLOUD_ALREADY_LINKED")

	// El trabajo de envío: los lotes esperan (cloud_inactive) sin perder nada.
	cloud.Cycle(ctx)
	paused := env.call(admin, "GET", "cloud/status", nil, 200, "")
	pause, _ := paused["pause"].(map[string]any)
	remote, _ := paused["remote"].(map[string]any)
	if live, history := pending(); paused["state"] != cloudsync.StatePaused || pause["reason"] != "cloud_inactive" ||
		remote == nil || live+history < 1 {
		t.Fatalf("en pausa por la función: %v", paused)
	}
	// Llega una licencia que incluye la función: se entrega en el ciclo y los lotes salen.
	nube.SetCloudActive(true)
	fixture.Accept(manager, licensingtest.Claims{Type: "perpetual", Limits: licensing.Limits{CashRegisters: 2, OrderTakers: 2, KitchenDisplays: 1},
		Cloud: &licensingtest.Cloud{Source: licensing.FeatureSourceAddon, Until: clock.Now().Add(30 * 24 * time.Hour), GraceDays: 5}})
	cloud.Cycle(ctx)
	current, _ := manager.CloudLicense()
	licenses := nube.Licenses()
	if live, history := pending(); licenses[len(licenses)-1] != current.JWS || live != 0 || history != 0 {
		t.Fatalf("la licencia con la función no se entregó o los lotes no salieron: %d licencias", len(licenses))
	}
	upToDate := env.call(admin, "GET", "cloud/status", nil, 200, "")
	history, _ := upToDate["history"].(map[string]any)
	license, _ := upToDate["license"].(map[string]any)
	if upToDate["state"] != cloudsync.StateUpToDate || upToDate["last_accepted_at"] == nil || history["percent"] != float64(100) ||
		license["delivered"] != true {
		t.Fatalf("al día: %v", upToDate)
	}
	// La nube simulada no comparó ningún corte (su lista «checkpoints» va vacía): null.
	if checkpoint, present := upToDate["checkpoint"]; !present || checkpoint != nil {
		t.Fatalf("checkpoint sin cortes comparados: %v", upToDate)
	}

	// La parte remota del estado se reutiliza (N1-Y-D1): muchas llamadas seguidas hacen una sola consulta a la nube por
	// intervalo, con su hora en remote_checked_at; el objeto «cloud» es el más reciente (el de la licencia entregada,
	// no el de la consulta guardada); al vencer, otra consulta.
	queried := nube.Count(cloudtest.RouteStatus)
	for range 5 {
		again := env.call(admin, "GET", "cloud/status", nil, 200, "")
		cloudNow, _ := again["cloud"].(map[string]any)
		if again["remote_checked_at"] == nil || again["remote_checked_at"] != paused["remote_checked_at"] || cloudNow["active"] != true {
			t.Fatalf("estado reutilizado: %v", again)
		}
	}
	if nube.Count(cloudtest.RouteStatus) != queried {
		t.Fatalf("llamadas seguidas consultaron a la nube: %d", nube.Count(cloudtest.RouteStatus)-queried)
	}
	clock.Advance(cloudsync.RemoteStatusReuse)
	refreshed := env.call(admin, "GET", "cloud/status", nil, 200, "")
	refreshedRemote, _ := refreshed["remote"].(map[string]any)
	refreshedCloud, _ := refreshedRemote["cloud"].(map[string]any)
	if nube.Count(cloudtest.RouteStatus) != queried+1 || refreshed["remote_checked_at"] == paused["remote_checked_at"] ||
		refreshedCloud["active"] != true {
		t.Fatalf("al vencer: %v", refreshed)
	}

	// sequence_conflict detiene live (por ejemplo, se restauró la carpeta de datos completa); soporte pide una época
	// nueva: la parada se quita, se audita (las dos épocas y lo que se quitó) y todo se vuelve a mandar con ella.
	nube.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && request.Batch.Stream == "live" {
			return cloudtest.ErrorReply(409, "sequence_conflict", false, map[string]any{"stream": "live"})
		}
		return nil
	})
	if simulated, ok := sender.(*cloudsynctest.Engine); ok {
		simulated.SetLiveToBuild(1)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO app.registers(name) VALUES ('Caja de la época nueva')"); err != nil {
		t.Fatal(err)
	}
	cloud.Cycle(ctx)
	conflicted := env.call(admin, "GET", "cloud/status", nil, 200, "")
	if stopped, _ := conflicted["stopped"].(map[string]any); conflicted["state"] != cloudsync.StateStopped ||
		stopped["scope"] != "live" || stopped["code"] != "sequence_conflict" {
		t.Fatalf("live detenido: %v", conflicted)
	}
	nube.SetHook(nil)
	previousState, err := sender.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	renewed := env.call(admin, "POST", "cloud/new-epoch", map[string]any{"confirmed": true}, 200, "")
	released, _ := renewed["released"].([]any)
	renewedStatus, _ := renewed["status"].(map[string]any)
	if len(released) != 1 || released[0].(map[string]any)["scope"] != "live" || released[0].(map[string]any)["code"] != "sequence_conflict" ||
		renewedStatus["stopped"] != nil || renewedStatus["state"] != cloudsync.StateSending || renewedStatus["last_accepted_at"] == nil ||
		audits("cloud.new_epoch") != 1 {
		t.Fatalf("época nueva: %v", renewed)
	}
	renewedState, err := sender.State(ctx)
	if err != nil || renewedState.EpochReason != cloudsync.EpochReasonSupport || renewedState.Epoch == previousState.Epoch {
		t.Fatalf("la época del motor: %+v %v", renewedState, err)
	}
	var epochAudit string
	if err := pool.QueryRow(ctx, `SELECT after_state::text FROM app.audit_events WHERE action='cloud.new_epoch' AND success`).Scan(&epochAudit); err != nil ||
		!strings.Contains(epochAudit, cloudsync.EpochReasonSupport) || !strings.Contains(epochAudit, "sequence_conflict") ||
		!strings.Contains(epochAudit, renewedState.Epoch) || !strings.Contains(epochAudit, previousState.Epoch) {
		t.Fatalf("auditoría de la época nueva: %s %v", epochAudit, err)
	}
	cloud.Cycle(ctx)
	if live, history := pending(); live != 0 || history != 0 {
		t.Fatalf("con la época nueva quedaron lotes: %d %d", live, history)
	}
	if again := env.call(admin, "GET", "cloud/status", nil, 200, ""); again["state"] != cloudsync.StateUpToDate || again["stopped"] != nil {
		t.Fatalf("después de la época nueva: %v", again)
	}
	if batches := nube.Batches(); batches[len(batches)-1].DataEpoch != renewedState.Epoch {
		t.Fatal("el último lote no lleva la época nueva")
	}

	// Desconectar: con confirmación; la nube conserva los datos; se audita.
	env.call(admin, "POST", "cloud/unlink", map[string]any{}, 400, "VALIDATION_ERROR")
	unlinked := env.call(admin, "POST", "cloud/unlink", map[string]any{"confirmed": true}, 200, "")
	after, _ := unlinked["status"].(map[string]any)
	if unlinked["cloud_unlinked"] != true || after["state"] != cloudsync.StateNotLinked || nube.Linked(manager.ServerID()) ||
		audits("cloud.unlinked") != 1 {
		t.Fatalf("desconectar: %v", unlinked)
	}
	if _, err := os.Stat(linkFile); !os.IsNotExist(err) {
		t.Fatal("el archivo de la vinculación sigue después de desconectar")
	}
	env.call(admin, "POST", "cloud/unlink", map[string]any{"confirmed": true}, 409, "CLOUD_NOT_LINKED")
	env.call(admin, "POST", "cloud/new-epoch", map[string]any{"confirmed": true}, 409, "CLOUD_NOT_LINKED")
	if failures := nube.Failures(); len(failures) > 0 {
		t.Fatalf("la nube simulada rechazó firmas: %v", failures)
	}
}

// Sin el motor del envío (una versión sin él), las rutas dicen que no está disponible.
func TestCloudRoutesWithoutTheEngine(t *testing.T) {
	dsn := os.Getenv("ADEL_TEST_DATABASE_URL")
	parsed, err := url.Parse(dsn)
	if err != nil || !strings.HasPrefix(parsed.Path, "/adel_pos_test_") {
		t.Fatal("Se requiere una base temporal exclusiva")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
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
	fixture := licensingtest.New(t, licensingtest.NewClock(time.Now().UTC().Truncate(time.Second)))
	manager := fixture.Start()
	fixture.Accept(manager, licensingtest.Perpetual(1, 1, 0))
	provisioning := administration.NewToken()
	tokenFile := filepath.Join(t.TempDir(), "provisioning-token")
	if err := os.WriteFile(tokenFile, []byte(provisioning), 0600); err != nil {
		t.Fatal(err)
	}
	service := &administration.Service{Pool: pool, ProvisioningFile: tokenFile, License: manager,
		Seats: administration.LicenseSeats(manager), Cloud: cloudsync.New(cloudsync.Options{License: manager})}
	handler := httpapi.New(func(ctx context.Context) database.Health {
		return database.Probe(ctx, pool)
	}, nil, slog.New(slog.NewJSONHandler(io.Discard, nil)), service)
	env := &licenseEnvironment{t: t, pool: pool, service: service, handler: handler, provisioning: provisioning}
	created := env.call(licenseActor{}, "POST", "setup", map[string]any{"name": "Sin motor", "timezone": "America/Monterrey",
		"currency": "MXN", "theme": "light", "terminal_name": "Caja principal"}, 200, "")
	admin := licenseActor{device: created["device_id"].(string), secret: created["device_token"].(string)}
	admin.session = env.call(admin, "POST", "auth/login", map[string]string{"username": "admin", "password": "admin"}, 200, "")["session_token"].(string)
	if status := env.call(admin, "GET", "cloud/status", nil, 200, ""); status["available"] != false || status["state"] != cloudsync.StateUnavailable {
		t.Fatalf("estado sin motor: %v", status)
	}
	env.call(admin, "POST", "cloud/link", map[string]any{"link_code": "CLD-7K9M-2XQ4-HT6B", "notice_accepted": true,
		"notice_version": "1"}, 503, "CLOUD_NOT_AVAILABLE")
	env.call(admin, "POST", "cloud/unlink", map[string]any{"confirmed": true}, 503, "CLOUD_NOT_AVAILABLE")
	env.call(admin, "POST", "cloud/new-epoch", map[string]any{"confirmed": true}, 503, "CLOUD_NOT_AVAILABLE")
}
