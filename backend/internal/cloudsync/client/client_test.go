package client_test

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa N1, Fase E: el cliente del contrato de la nube contra una nube simulada (httptest en loopback) que comprueba
// cada desafío y cada firma con Ed25519, como la nube. La instalación es installation-fixture-a de los archivos de
// prueba del contrato de licencias (la misma de los vectores de la nube), con su gestor real: la firma pasa por
// licensing.SignCloud. Ninguna prueba llama a cloud.sicrat.com.

const linkCode = "cld 7k9m 2xq4 ht6b"

type installation struct {
	fixture *licensingtest.Fixture
	manager *licensing.Manager
	license licensing.CloudLicense
}

func newInstallation(t *testing.T) *installation {
	t.Helper()
	fixture := licensingtest.New(t, nil)
	manager := fixture.Start()
	fixture.Accept(manager, licensingtest.Perpetual(1, 1, 0))
	license, ok := manager.CloudLicense()
	if !ok {
		t.Fatal("sin licencia de prueba")
	}
	return &installation{fixture: fixture, manager: manager, license: license}
}

func newClient(cloud *cloudtest.Server, signer client.Signer, roots *x509.CertPool) *client.Client {
	return client.New(client.Options{
		BaseURL: cloud.Address(), Environment: contract.EnvironmentTest, AppVersion: "0.20.0", Signer: signer,
		TestMode: true, RootCAs: roots, Timeout: 5 * time.Second,
	})
}

func noFailures(t *testing.T, cloud *cloudtest.Server) {
	t.Helper()
	if failures := cloud.Failures(); len(failures) > 0 {
		t.Fatalf("la nube simulada rechazó firmas o formas: %v", failures)
	}
}

func TestNormalizeBaseURL(t *testing.T) {
	for input, expected := range map[string]string{
		"":                                    "https://cloud.sicrat.com/api/v1",
		"  https://cloud.sicrat.com  ":        "https://cloud.sicrat.com/api/v1",
		"https://cloud.sicrat.com/":           "https://cloud.sicrat.com/api/v1",
		"https://cloud.sicrat.com/api/v1/":    "https://cloud.sicrat.com/api/v1",
		"HTTPS://Cloud.Sicrat.com:443/api/v1": "https://cloud.sicrat.com/api/v1",
		"https://cloud.sicrat.com:8443":       "https://cloud.sicrat.com:8443/api/v1",
		"http://localhost:80":                 "http://localhost/api/v1",
		"http://[::1]:80/api/v1":              "http://[::1]/api/v1",
		"http://127.0.0.1:443":                "http://127.0.0.1:443/api/v1",
		"http://localhost:8710":               "http://localhost:8710/api/v1",
		"http://127.0.0.1:8710/api/v1":        "http://127.0.0.1:8710/api/v1",
	} {
		normalized, err := client.NormalizeBaseURL(input)
		if err != nil || normalized != expected {
			t.Errorf("%q: %q %v", input, normalized, err)
		}
	}
	for _, input := range []string{
		"http://cloud.sicrat.com", "ftp://cloud.sicrat.com", "https://usuario:clave@cloud.sicrat.com",
		"https://cloud.sicrat.com/api/v1?x=1", "https://cloud.sicrat.com/#a", "cloud.sicrat.com", "https://", "https://a b.com",
	} {
		if normalized, err := client.NormalizeBaseURL(input); !errors.Is(err, client.ErrAddressInvalid) {
			t.Errorf("%q se aceptó: %q %v", input, normalized, err)
		}
	}
	// El host de la firma sale de la dirección guardada: sin el puerto normal de su esquema (contrato 3.3). Etapa N3
	// (revisión R-2): la dirección base tampoco lo lleva, así que las dos formas dan la misma.
	normalized, _ := client.NormalizeBaseURL("https://cloud.sicrat.com:443")
	if host, _ := contract.HostFromBaseURL(normalized); host != "cloud.sicrat.com" || normalized != "https://cloud.sicrat.com/api/v1" {
		t.Fatalf("host: %q %q", host, normalized)
	}
	// Una dirección guardada antes con el puerto normal (cloud_url de la base o el archivo de la vinculación) sigue
	// firmando el mismo host y llega a la misma dirección.
	if again, err := client.NormalizeBaseURL("https://cloud.sicrat.com:443/api/v1"); err != nil || again != normalized {
		t.Fatalf("una dirección guardada con :443: %q %v", again, err)
	}
}

// Cada llamada del contrato, firmada como la pide el contrato y verificada por la nube simulada; el lote viaja con gzip
// y la firma cubre los bytes comprimidos.
func TestClientCalls(t *testing.T) {
	for _, secure := range []bool{false, true} {
		cloud := cloudtest.New(t, cloudtest.Options{TLS: secure})
		var roots *x509.CertPool
		if secure {
			roots = x509.NewCertPool()
			roots.AddCert(cloud.HTTPServer().Certificate())
		}
		pos := newInstallation(t)
		api := newClient(cloud, pos.manager, roots)
		ctx := context.Background()

		health, err := api.Health(ctx)
		if err != nil || health.Environment != "test" || health.Status != "ok" {
			t.Fatalf("salud: %+v %v", health, err)
		}
		linked, err := api.Link(ctx, linkCode, pos.license.JWS)
		if err != nil || !contract.IsUUID(linked.Link.LinkID) || linked.Link.BranchName != "Centro" || !linked.Cloud.Active {
			t.Fatalf("vincular: %+v %v", linked, err)
		}
		var sent struct {
			LinkCode   string `json:"link_code"`
			LicenseJWS string `json:"license_jws"`
			AppVersion string `json:"app_version"`
		}
		if err := json.Unmarshal(cloud.Requests()[1].Body, &sent); err != nil || sent.LinkCode != "CLD-7K9M-2XQ4-HT6B" ||
			sent.LicenseJWS != pos.license.JWS || sent.AppVersion != "0.20.0" {
			t.Fatalf("cuerpo de vincular: %+v %v", sent, err)
		}
		status, err := api.Status(ctx)
		if err != nil || status.Link.LinkID != linked.Link.LinkID || status.Clock.Warning {
			t.Fatalf("estado: %+v %v", status, err)
		}
		delivered, err := api.DeliverLicense(ctx, pos.license.JWS)
		if err != nil || !delivered.License.Changed {
			t.Fatalf("licencia: %+v %v", delivered, err)
		}
		body := sampleBatch(t, 1)
		accepted, err := api.SendBatch(ctx, body)
		if err != nil || accepted.AcceptedSequence != 1 || accepted.Duplicate || accepted.Stream != "live" {
			t.Fatalf("lote: %+v %v", accepted, err)
		}
		requests := cloud.Requests()
		last := requests[len(requests)-1]
		if last.Route != cloudtest.RouteBatches || last.Encoding != "gzip" || string(last.Body) != string(body) {
			t.Fatalf("el lote no llegó con gzip o cambió: %s %q", last.Route, last.Encoding)
		}
		// Repetir el mismo lote (la respuesta se perdió) es seguro: duplicate.
		if again, err := api.SendBatch(ctx, body); err != nil || !again.Duplicate {
			t.Fatalf("lote repetido: %+v %v", again, err)
		}
		unlinked, err := api.Unlink(ctx)
		if err != nil || !unlinked.Unlinked {
			t.Fatalf("desvincular: %+v %v", unlinked, err)
		}
		// Ya desvinculada, la nube no entrega desafíos de petición: installation_unlinked desde ese paso.
		_, err = api.Status(ctx)
		if apiError := client.AsAPIError(err); apiError == nil || apiError.Code != client.CodeInstallationUnlinked ||
			apiError.HTTPStatus != 403 {
			t.Fatalf("después de desvincular: %v", err)
		}
		if reason, _ := client.AsAPIError(err).DetailString("reason"); reason != "by_installation" {
			t.Fatalf("motivo: %q", reason)
		}
		noFailures(t, cloud)
	}
}

func sampleBatch(t *testing.T, sequence int64) []byte {
	t.Helper()
	body, err := contract.EncodeBatch(contract.Batch{
		BatchID: "8eeaef12-f83e-40ea-9f84-704cd015ae54", DataEpoch: "e1", Stream: contract.StreamLive, Sequence: sequence,
		CreatedAt: time.Date(2026, 12, 1, 19, 31, 0, 0, time.UTC), AppVersion: "0.20.0", POSSchemaVersion: 33,
		Records: []contract.Record{{Type: "roles", ID: "14380181-0886-441e-8d21-344b8a41b1f4", Version: 3,
			Data: json.RawMessage(`{"id":"14380181-0886-441e-8d21-344b8a41b1f4","code":"waiter","name":"Mesero"}`)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// Los errores del contrato llegan con su código, su texto, retryable, details y Retry-After; una respuesta sin la forma
// del contrato se traduce como dice la guía 9.
func TestClientErrors(t *testing.T) {
	cloud := cloudtest.New(t, cloudtest.Options{})
	pos := newInstallation(t)
	api := newClient(cloud, pos.manager, nil)
	ctx := context.Background()
	if _, err := api.Link(ctx, linkCode, pos.license.JWS); err != nil {
		t.Fatal(err)
	}
	reply := func(r *cloudtest.Reply) {
		cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
			if request.Route == cloudtest.RouteStatus {
				return r
			}
			return nil
		})
	}
	limited := cloudtest.ErrorReply(429, client.CodeRateLimited, true, map[string]any{"retry_after": 7})
	limited.Header = cloudtest.RetryAfter(7)
	reply(limited)
	_, err := api.Status(ctx)
	apiError := client.AsAPIError(err)
	if apiError == nil || apiError.Code != client.CodeRateLimited || !apiError.Retryable || apiError.RetryAfter != 7*time.Second ||
		!apiError.Shaped || !strings.HasPrefix(apiError.Message, "Mensaje de la nube simulada") {
		t.Fatalf("rate_limited: %+v", apiError)
	}
	// Sin el encabezado, details.retry_after.
	reply(cloudtest.ErrorReply(503, client.CodeUnavailable, true, map[string]any{"retry_after": 30}))
	if apiError := client.AsAPIError(firstError(api.Status(ctx))); apiError == nil || apiError.RetryAfter != 30*time.Second {
		t.Fatalf("unavailable: %+v", apiError)
	}
	gap := cloudtest.ErrorReply(409, client.CodeSequenceGap, false, map[string]any{"stream": "live", "expected_sequence": 4})
	reply(gap)
	apiError = client.AsAPIError(firstError(api.Status(ctx)))
	if expected, ok := apiError.DetailInt("expected_sequence"); !ok || expected != 4 {
		t.Fatalf("sequence_gap: %+v", apiError)
	}
	// Respuestas del servidor web, sin la forma del contrato.
	for status, code := range map[int]string{502: client.CodeUnavailable, 413: client.CodePayloadTooLarge, 404: client.CodeUnexpectedResponse} {
		reply(&cloudtest.Reply{Status: status, Body: "<html>error</html>", Header: map[string]string{"Content-Type": "text/html"}})
		apiError := client.AsAPIError(firstError(api.Status(ctx)))
		if apiError == nil || apiError.Shaped || apiError.Code != code || apiError.Message == "" ||
			apiError.Retryable != (status == 502) {
			t.Fatalf("%d sin forma: %+v", status, apiError)
		}
	}
	// Un 200 que no es la respuesta del contrato.
	reply(&cloudtest.Reply{Status: 200, Body: "no es json"})
	var transport *client.TransportError
	if err := firstError(api.Status(ctx)); !errors.As(err, &transport) || transport.Reason != client.ReasonInvalidResponse {
		t.Fatalf("200 inválido: %v", err)
	}
	// challenge_invalid: un desafío nuevo y un solo reintento.
	attempts := 0
	cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteStatus {
			attempts++
			if attempts == 1 {
				return cloudtest.ErrorReply(401, client.CodeChallengeInvalid, true, nil)
			}
		}
		return nil
	})
	if _, err := api.Status(ctx); err != nil || attempts != 2 {
		t.Fatalf("challenge_invalid: %v %d", err, attempts)
	}
	attempts = 0
	cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteStatus {
			attempts++
			return cloudtest.ErrorReply(401, client.CodeChallengeInvalid, true, nil)
		}
		return nil
	})
	if apiError := client.AsAPIError(firstError(api.Status(ctx))); apiError == nil || apiError.Code != client.CodeChallengeInvalid || attempts != 2 {
		t.Fatalf("challenge_invalid dos veces: %+v %d", apiError, attempts)
	}
	// Una nube lenta: el plazo corta la petición.
	cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteStatus {
			return &cloudtest.Reply{Status: 200, Body: "{}", Delay: time.Minute}
		}
		return nil
	})
	slow := client.New(client.Options{BaseURL: cloud.BaseURL(), Environment: "test", Signer: pos.manager, TestMode: true,
		Timeout: 200 * time.Millisecond})
	if err := firstError(slow.Status(ctx)); !errors.As(err, &transport) || transport.Reason != client.ReasonTimeout {
		t.Fatalf("nube lenta: %v", err)
	}
	cloud.SetHook(nil)
	// Un lote que ya pasa de los límites no sale: payload_too_large local, para dividirlo.
	huge := make([]byte, contract.MaxDecompressedBatchBytes+1)
	if apiError := client.AsAPIError(firstError(api.SendBatch(ctx, huge))); apiError == nil || !apiError.Local ||
		apiError.Code != client.CodePayloadTooLarge {
		t.Fatalf("lote demasiado grande: %+v", apiError)
	}
	noFailures(t, cloud)
}

func firstError[T any](_ T, err error) error {
	return err
}

// En test_mode el cliente solo habla con loopback (como el de licencias): ninguna prueba llega a cloud.sicrat.com. Sin
// dirección, tampoco llama a nadie.
func TestClientLoopbackGuard(t *testing.T) {
	pos := newInstallation(t)
	var transport *client.TransportError
	for address, reason := range map[string]string{
		"https://cloud.sicrat.com":      client.ReasonRemoteNotAllowed,
		"https://192.0.2.10/api/v1":     client.ReasonRemoteNotAllowed,
		"http://cloud.sicrat.com":       client.ReasonNotConfigured,
		"   ":                           client.ReasonNotConfigured,
		"https://cloud.sicrat.com/?a=b": client.ReasonNotConfigured,
	} {
		api := client.New(client.Options{BaseURL: address, Environment: "test", Signer: pos.manager, TestMode: true})
		if _, err := api.Health(context.Background()); !errors.As(err, &transport) || transport.Reason != reason {
			t.Errorf("%q: %v", address, err)
		}
		if _, err := api.Status(context.Background()); !errors.As(err, &transport) || transport.Reason != reason {
			t.Errorf("%q (estado): %v", address, err)
		}
		// Etapa N3: las dos rutas de la conexión automática tienen la misma guarda (está en New y en la conexión).
		if _, err := api.AutoLinkCheck(context.Background(), pos.license.JWS); !errors.As(err, &transport) || transport.Reason != reason {
			t.Errorf("%q (consulta automática): %v", address, err)
		}
		if _, err := api.AutoLink(context.Background(), pos.license.JWS, ""); !errors.As(err, &transport) || transport.Reason != reason {
			t.Errorf("%q (vinculación automática): %v", address, err)
		}
	}
}

// anyAddressCloud es una nube simulada que también responde por https://0.0.0.0:<puerto> (una dirección que no es de
// loopback para la guarda, pero que no sale de la computadora) y las autoridades que confían en ella. Si este sistema no
// lleva 0.0.0.0 a loopback (Windows), la prueba se omite: nunca se intenta otra dirección.
func anyAddressCloud(t *testing.T) (*cloudtest.Server, *x509.CertPool) {
	t.Helper()
	cloud := cloudtest.New(t, cloudtest.Options{AnyAddress: true})
	address := strings.TrimPrefix(cloud.AnyAddressURL(), "https://")
	connection, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		t.Skipf("este sistema no conecta 0.0.0.0 con loopback: %v", err)
	}
	_ = connection.Close()
	roots := x509.NewCertPool()
	roots.AddCert(cloud.HTTPServer().Certificate())
	return cloud, roots
}

// Etapa N2 (N2-D4): AllowRemote (ADEL_CLOUD_ALLOW_REMOTE=1 en un servidor con test_mode) quita la guarda de loopback,
// tanto la de la dirección como la de la conexión; sin él, la misma dirección se niega sin conectarse. Lo demás no
// cambia: http fuera de loopback sigue sin aceptarse. La dirección «remota» es 0.0.0.0, que llega a la nube simulada
// sin salir de la computadora.
func TestClientAllowRemote(t *testing.T) {
	cloud, roots := anyAddressCloud(t)
	pos := newInstallation(t)
	options := client.Options{BaseURL: cloud.AnyAddressURL(), Environment: contract.EnvironmentTest, Signer: pos.manager,
		TestMode: true, RootCAs: roots, Timeout: 5 * time.Second}
	var transport *client.TransportError
	guarded := client.New(options)
	if _, err := guarded.Health(context.Background()); !errors.As(err, &transport) || transport.Reason != client.ReasonRemoteNotAllowed {
		t.Fatalf("sin AllowRemote: %v", err)
	}
	if cloud.Count(cloudtest.RouteHealth) != 0 {
		t.Fatal("sin AllowRemote se llegó a la nube")
	}
	options.AllowRemote = true
	allowed := client.New(options)
	health, err := allowed.Health(context.Background())
	if err != nil || health.Environment != contract.EnvironmentTest || cloud.Count(cloudtest.RouteHealth) != 1 {
		t.Fatalf("con AllowRemote: %+v %v", health, err)
	}
	options.BaseURL = strings.Replace(cloud.AnyAddressURL(), "https://", "http://", 1)
	if _, err := client.New(options).Health(context.Background()); !errors.As(err, &transport) || transport.Reason != client.ReasonNotConfigured {
		t.Fatalf("http fuera de loopback con AllowRemote: %v", err)
	}
	if cloud.Count(cloudtest.RouteHealth) != 1 {
		t.Fatal("http fuera de loopback llegó a la nube")
	}
}

// Etapa N3 (contrato 1.1.0, sección 5 bis): la consulta y la vinculación automáticas, cada una con su desafío «link» y
// su mensaje firmado (la nube simulada comprueba el prefijo de cada ruta), con el cuerpo de vincular sin la clave. La
// consulta no vincula; la vinculación sí, y después la consulta dice already_linked.
func TestClientAutoLink(t *testing.T) {
	cloud := cloudtest.New(t, cloudtest.Options{})
	pos := newInstallation(t)
	api := newClient(cloud, pos.manager, nil)
	ctx := context.Background()
	serverID := pos.fixture.Installation.ServerID

	// Sin la sucursal: rechazo con branch_not_ready (un 200 de la consulta), sin destino.
	check, err := api.AutoLinkCheck(ctx, pos.license.JWS)
	if err != nil || check.Result != client.AutoLinkRejected || check.Link != nil || check.Error == nil ||
		check.Error.Code != client.CodeBranchNotReady || check.Error.Message == "" || check.Cloud == nil || !check.Cloud.Active ||
		check.Replacement != nil || check.ServerTime == "" {
		t.Fatalf("sin sucursal: %+v %v", check, err)
	}
	if cloud.Linked(serverID) {
		t.Fatal("la consulta vinculó")
	}
	cloud.SetAutoBranch("Restaurante de Pruebas, S.A. de C.V.", "Centro")
	check, err = api.AutoLinkCheck(ctx, pos.license.JWS)
	if err != nil || check.Result != client.AutoLinkReady || check.Link == nil || check.Link.BranchName != "Centro" ||
		check.Link.AccountName != "Restaurante de Pruebas, S.A. de C.V." || check.Link.ReplacesInstallation || check.Error != nil ||
		check.Link.BranchID != cloud.AutoBranchID() {
		t.Fatalf("lista: %+v %v", check, err)
	}
	branchID := check.Link.BranchID
	if cloud.Linked(serverID) || cloud.Count(cloudtest.RouteAutoLink) != 0 {
		t.Fatal("la consulta vinculó")
	}
	// El cuerpo es el de vincular sin «link_code».
	var sent map[string]any
	if err := json.Unmarshal(cloud.Requests()[len(cloud.Requests())-1].Body, &sent); err != nil {
		t.Fatal(err)
	}
	if _, found := sent["link_code"]; found || sent["license_jws"] != pos.license.JWS || sent["server_id"] != serverID ||
		sent["app_version"] != "0.20.0" || len(sent) != 7 {
		t.Fatalf("cuerpo de la consulta: %v", sent)
	}
	// Etapa N3.1 (contrato 1.1.1): la vinculación lleva el branch_id de la consulta en expected_branch_id (fuera de la
	// firma: la nube simulada verifica la firma sin él), y el 200 responde ese branch_id.
	linked, err := api.AutoLink(ctx, pos.license.JWS, branchID)
	if err != nil || !contract.IsUUID(linked.Link.LinkID) || linked.Link.BranchName != "Centro" || !cloud.Linked(serverID) ||
		linked.Link.BranchID != branchID || linked.LinkResponse().Link.LinkID != linked.Link.LinkID {
		t.Fatalf("vincular sin clave: %+v %v", linked, err)
	}
	if err := json.Unmarshal(cloud.Requests()[len(cloud.Requests())-1].Body, &sent); err != nil {
		t.Fatal(err)
	}
	if _, found := sent["link_code"]; found || len(sent) != 8 || sent["expected_branch_id"] != branchID {
		t.Fatalf("cuerpo de la vinculación automática: %v", sent)
	}
	check, err = api.AutoLinkCheck(ctx, pos.license.JWS)
	if err != nil || check.Result != client.AutoLinkAlreadyLinked || check.Link == nil || check.Link.BranchName != "Centro" {
		t.Fatalf("ya vinculada: %+v %v", check, err)
	}
	// Recuperar: vincular otra vez conserva la vinculación. Sin expected_branch_id (vacío), el cuerpo de la 1.1.0.
	again, err := api.AutoLink(ctx, pos.license.JWS, "")
	if err != nil || again.Link.LinkID != linked.Link.LinkID || again.Link.BranchID != branchID {
		t.Fatalf("recuperar: %+v %v", again, err)
	}
	sent = nil
	if err := json.Unmarshal(cloud.Requests()[len(cloud.Requests())-1].Body, &sent); err != nil {
		t.Fatal(err)
	}
	if _, found := sent["expected_branch_id"]; found || len(sent) != 7 {
		t.Fatalf("cuerpo sin expected_branch_id: %v", sent)
	}
	// La bandera apagada no le importa al par que ya estaba vinculado; a otro sí.
	cloud.SetAutoLinkEnabled(false)
	if check, err := api.AutoLinkCheck(ctx, pos.license.JWS); err != nil || check.Result != client.AutoLinkAlreadyLinked {
		t.Fatalf("ya vinculada con la bandera apagada: %+v %v", check, err)
	}
	// Las firmas: la nube simulada exige el prefijo de cada ruta y un desafío propio por llamada.
	if cloud.Count(cloudtest.RouteAutoCheck) != 4 || cloud.Count(cloudtest.RouteAutoLink) != 2 {
		t.Fatalf("consultas %d y vinculaciones %d", cloud.Count(cloudtest.RouteAutoCheck), cloud.Count(cloudtest.RouteAutoLink))
	}
	noFailures(t, cloud)
}

// El reemplazo con aprobación (contrato 5 bis.8): con otra computadora vinculada, la consulta da
// replacement_pending_approval con el destino y «replacement» (null, pending, rejected); la vinculación responde 409 y
// guarda la solicitud; aprobada, la consulta dice ready con replaces_installation y la vinculación cierra la otra.
func TestClientAutoLinkReplacement(t *testing.T) {
	cloud := cloudtest.New(t, cloudtest.Options{})
	pos := newInstallation(t)
	api := newClient(cloud, pos.manager, nil)
	ctx := context.Background()
	serverID := pos.fixture.Installation.ServerID
	other := "4f0c0a6e-1a2b-4c3d-8e4f-5a6b7c8d9e0f"
	cloud.SetAutoBranch("Cuenta", "Sucursal")
	cloud.LinkOther(other)

	check, err := api.AutoLinkCheck(ctx, pos.license.JWS)
	if err != nil || check.Result != client.AutoLinkRejected || check.Error.Code != client.CodeReplacementPendingApproval ||
		check.Link == nil || !check.Link.ReplacesInstallation || check.Link.BranchName != "Sucursal" || check.Replacement != nil ||
		!strings.HasPrefix(check.Error.Message, "Esta sucursal ya está conectada desde otra computadora. Puedes") {
		t.Fatalf("sin solicitud: %+v %v", check, err)
	}
	_, err = api.AutoLink(ctx, pos.license.JWS, "")
	if apiError := client.AsAPIError(err); apiError == nil || apiError.HTTPStatus != 409 ||
		apiError.Code != client.CodeReplacementPendingApproval || !strings.Contains(apiError.Message, "Pedimos la aprobación") {
		t.Fatalf("pedir el cambio: %v", err)
	}
	check, err = api.AutoLinkCheck(ctx, pos.license.JWS)
	if err != nil || check.Replacement == nil || check.Replacement.Status != client.ReplacementPending ||
		check.Replacement.RequestedAt == "" || check.Replacement.DecidedAt != nil || !strings.HasPrefix(check.Error.Message, "Ya pediste") {
		t.Fatalf("pendiente: %+v %v", check, err)
	}
	cloud.DecideReplacement(serverID, false)
	check, err = api.AutoLinkCheck(ctx, pos.license.JWS)
	if err != nil || check.Replacement == nil || check.Replacement.Status != client.ReplacementRejected || check.Replacement.DecidedAt == nil {
		t.Fatalf("rechazada: %+v %v", check, err)
	}
	if _, err := api.AutoLink(ctx, pos.license.JWS, ""); client.AsAPIError(err) == nil {
		t.Fatalf("pedirlo otra vez: %v", err)
	}
	cloud.DecideReplacement(serverID, true)
	check, err = api.AutoLinkCheck(ctx, pos.license.JWS)
	if err != nil || check.Result != client.AutoLinkReady || !check.Link.ReplacesInstallation || check.Replacement != nil {
		t.Fatalf("aprobada: %+v %v", check, err)
	}
	if _, err := api.AutoLink(ctx, pos.license.JWS, ""); err != nil || !cloud.Linked(serverID) || cloud.Linked(other) ||
		cloud.UnlinkReason(other) != "replaced" {
		t.Fatalf("reemplazar: %v", err)
	}
	noFailures(t, cloud)
}

// Lo que el cliente no acepta de la consulta (un 200 sin lo que el contrato garantiza es invalid_response), la nube
// anterior a la 1.1.0 (404 not_found), un rechazo de la vinculación y el reintento con challenge_invalid.
func TestClientAutoLinkErrors(t *testing.T) {
	cloud := cloudtest.New(t, cloudtest.Options{})
	pos := newInstallation(t)
	api := newClient(cloud, pos.manager, nil)
	ctx := context.Background()
	var transport *client.TransportError
	for name, body := range map[string]string{
		"result desconocido":         `{"result":"maybe","link":null,"error":null,"cloud":null,"server_time":"2026-12-01T18:00:00.000000Z"}`,
		"ready sin link":             `{"result":"ready","link":null,"error":null,"cloud":null,"server_time":"2026-12-01T18:00:00.000000Z"}`,
		"already_linked sin nombres": `{"result":"already_linked","link":{"account_name":"","branch_name":"","replaces_installation":false},"error":null,"cloud":null,"server_time":"x"}`,
		"rejected sin error":         `{"result":"rejected","link":null,"error":null,"cloud":null,"server_time":"x"}`,
		"rejected sin código":        `{"result":"rejected","link":null,"error":{"code":"","message":"x","retryable":false,"details":{}},"cloud":null,"server_time":"x"}`,
		"reemplazo sin destino":      `{"result":"rejected","link":null,"error":{"code":"replacement_pending_approval","message":"x","retryable":false,"details":{}},"cloud":null,"replacement":null,"server_time":"x"}`,
		"no es JSON":                 `<html>`,
	} {
		reply := &cloudtest.Reply{Status: 200, Body: body}
		cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
			if request.Route == cloudtest.RouteAutoCheck {
				return reply
			}
			return nil
		})
		if _, err := api.AutoLinkCheck(ctx, pos.license.JWS); !errors.As(err, &transport) || transport.Reason != client.ReasonInvalidResponse {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Un código desconocido de una 1.x posterior en «error» se acepta (lo decide quien llama), con sus details.
	cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoCheck {
			return &cloudtest.Reply{Status: 200, Body: `{"result":"rejected","link":null,"error":{"code":"license_invalid","message":"m","retryable":false,"details":{"reason":"stale_revision"}},"cloud":null,"server_time":"x","otro":1}`}
		}
		return nil
	})
	check, err := api.AutoLinkCheck(ctx, pos.license.JWS)
	if reason, ok := check.Error.DetailString("reason"); err != nil || check.Cloud != nil || !ok || reason != "stale_revision" {
		t.Fatalf("license_invalid: %+v %v", check, err)
	}
	// Una nube anterior a la 1.1.0 no tiene la ruta: 404 not_found.
	cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoCheck {
			return cloudtest.ErrorReply(404, client.CodeNotFound, false, nil)
		}
		return nil
	})
	if apiError := client.AsAPIError(firstError(api.AutoLinkCheck(ctx, pos.license.JWS))); apiError == nil || apiError.Code != client.CodeNotFound {
		t.Fatalf("nube anterior: %+v", apiError)
	}
	// La vinculación rechazada es un *APIError con su código.
	cloud.SetHook(nil)
	if apiError := client.AsAPIError(firstError(api.AutoLink(ctx, pos.license.JWS, ""))); apiError == nil || apiError.HTTPStatus != 404 ||
		apiError.Code != client.CodeBranchNotReady || !apiError.Shaped {
		t.Fatalf("vincular sin sucursal: %+v", apiError)
	}
	// challenge_invalid: otro desafío y un solo reintento, en las dos rutas.
	for _, route := range []string{cloudtest.RouteAutoCheck, cloudtest.RouteAutoLink} {
		attempts := 0
		cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
			if request.Route == route {
				attempts++
				return cloudtest.ErrorReply(401, client.CodeChallengeInvalid, true, nil)
			}
			return nil
		})
		var err error
		if route == cloudtest.RouteAutoCheck {
			_, err = api.AutoLinkCheck(ctx, pos.license.JWS)
		} else {
			_, err = api.AutoLink(ctx, pos.license.JWS, "")
		}
		if apiError := client.AsAPIError(err); apiError == nil || apiError.Code != client.CodeChallengeInvalid || attempts != 2 {
			t.Fatalf("%s challenge_invalid dos veces: %v %d", route, err, attempts)
		}
	}
	cloud.SetHook(nil)
	// Sin licencia no se llama a nadie.
	before := len(cloud.Requests())
	if _, err := api.AutoLinkCheck(ctx, ""); err == nil {
		t.Fatal("sin licencia")
	}
	if _, err := api.AutoLink(ctx, "", ""); err == nil || len(cloud.Requests()) != before {
		t.Fatal("sin licencia se llegó a la nube")
	}
	noFailures(t, cloud)
}

// Etapa N3.1 (contrato 1.1.1): branch_mismatch es un *APIError (409, sin escribir nada); un expected_branch_id que no es
// un UUID en minúsculas nunca sale; un branch_id mal formado en la consulta o en el 200 es una respuesta sin la forma del
// contrato; y una nube 1.1.0 (sin branch_id) se tolera.
func TestClientAutoLinkBranchID(t *testing.T) {
	cloud := cloudtest.New(t, cloudtest.Options{})
	pos := newInstallation(t)
	api := newClient(cloud, pos.manager, nil)
	ctx := context.Background()
	serverID := pos.fixture.Installation.ServerID
	cloud.SetAutoBranch("Restaurante de Pruebas, S.A. de C.V.", "Centro")
	check, err := api.AutoLinkCheck(ctx, pos.license.JWS)
	if err != nil || check.Link == nil || !contract.IsUUID(check.Link.BranchID) {
		t.Fatalf("la consulta: %+v %v", check, err)
	}
	// Otra sucursal con la licencia: branch_mismatch, sin vincular.
	cloud.SetAutoBranch("Restaurante de Pruebas, S.A. de C.V.", "Centro")
	apiError := client.AsAPIError(firstError(api.AutoLink(ctx, pos.license.JWS, check.Link.BranchID)))
	if apiError == nil || apiError.HTTPStatus != 409 || apiError.Code != client.CodeBranchMismatch || apiError.Retryable ||
		apiError.Message == "" || cloud.Linked(serverID) {
		t.Fatalf("branch_mismatch: %+v", apiError)
	}
	// Mal formado: no sale nada.
	before := len(cloud.Requests())
	for _, value := range []string{"CENTRO", strings.ToUpper(cloud.AutoBranchID()), cloud.AutoBranchID() + " "} {
		if _, err := api.AutoLink(ctx, pos.license.JWS, value); err == nil || client.AsAPIError(err) != nil {
			t.Fatalf("expected_branch_id %q: %v", value, err)
		}
	}
	if len(cloud.Requests()) != before || cloud.Challenges() != 2 {
		t.Fatalf("un expected_branch_id mal formado llegó a la nube (%d desafíos)", cloud.Challenges())
	}
	// Un branch_id mal formado en la consulta o en el 200: invalid_response.
	var transport *client.TransportError
	cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoCheck {
			return &cloudtest.Reply{Status: 200, Body: `{"result":"ready","link":{"branch_id":"CENTRO","account_name":"A","branch_name":"B","replaces_installation":false},"error":null,"cloud":null,"server_time":"2026-12-13T18:00:00.000000Z"}`}
		}
		if request.Route == cloudtest.RouteAutoLink {
			return &cloudtest.Reply{Status: 200, Body: `{"link":{"link_id":"f6cd33f9-849f-4f11-884d-c4888a22492b","branch_id":"Centro","branch_name":"B","account_name":"A","linked_at":"2026-12-13T18:00:00.000000Z"}}`}
		}
		return nil
	})
	if _, err := api.AutoLinkCheck(ctx, pos.license.JWS); !errors.As(err, &transport) || transport.Reason != client.ReasonInvalidResponse {
		t.Fatalf("branch_id mal formado en la consulta: %v", err)
	}
	if _, err := api.AutoLink(ctx, pos.license.JWS, cloud.AutoBranchID()); !errors.As(err, &transport) ||
		transport.Reason != client.ReasonInvalidResponse {
		t.Fatalf("branch_id mal formado en el 200: %v", err)
	}
	cloud.SetHook(nil)
	// Una nube 1.1.0: sin branch_id en la consulta ni en el 200, y expected_branch_id se ignora.
	cloud.SetWithoutBranchID(true)
	check, err = api.AutoLinkCheck(ctx, pos.license.JWS)
	if err != nil || check.Result != client.AutoLinkReady || check.Link.BranchID != "" {
		t.Fatalf("la consulta de una nube 1.1.0: %+v %v", check, err)
	}
	linked, err := api.AutoLink(ctx, pos.license.JWS, "")
	if err != nil || linked.Link.BranchID != "" || !cloud.Linked(serverID) {
		t.Fatalf("vincular con una nube 1.1.0: %+v %v", linked, err)
	}
	noFailures(t, cloud)
}

// Una instalación copiada (o sin la huella comprobada) no firma: el cliente no envía nada y lo dice.
func TestClientSignatureRefused(t *testing.T) {
	cloud := cloudtest.New(t, cloudtest.Options{})
	pos := newInstallation(t)
	api := newClient(cloud, pos.manager, nil)
	if _, err := api.Link(context.Background(), linkCode, pos.license.JWS); err != nil {
		t.Fatal(err)
	}
	before := len(cloud.Requests())
	pos.fixture.SetMachine(licensingtest.OtherMachineID)
	copied := newClient(cloud, pos.fixture.Start(), nil)
	_, err := copied.Status(context.Background())
	var refused *client.SignatureError
	if !errors.As(err, &refused) || !errors.Is(err, licensing.ErrCopiedInstallation) {
		t.Fatalf("firma de una copia: %v", err)
	}
	if len(cloud.Requests()) != before {
		t.Fatal("una copia llegó a la nube")
	}
	noFailures(t, cloud)
}

// Contra una nube de otro entorno la firma no sirve: por eso se consulta la salud antes de vincular (contrato 3.2).
func TestClientOtherEnvironment(t *testing.T) {
	cloud := cloudtest.New(t, cloudtest.Options{Environment: contract.EnvironmentProduction})
	pos := newInstallation(t)
	api := newClient(cloud, pos.manager, nil)
	health, err := api.Health(context.Background())
	if err != nil || health.Environment == api.Environment() {
		t.Fatalf("salud de otro entorno: %+v %v", health, err)
	}
	_, err = api.Link(context.Background(), linkCode, pos.license.JWS)
	if apiError := client.AsAPIError(err); apiError == nil || apiError.Code != client.CodeSignatureInvalid {
		t.Fatalf("vincular en otro entorno: %v", err)
	}
}
