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
		"HTTPS://Cloud.Sicrat.com:443/api/v1": "https://cloud.sicrat.com:443/api/v1",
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
	// El host de la firma sale de la dirección guardada: sin el puerto normal de su esquema (contrato 3.3).
	normalized, _ := client.NormalizeBaseURL("https://cloud.sicrat.com:443")
	if host, _ := contract.HostFromBaseURL(normalized); host != "cloud.sicrat.com" {
		t.Fatalf("host: %q", host)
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
