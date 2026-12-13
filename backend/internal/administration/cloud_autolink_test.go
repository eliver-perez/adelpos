//go:build integration

package administration_test

import (
	"context"
	"errors"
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
	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudsynctest"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/database"
	"local/ad-el-pos/server/internal/httpapi"
	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa N3 (Fase B; especificación §2.2 y §5; docs/ETAPA_N3_AVANCE.md, Fase 0 §4): las rutas de la conexión automática
// de punta a punta (httpapi + administration + cloudsync + PostgreSQL) contra la nube simulada, que verifica cada
// desafío y cada firma con el prefijo de cada ruta. **Ningún camino vincula sin la aceptación del aviso**
// (CLOUD_NOTICE_REQUIRED en los tres intent, sin tocar la nube) y **sin permiso, ni consulta ni vínculo**; la consulta,
// la vinculación sin clave, el reemplazo con su auditoría, desconectar en otra sucursal y el aviso de la pantalla
// principal.
func TestCloudAutoLinkRoutes(t *testing.T) {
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
	cloudLicense := func() licensingtest.Claims {
		return licensingtest.Claims{Type: "perpetual", Limits: licensing.Limits{CashRegisters: 2, OrderTakers: 2, KitchenDisplays: 1},
			Cloud: &licensingtest.Cloud{Source: licensing.FeatureSourcePlan, Until: clock.Now().Add(365 * 24 * time.Hour), GraceDays: 5}}
	}
	fixture.Accept(manager, cloudLicense())
	jobPool, err := cloudsync.OpenPool(pool)
	if err != nil {
		t.Fatal(err)
	}
	defer jobPool.Close()
	nube := cloudtest.New(t, cloudtest.Options{})
	linkFile := filepath.Join(t.TempDir(), cloudsync.LinkFileName)
	sender := cloudsynctest.NewEngine(1)
	cloud := cloudsync.New(cloudsync.Options{Pool: jobPool, Engine: sender, License: manager,
		LinkFile: linkFile, AppVersion: "0.22.0", TestMode: true, Now: clock.Now, RequestTimeout: 10 * time.Second,
		AutoCheckAddress: nube.Address()})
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
	created := env.call(licenseActor{}, "POST", "setup", map[string]any{"name": "Conexión automática", "timezone": "America/Monterrey",
		"currency": "MXN", "theme": "light", "terminal_name": "Caja principal"}, 200, "")
	device := licenseActor{device: created["device_id"].(string), secret: created["device_token"].(string)}
	login := func(username, password string) licenseActor {
		actor := device
		actor.session = env.call(device, "POST", "auth/login", map[string]string{"username": username, "password": password}, 200, "")["session_token"].(string)
		return actor
	}
	admin := login("admin", "admin")
	var supervisorRole string
	if err := pool.QueryRow(ctx, "SELECT id FROM app.roles WHERE code='supervisor'").Scan(&supervisorRole); err != nil {
		t.Fatal(err)
	}
	env.call(admin, "POST", "users", map[string]any{"username": "supervisora", "display_name": "Supervisora", "role_id": supervisorRole,
		"active": true, "password": "clave-supervisora"}, 200, "")
	supervisor := login("supervisora", "clave-supervisora")
	audits := func(action string) int {
		return env.scalar("SELECT count(*)::int FROM app.audit_events WHERE action=$1", action)
	}
	cloudAudits := func() int {
		return env.scalar("SELECT count(*)::int FROM app.audit_events WHERE action LIKE 'cloud.%'")
	}
	reached := func() int {
		return len(nube.Requests()) + nube.Challenges()
	}
	const account, branch = "Restaurante de Pruebas, S.A. de C.V.", "Centro"
	autoLink := func(intent string, notice map[string]any, target any) map[string]any {
		body := map[string]any{"intent": intent, "target": target}
		for key, value := range notice {
			body[key] = value
		}
		return body
	}
	accepted := map[string]any{"notice_accepted": true, "notice_version": "2"}
	target := map[string]any{"account_name": account, "branch_name": branch}

	// Sin permiso (especificación §5): 403 en las tres rutas (y en desconectar en otra sucursal), auditado, y la nube no
	// recibe nada.
	denied := audits("access.denied")
	env.call(supervisor, "GET", "cloud/auto-check", nil, 403, "PERMISSION_DENIED")
	env.call(supervisor, "POST", "cloud/auto-check", map[string]any{}, 403, "PERMISSION_DENIED")
	env.call(supervisor, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted, target), 403, "PERMISSION_DENIED")
	env.call(supervisor, "POST", "cloud/unlink", map[string]any{"confirmed": true, "elsewhere": true}, 403, "PERMISSION_DENIED")
	if audits("access.denied") != denied+4 || reached() != 0 {
		t.Fatalf("sin permiso: %d denegaciones, %d peticiones a la nube", audits("access.denied")-denied, reached())
	}
	env.call(admin, "GET", "cloud/auto-link", nil, 405, "METHOD_NOT_ALLOWED")
	env.call(admin, "PATCH", "cloud/auto-check", map[string]any{}, 405, "METHOD_NOT_ALLOWED")

	// Lo guardado sin consultar: nunca llama a la nube.
	for range 3 {
		saved := env.call(admin, "GET", "cloud/auto-check", nil, 200, "")
		if saved["available"] != true || saved["linked"] != false || saved["notice"] != nil || saved["check"] != nil ||
			saved["server_id"] != manager.ServerID() || saved["default_address"] != nube.Address() {
			t.Fatalf("lo guardado sin consultar: %v", saved)
		}
	}
	if reached() != 0 {
		t.Fatal("GET cloud/auto-check llamó a la nube")
	}

	// **Ningún camino vincula sin la aceptación**: en los tres intent, sin notice_accepted, con false, sin versión o mal
	// formada, CLOUD_NOTICE_REQUIRED antes de cualquier otra cosa (también con un intent o un destino inválidos), sin
	// tocar la nube ni auditar.
	before := cloudAudits()
	for _, intent := range []string{cloudsync.AutoIntentConnect, cloudsync.AutoIntentRecover, cloudsync.AutoIntentReplace} {
		for _, notice := range []map[string]any{
			{},
			{"notice_version": "2"},
			{"notice_accepted": false, "notice_version": "2"},
			{"notice_accepted": true},
			{"notice_accepted": true, "notice_version": ""},
			{"notice_accepted": true, "notice_version": "versión 2"},
			{"notice_accepted": true, "notice_version": "2\n"},
			{"notice_accepted": true, "notice_version": strings.Repeat("9", 33)},
			// Revisión R-5: la versión 1 es el aviso de la N2, sin destino; los botones automáticos piden la 2.
			{"notice_accepted": true, "notice_version": "1"},
			{"notice_accepted": true, "notice_version": "3"},
		} {
			failure := env.call(admin, "POST", "cloud/auto-link", autoLink(intent, notice, target), 400, "CLOUD_NOTICE_REQUIRED")
			if failure["message"] != "Antes de conectar, lee y acepta el aviso de qué datos se guardan en Reportes en línea." {
				t.Fatalf("texto de CLOUD_NOTICE_REQUIRED: %v", failure)
			}
		}
	}
	env.call(admin, "POST", "cloud/auto-link", autoLink("otro", map[string]any{"notice_accepted": false}, nil), 400, "CLOUD_NOTICE_REQUIRED")
	env.call(admin, "POST", "cloud/auto-link", map[string]any{"intent": "connect", "notice_accepted": true, "notice_version": 2,
		"target": target}, 400, "VALIDATION_ERROR")
	env.call(admin, "POST", "cloud/auto-link", map[string]any{"intent": "connect", "notice_accepted": true, "notice_version": "2",
		"target": target, "link_code": "CLD-7K9M-2XQ4-HT6B"}, 400, "VALIDATION_ERROR")
	env.call(admin, "POST", "cloud/auto-link", autoLink("otro", accepted, target), 400, "VALIDATION_ERROR")
	env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted, nil), 400, "VALIDATION_ERROR")
	env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted,
		map[string]any{"account_name": account, "branch_name": "  "}), 400, "VALIDATION_ERROR")
	env.call(admin, "POST", "cloud/auto-link", nil, 400, "VALIDATION_ERROR")
	if reached() != 0 || cloudAudits() != before {
		t.Fatalf("un aviso o un cuerpo inválidos tocaron la nube (%d) o se auditaron (%d)", reached(), cloudAudits()-before)
	}
	// Con el aviso, pero sin una consulta antes: CLOUD_AUTO_TARGET_CHANGED (no_check), auditado, sin tocar la nube.
	changed := env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted, target), 409, "CLOUD_AUTO_TARGET_CHANGED")
	if changed["details"].(map[string]any)["reason"] != "no_check" || reached() != 0 || audits("cloud.link_failed") != 1 {
		t.Fatalf("sin consulta: %v", changed)
	}

	// La consulta: sin sucursal, branch_not_ready (un 200); reutilizada; al vencer, ready con el destino. Sin cuerpo o
	// con la dirección escrita, igual.
	notReady := env.call(admin, "POST", "cloud/auto-check", nil, 200, "")
	if notReady["state"] != cloudsync.AutoStateBranchNotReady || notReady["link_code"] != true || notReady["intent"] != nil ||
		notReady["message"] == "" || notReady["fresh"] != true || notReady["address"] != nube.BaseURL() ||
		notReady["server_id"] != manager.ServerID() || notReady["error"] != nil {
		t.Fatalf("branch_not_ready: %v", notReady)
	}
	nube.SetAutoBranch(account, branch)
	reused := env.call(admin, "POST", "cloud/auto-check", map[string]any{"address": nube.Address()}, 200, "")
	if reused["state"] != cloudsync.AutoStateBranchNotReady || reused["fresh"] != false || nube.Count(cloudtest.RouteAutoCheck) != 1 ||
		reused["recheck_wait_seconds"] != float64(120) {
		t.Fatalf("reutilizada: %v", reused)
	}
	clock.Advance(cloudsync.AutoCheckReuse)
	ready := env.call(admin, "POST", "cloud/auto-check", map[string]any{}, 200, "")
	readyTarget, _ := ready["target"].(map[string]any)
	if ready["state"] != cloudsync.AutoStateReady || ready["intent"] != cloudsync.AutoIntentConnect || readyTarget["branch_name"] != branch ||
		readyTarget["replaces_installation"] != false || ready["message"] != "" || ready["fresh"] != true {
		t.Fatalf("ready: %v", ready)
	}
	if saved := env.call(admin, "GET", "cloud/auto-check", nil, 200, ""); saved["check"].(map[string]any)["state"] != cloudsync.AutoStateReady ||
		saved["check"].(map[string]any)["fresh"] != false || saved["notice"] != nil {
		t.Fatalf("lo guardado después de consultar (la pantalla no enciende el aviso): %v", saved)
	}

	// Otro destino: CLOUD_AUTO_TARGET_CHANGED (target), sin tocar POST /links/auto.
	env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted,
		map[string]any{"account_name": account, "branch_name": "Norte"}), 409, "CLOUD_AUTO_TARGET_CHANGED")
	env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentRecover, accepted, target), 409, "CLOUD_AUTO_TARGET_CHANGED")
	if nube.Count(cloudtest.RouteAutoLink) != 0 {
		t.Fatal("una vinculación que no coincidía con la consulta llegó a la nube")
	}

	// Aceptar y conectar: como cloud/link (el estado local), auditado con el método automático, la intención, la versión
	// del aviso y el destino que vio la persona.
	linked := env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted, target), 200, "")
	link, _ := linked["link"].(map[string]any)
	if linked["linked"] != true || link == nil || link["branch_name"] != branch || linked["cloud_url"] != nube.BaseURL() ||
		nube.Count(cloudtest.RouteAutoLink) != 1 || !nube.Linked(manager.ServerID()) {
		t.Fatalf("aceptar y conectar: %v", linked)
	}
	var method, intent, notice, seenBranch, replaced, linkID string
	if err := pool.QueryRow(ctx, `SELECT after_state->>'method', after_state->>'intent', after_state->>'notice_version',
            after_state->'target'->>'branch_name', after_state->>'replaced_installation', after_state->>'link_id'
        FROM app.audit_events WHERE action='cloud.linked' AND success`).Scan(&method, &intent, &notice, &seenBranch, &replaced,
		&linkID); err != nil || method != "auto" || intent != "connect" || notice != "2" || seenBranch != branch ||
		replaced != "false" || linkID != link["link_id"] {
		t.Fatalf("auditoría de la vinculación automática: %q %q %q %q %q %v", method, intent, notice, seenBranch, replaced, err)
	}
	if _, err := os.Stat(linkFile); err != nil {
		t.Fatalf("la dirección no quedó fuera de la base: %v", err)
	}
	env.call(admin, "POST", "cloud/auto-check", map[string]any{}, 409, "CLOUD_ALREADY_LINKED")
	env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted, target), 409, "CLOUD_ALREADY_LINKED")
	if saved := env.call(admin, "GET", "cloud/auto-check", nil, 200, ""); saved["linked"] != true || saved["check"] != nil {
		t.Fatalf("lo guardado ya vinculada (vincular olvida la consulta): %v", saved)
	}
	env.call(admin, "POST", "cloud/unlink", map[string]any{"confirmed": true}, 200, "")

	// Otra computadora conectada: pedir el cambio (409 de la nube) se audita como cloud.replacement_requested, con el
	// server_id; la consulta se olvida y la siguiente dice replacement_pending (sin botón que vincule).
	other := "4f0c0a6e-1a2b-4c3d-8e4f-5a6b7c8d9e0f"
	nube.LinkOther(other)
	clock.Advance(cloudsync.AutoCheckReuse)
	available := env.call(admin, "POST", "cloud/auto-check", map[string]any{}, 200, "")
	if available["state"] != cloudsync.AutoStateReplacementAvailable || available["intent"] != cloudsync.AutoIntentReplace ||
		available["replacement"] != nil || available["target"].(map[string]any)["replaces_installation"] != true {
		t.Fatalf("replacement_available: %v", available)
	}
	requested := env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentReplace, accepted, target), 409, "CLOUD_REJECTED")
	if requested["details"].(map[string]any)["cloud_code"] != client.CodeReplacementPendingApproval ||
		!strings.Contains(requested["message"].(string), "Pedimos la aprobación") {
		t.Fatalf("pedir el cambio: %v", requested)
	}
	var requestServer, requestNotice string
	if err := pool.QueryRow(ctx, `SELECT after_state->>'server_id', after_state->>'notice_version' FROM app.audit_events
        WHERE action='cloud.replacement_requested' AND success`).Scan(&requestServer, &requestNotice); err != nil ||
		requestServer != manager.ServerID() || requestNotice != "2" {
		t.Fatalf("auditoría de pedir el cambio: %q %q %v", requestServer, requestNotice, err)
	}
	pending := env.call(admin, "POST", "cloud/auto-check", map[string]any{}, 200, "")
	replacement, _ := pending["replacement"].(map[string]any)
	if pending["state"] != cloudsync.AutoStateReplacementPending || pending["intent"] != nil || replacement["status"] != "pending" ||
		pending["fresh"] != true || !strings.HasPrefix(pending["message"].(string), "Ya pediste") {
		t.Fatalf("replacement_pending: %v", pending)
	}
	env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentReplace, accepted, target), 409, "CLOUD_AUTO_TARGET_CHANGED")
	nube.DecideReplacement(manager.ServerID(), true)
	clock.Advance(cloudsync.AutoCheckReuse)
	replacing := env.call(admin, "POST", "cloud/auto-check", map[string]any{}, 200, "")
	if replacing["state"] != cloudsync.AutoStateReadyReplacing || replacing["intent"] != cloudsync.AutoIntentConnect {
		t.Fatalf("ready_replacing: %v", replacing)
	}
	env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted, target), 200, "")
	if nube.Linked(other) || nube.UnlinkReason(other) != "replaced" {
		t.Fatal("el reemplazo aprobado no cerró la vinculación de la otra computadora")
	}
	var replacedNow string
	if err := pool.QueryRow(ctx, `SELECT after_state->>'replaced_installation' FROM app.audit_events WHERE action='cloud.linked'
        ORDER BY occurred_at DESC, id DESC LIMIT 1`).Scan(&replacedNow); err != nil || replacedNow != "true" {
		t.Fatalf("replaced_installation: %q %v", replacedNow, err)
	}
	env.call(admin, "POST", "cloud/unlink", map[string]any{"confirmed": true}, 200, "")

	// Con la clave, la auditoría dice el método.
	nube.SetHook(nil)
	env.call(admin, "POST", "cloud/link", map[string]any{"link_code": "CLD-7K9M-2XQ4-HT6B", "notice_accepted": true,
		"notice_version": "2"}, 200, "")
	var keyMethod string
	if err := pool.QueryRow(ctx, `SELECT after_state->>'method' FROM app.audit_events WHERE action='cloud.linked'
        ORDER BY occurred_at DESC, id DESC LIMIT 1`).Scan(&keyMethod); err != nil || keyMethod != "link_code" {
		t.Fatalf("método con la clave: %q %v", keyMethod, err)
	}
	env.call(admin, "POST", "cloud/unlink", map[string]any{"confirmed": true}, 200, "")

	// installation_linked_elsewhere: «Desconectar» cierra en la nube la vinculación de la otra sucursal, sin tocar lo
	// local; sin esa consulta, CLOUD_AUTO_TARGET_CHANGED.
	env.call(admin, "POST", "cloud/unlink", map[string]any{"confirmed": true, "elsewhere": true}, 409, "CLOUD_AUTO_TARGET_CHANGED")
	license, _ := manager.CloudLicense()
	direct := client.New(client.Options{BaseURL: nube.Address(), Environment: "test", Signer: manager, TestMode: true})
	if _, err := direct.Link(ctx, "CLD-7K9M-2XQ4-HT6B", license.JWS); err != nil {
		t.Fatal(err)
	}
	nube.SetAutoBranch("Otra cuenta", "Norte")
	clock.Advance(cloudsync.AutoCheckReuse)
	elsewhere := env.call(admin, "POST", "cloud/auto-check", map[string]any{}, 200, "")
	place, _ := elsewhere["elsewhere"].(map[string]any)
	if elsewhere["state"] != cloudsync.AutoStateLinkedElsewhere || elsewhere["link_code"] != false || place["branch_name"] != branch {
		t.Fatalf("linked_elsewhere: %v", elsewhere)
	}
	unlinked := env.call(admin, "POST", "cloud/unlink", map[string]any{"confirmed": true, "elsewhere": true}, 200, "")
	status, _ := unlinked["status"].(map[string]any)
	if unlinked["cloud_unlinked"] != true || status["linked"] != false || nube.Linked(manager.ServerID()) {
		t.Fatalf("desconectar en la otra sucursal: %v", unlinked)
	}
	var elsewhereFlag, elsewhereBranch string
	if err := pool.QueryRow(ctx, `SELECT after_state->>'elsewhere', after_state->>'branch_name' FROM app.audit_events
        WHERE action='cloud.unlinked' AND after_state->>'elsewhere'='true'`).Scan(&elsewhereFlag, &elsewhereBranch); err != nil ||
		elsewhereBranch != branch {
		t.Fatalf("auditoría de desconectar en la otra sucursal: %q %q %v", elsewhereFlag, elsewhereBranch, err)
	}

	// El aviso de la pantalla principal: una licencia nueva aceptada en este proceso y el ciclo; nunca POST /links/auto.
	links := nube.Count(cloudtest.RouteAutoLink)
	fixture.Accept(manager, cloudLicense())
	cloud.Cycle(ctx)
	current, _ := manager.CloudLicense()
	saved := env.call(admin, "GET", "cloud/auto-check", nil, 200, "")
	shown, _ := saved["notice"].(map[string]any)
	if shown == nil || shown["license_id"] != current.LicenseID || shown["license_revision"] != float64(current.Revision) {
		t.Fatalf("el aviso de la pantalla principal: %v", saved)
	}
	env.call(supervisor, "GET", "cloud/auto-check", nil, 403, "PERMISSION_DENIED")
	if nube.Count(cloudtest.RouteAutoLink) != links {
		t.Fatal("el ciclo llamó a POST /links/auto")
	}

	// Revisión R-1: entre la consulta y el botón, la licencia pasó a otra sucursal. El 200 de la nube con otro destino
	// no se adopta, se cierra en la nube y se responde CLOUD_AUTO_TARGET_CHANGED (target), auditado con los dos destinos.
	lastFailure := func(field string) string {
		var value string
		if err := pool.QueryRow(ctx, `SELECT coalesce(after_state #>> $1::text[], '') FROM app.audit_events
            WHERE action='cloud.link_failed' ORDER BY occurred_at DESC, id DESC LIMIT 1`, "{"+field+"}").Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	clock.Advance(cloudsync.AutoCheckReuse)
	north := env.call(admin, "POST", "cloud/auto-check", map[string]any{}, 200, "")
	northTarget := map[string]any{"account_name": "Otra cuenta", "branch_name": "Norte"}
	if north["state"] != cloudsync.AutoStateReady || north["target"].(map[string]any)["branch_name"] != "Norte" {
		t.Fatalf("lista con Norte: %v", north)
	}
	nube.SetAutoBranch("Cuenta Tres", "Sur")
	moved := env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted, northTarget), 409,
		"CLOUD_AUTO_TARGET_CHANGED")
	if moved["details"].(map[string]any)["reason"] != "target" || nube.Linked(manager.ServerID()) ||
		nube.UnlinkReason(manager.ServerID()) != "by_installation" {
		t.Fatalf("otro destino en el 200: %v", moved)
	}
	if lastFailure("code") != "CLOUD_AUTO_TARGET_CHANGED" || lastFailure("target,branch_name") != "Norte" ||
		lastFailure("cloud_target,branch_name") != "Sur" || lastFailure("cloud_closed") != "true" || lastFailure("link_id") == "" {
		t.Fatalf("auditoría del otro destino: %q %q %q %q", lastFailure("code"), lastFailure("target,branch_name"),
			lastFailure("cloud_target,branch_name"), lastFailure("cloud_closed"))
	}
	if status := env.call(admin, "GET", "cloud/status", nil, 200, ""); status["linked"] != false {
		t.Fatalf("se adoptó otro destino: %v", status)
	}

	// Revisión R-3: un 429 de POST /links/auto deja la espera del host: la consulta y la vinculación responden
	// CLOUD_BUSY sin llamar a la nube hasta que termine.
	south := map[string]any{"account_name": "Cuenta Tres", "branch_name": "Sur"}
	if view := env.call(admin, "POST", "cloud/auto-check", map[string]any{}, 200, ""); view["state"] != cloudsync.AutoStateReady {
		t.Fatalf("lista con Sur: %v", view)
	}
	nube.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoLink {
			limited := cloudtest.ErrorReply(429, client.CodeRateLimited, true, map[string]any{"retry_after": 600})
			limited.Header = cloudtest.RetryAfter(600)
			return limited
		}
		return nil
	})
	busy := env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted, south), 429, "CLOUD_BUSY")
	if busy["details"].(map[string]any)["retry_after_seconds"] != float64(600) {
		t.Fatalf("CLOUD_BUSY de la vinculación: %v", busy)
	}
	before = nube.Count(cloudtest.RouteAutoLink)
	checks := nube.Count(cloudtest.RouteAutoCheck)
	clock.Advance(100 * time.Second)
	waiting := env.call(admin, "POST", "cloud/auto-check", map[string]any{}, 200, "")
	waitingError, _ := waiting["error"].(map[string]any)
	if waiting["state"] != cloudsync.AutoStateFailed || waitingError["code"] != "CLOUD_BUSY" ||
		waitingError["retry_after_seconds"] != float64(500) || waiting["recheck_wait_seconds"] != float64(500) {
		t.Fatalf("la consulta durante la espera: %v", waiting)
	}
	again := env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted, south), 429, "CLOUD_BUSY")
	if again["details"].(map[string]any)["retry_after_seconds"] != float64(500) || nube.Count(cloudtest.RouteAutoLink) != before ||
		nube.Count(cloudtest.RouteAutoCheck) != checks {
		t.Fatalf("durante la espera se llamó a la nube: %v", again)
	}
	nube.SetHook(nil)
	clock.Advance(500 * time.Second)

	// Revisión R-8: la nube vinculó y lo local falló: CLOUD_LOCAL_SAVE_FAILED, auditado con el link_id y los nombres que
	// respondió la nube.
	if view := env.call(admin, "POST", "cloud/auto-check", map[string]any{}, 200, ""); view["state"] != cloudsync.AutoStateReady {
		t.Fatalf("lista otra vez: %v", view)
	}
	sender.SetLinkError(errors.New("disco lleno"))
	env.call(admin, "POST", "cloud/auto-link", autoLink(cloudsync.AutoIntentConnect, accepted, south), 503, "CLOUD_LOCAL_SAVE_FAILED")
	sender.SetLinkError(nil)
	if lastFailure("code") != "CLOUD_LOCAL_SAVE_FAILED" || lastFailure("local_saved") != "false" || lastFailure("link_id") == "" ||
		lastFailure("branch_name") != "Sur" || lastFailure("account_name") != "Cuenta Tres" {
		t.Fatalf("auditoría de CLOUD_LOCAL_SAVE_FAILED: %q %q %q", lastFailure("code"), lastFailure("link_id"), lastFailure("branch_name"))
	}
	if failures := nube.Failures(); len(failures) > 0 {
		t.Fatalf("la nube simulada rechazó firmas o formas: %v", failures)
	}
}
