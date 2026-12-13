// Package client es el cliente HTTP del contrato de ADEL POS Cloud v1.1.1 (contracts/nube/v1; guía de integración,
// secciones 1.2, 1 bis, 3, 8 y 9). Etapa N1, Fase E; la conexión automática, etapa N3, Fase A; el identificador de la
// sucursal (expected_branch_id), etapa N3.1.
//
// Hace cada llamada como la pide el contrato, y nada más:
//
//   - GET /api/health (fuera de /api/v1, sin firma): el entorno de la nube, antes de vincular (sección 3.2).
//   - POST /links: un desafío «link», la prueba de posesión firmada y la licencia vigente del gestor (sección 5).
//   - POST /links/auto/check y POST /links/auto (sección 5 bis): como POST /links sin la clave, cada una con su propio
//     desafío «link» y su propio mensaje (ADELPOS-CLOUD-V1-AUTOLINK-CHECK o ADELPOS-CLOUD-V1-AUTOLINK). La consulta no
//     vincula; la vinculación solo la llama quien ya tiene la aceptación del aviso (cloudsync).
//   - GET /status, PUT /license, POST /batches (con gzip) y POST /unlink: cada intento pide **su propio desafío** y firma
//     con la hora de ese momento (secciones 4 y 6); el cuerpo de un lote se comprime al enviarlo y se firma tal como
//     viaja. Con «401 challenge_invalid» pide otro desafío y reintenta una vez (sección 7.2). Nada más se reintenta
//     aquí: cada código lo decide quien llama (el trabajo de envío o la ruta).
//
// La firma pasa siempre por el gestor de la licencia (licensing.(*Manager).SignCloud): la llave privada nunca sale de
// licensing, y una instalación copiada o sin la huella comprobada no puede firmar (*SignatureError). Cada petición tiene
// su plazo de 75 s (el contrato recomienda esperar por lo menos 60, sección 16.1), sin proxy ni redirecciones y con TLS
// verificado. En test_mode solo habla con direcciones de loopback, también al conectar: ninguna prueba llega a
// cloud.sicrat.com (como el cliente de licencias, licensing/client.go). La única excepción es AllowRemote
// (ADEL_CLOUD_ALLOW_REMOTE=1, etapa N2, N2-D4), que solo pide a mano la prueba contra la nube de pruebas real desde una
// instancia de desarrollo en test_mode, como ADEL_LICENSE_ALLOW_REMOTE; dentro de una prueba de Go, ni con ella pasa de
// loopback o 0.0.0.0 (revisión N2, R-5). El cliente nunca registra una licencia, una clave de conexión ni un cuerpo.
package client

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/licensing"
)

// Encabezados de una petición firmada (sección 6.1).
const (
	HeaderServerID    = "X-AdelPOS-Server-Id"
	HeaderPublicKey   = "X-AdelPOS-Public-Key"
	HeaderChallengeID = "X-AdelPOS-Challenge-Id"
	HeaderPOSTime     = "X-AdelPOS-POS-Time"
	HeaderSignature   = "X-AdelPOS-Signature"
)

// Propósitos de un desafío (sección 4).
const (
	PurposeLink    = "link"
	PurposeRequest = "request"
)

// Rutas de la API, relativas a la dirección base (que termina en /api/v1).
const (
	routeChallenges = "/challenges"
	routeLinks      = "/links"
	routeAutoCheck  = "/links/auto/check"
	routeAutoLink   = "/links/auto"
	routeStatus     = "/status"
	routeLicense    = "/license"
	routeBatches    = "/batches"
	routeUnlink     = "/unlink"
)

const (
	// RequestTimeout es el plazo de cada petición: más que los 60 s que recomienda el contrato (sección 16.1).
	RequestTimeout = 75 * time.Second
	// maxResponseBytes limita lo que se lee de una respuesta (todas son pequeñas).
	maxResponseBytes = 1 << 20
)

// Signer es lo que el cliente necesita del gestor de la licencia (lo cumple *licensing.Manager).
type Signer interface {
	// CloudIdentity es el par con que firmaría ahora: para pedir el desafío y armar el mensaje.
	CloudIdentity() (licensing.Installation, error)
	// SignCloud firma uno de los mensajes de la nube (vincular con clave, las dos rutas de la conexión automática o una
	// petición firmada) y devuelve la firma con el par que la hizo.
	SignCloud(message []byte) (licensing.CloudSignature, error)
}

// Options configura el cliente.
type Options struct {
	// BaseURL es la dirección base de la API (NormalizeBaseURL): termina en /api/v1.
	BaseURL string
	// Environment es el entorno que se firma: el de la licencia de la instalación (test o production, sección 3.2).
	Environment string
	// AppVersion es la versión de AD-EL POS («app_version» al vincular y User-Agent).
	AppVersion string
	// Signer firma (el gestor de la licencia).
	Signer Signer
	// TestMode: el servidor de las pruebas solo habla con direcciones de loopback, salvo AllowRemote.
	TestMode bool
	// AllowRemote quita la guarda de loopback de TestMode (ADEL_CLOUD_ALLOW_REMOTE=1, etapa N2, N2-D4: la prueba a mano
	// contra la nube de pruebas real desde una instancia de desarrollo). Sin TestMode no cambia nada. Lo demás sigue
	// igual: https verificado, sin proxy ni redirecciones. Dentro de una prueba de Go (testing.Testing(), revisión N2,
	// R-5) solo deja hablar con loopback o con 0.0.0.0 (la nube simulada con AnyAddress): ninguna prueba llega a una
	// nube real, escriba la dirección como la escriba. Un servidor arrancado con «serve» o el servicio no es una prueba
	// de Go, así que la excepción le sirve igual.
	AllowRemote bool
	// RootCAs reemplaza a las autoridades del sistema (pruebas con una nube simulada con TLS).
	RootCAs *x509.CertPool
	// Now es la hora del punto de venta que se firma (pos_time). Sin valor, time.Now.
	Now func() time.Time
	// Timeout reemplaza a RequestTimeout (pruebas).
	Timeout time.Duration
	// Logger recibe solo rutas, códigos y estados, nunca cuerpos.
	Logger *slog.Logger
}

// Client habla con una nube en nombre de la instalación. Es seguro para uso concurrente.
type Client struct {
	options Options
	base    *url.URL
	host    string
	health  string
	problem *TransportError
	http    *http.Client
	logger  *slog.Logger
}

// New prepara el cliente para una dirección. Una dirección inválida, o una que no es de loopback en test_mode (sin
// AllowRemote), no es un error aquí: cada llamada responde con su *TransportError (not_configured o
// remote_not_allowed).
func New(options Options) *Client {
	client := &Client{options: options, logger: options.Logger}
	if client.logger == nil {
		client.logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if client.options.Now == nil {
		client.options.Now = time.Now
	}
	if client.options.Timeout <= 0 {
		client.options.Timeout = RequestTimeout
	}
	normalized, err := NormalizeBaseURL(options.BaseURL)
	if err != nil || strings.TrimSpace(options.BaseURL) == "" {
		client.problem = &TransportError{Reason: ReasonNotConfigured}
	} else {
		client.base, _ = url.Parse(normalized)
		client.host, _ = contract.HostFromBaseURL(normalized)
		client.health, _ = contract.HealthURL(normalized)
		if !hostAllowed(options, client.base.Hostname()) {
			client.problem = &TransportError{Reason: ReasonRemoteNotAllowed}
		}
	}
	client.http = newHTTPClient(client.options)
	return client
}

// Problem es por qué este cliente no hablará con nadie (una dirección inválida, o una que no es de loopback en
// test_mode sin AllowRemote), o nil. Lo usa la consulta de fondo de la conexión automática (etapa N3) para no consultar
// una dirección que no está permitida, sin intentarlo.
func (client *Client) Problem() *TransportError {
	return client.problem
}

// BaseURL es la dirección base normalizada (vacía si no es válida).
func (client *Client) BaseURL() string {
	if client.base == nil {
		return ""
	}
	return client.base.String()
}

// insideGoTest dice si el código corre en una prueba de Go (un binario de «go test»). Es una variable solo para que la
// prueba de la guarda pueda simular un servidor de verdad.
var insideGoTest = testing.Testing

// loopbackGuard dice si el cliente solo puede hablar con loopback: en test_mode, salvo AllowRemote.
func loopbackGuard(options Options) bool {
	return options.TestMode && !options.AllowRemote
}

// testRemoteGuard dice si AllowRemote está dentro de una prueba de Go (revisión N2, R-5): entonces solo loopback o
// 0.0.0.0.
func testRemoteGuard(options Options) bool {
	return options.AllowRemote && insideGoTest()
}

// hostAllowed dice si el cliente puede hablar con un host (antes de resolverlo): en test_mode, solo loopback, salvo
// AllowRemote; con AllowRemote dentro de una prueba de Go, solo loopback o 0.0.0.0.
func hostAllowed(options Options, host string) bool {
	switch {
	case testRemoteGuard(options):
		return loopbackHost(host) || unspecifiedHost(host)
	case loopbackGuard(options):
		return loopbackHost(host)
	}
	return true
}

// unspecifiedHost: la dirección sin especificar (0.0.0.0 o ::), que en macOS y Linux llega a loopback sin salir de la
// computadora.
func unspecifiedHost(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsUnspecified()
}

// newHTTPClient: TLS 1.2 o más, sin proxy ni redirecciones y, en test_mode (sin AllowRemote), una conexión que se
// niega a cualquier dirección que no sea de loopback (también si un nombre la resuelve así); con AllowRemote dentro de
// una prueba de Go, una que solo acepta loopback o 0.0.0.0.
func newHTTPClient(options Options) *http.Client {
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	switch {
	case testRemoteGuard(options):
		dialer.Control = loopbackOrUnspecifiedOnly
	case loopbackGuard(options):
		dialer.Control = loopbackOnly
	}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: options.RootCAs},
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: options.Timeout,
		MaxIdleConns:          2,
		IdleConnTimeout:       60 * time.Second,
		ForceAttemptHTTP2:     true,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   options.Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

var errRemoteNotAllowed = errors.New("destino no permitido en el modo de pruebas")

// loopbackOnly es el control de la conexión en test_mode: solo direcciones de loopback, ya resueltas.
func loopbackOnly(_ string, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return errRemoteNotAllowed
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return errRemoteNotAllowed
	}
	return nil
}

// loopbackOrUnspecifiedOnly es el control de la conexión con AllowRemote dentro de una prueba de Go: loopback o
// 0.0.0.0, ya resueltas.
func loopbackOrUnspecifiedOnly(_ string, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return errRemoteNotAllowed
	}
	ip := net.ParseIP(host)
	if ip == nil || (!ip.IsLoopback() && !ip.IsUnspecified()) {
		return errRemoteNotAllowed
	}
	return nil
}

// --- Llamadas del contrato ---------------------------------------------------------------------------------------------

// Health consulta GET /api/health, sin firma y sin desafío (sección 6.4).
func (client *Client) Health(ctx context.Context) (*Health, error) {
	if client.problem != nil {
		return nil, client.problem
	}
	var response Health
	if err := client.do(ctx, http.MethodGet, client.health, nil, nil, &response); err != nil {
		return nil, err
	}
	if response.Environment == "" {
		return nil, &TransportError{Reason: ReasonInvalidResponse}
	}
	return &response, nil
}

// Environment es el entorno que firma este cliente.
func (client *Client) Environment() string {
	return client.options.Environment
}

// Link vincula la instalación con la sucursal de la clave (sección 5): pide un desafío «link», firma la prueba de
// posesión y envía la clave (normalizada y con sus guiones), el par, la licencia vigente del gestor, la versión y la
// hora. Con «challenge_invalid» lo intenta una vez más con otro desafío. La clave ya debe ser válida
// (contract.NormalizeLinkCode).
func (client *Client) Link(ctx context.Context, linkCode string, licenseJWS string) (*LinkResponse, error) {
	normalized, ok := contract.NormalizeLinkCode(linkCode)
	if !ok {
		return nil, errors.New("la clave de conexión no tiene el formato CLD-XXXX-XXXX-XXXX")
	}
	if licenseJWS == "" || len(licenseJWS) > contract.MaxLicenseJWSBytes {
		return nil, errors.New("la licencia no se puede presentar")
	}
	var response LinkResponse
	err := client.withChallengeRetry(func() error {
		return client.linkOnce(ctx, normalized, licenseJWS, &response)
	})
	if err != nil {
		return nil, err
	}
	if !contract.IsUUID(response.Link.LinkID) {
		return nil, &TransportError{Reason: ReasonInvalidResponse}
	}
	return &response, nil
}

func (client *Client) linkOnce(ctx context.Context, normalized, licenseJWS string, into *LinkResponse) error {
	if client.problem != nil {
		return client.problem
	}
	identity, err := client.options.Signer.CloudIdentity()
	if err != nil {
		return &SignatureError{Err: err}
	}
	challenge, err := client.requestChallenge(ctx, PurposeLink, identity)
	if err != nil {
		return err
	}
	posTime := contract.FormatInstant(client.options.Now())
	message, err := contract.LinkMessage(contract.LinkProof{
		Environment:           client.options.Environment,
		Host:                  client.host,
		ChallengeID:           challenge.ChallengeID,
		Nonce:                 challenge.Nonce,
		ServerID:              identity.ServerID,
		InstallationPublicKey: identity.PublicKey,
		LinkCode:              normalized,
		LicenseJWS:            licenseJWS,
		POSTime:               posTime,
	})
	if err != nil {
		return err
	}
	signature, err := client.options.Signer.SignCloud(message)
	if err != nil {
		return &SignatureError{Err: err}
	}
	body, err := json.Marshal(map[string]string{
		"link_code":               contract.FormatLinkCode(normalized),
		"server_id":               signature.ServerID,
		"installation_public_key": signature.PublicKey,
		"license_jws":             licenseJWS,
		"app_version":             client.appVersion(),
		"pos_time":                posTime,
		"challenge_id":            challenge.ChallengeID,
		"proof":                   signature.Signature,
	})
	if err != nil {
		return err
	}
	return client.do(ctx, http.MethodPost, client.endpoint(routeLinks), nil, body, into)
}

// AutoLinkCheck consulta POST /links/auto/check (sección 5 bis): qué pasaría al vincular sin clave, **sin vincular**.
// Pide un desafío «link», firma el mensaje ADELPOS-CLOUD-V1-AUTOLINK-CHECK y presenta el par, la licencia vigente del
// gestor, la versión y la hora. Con «challenge_invalid», una vez más con otro desafío. Desde la comprobación 4 la nube
// responde 200 (también con un rechazo, que viene en «error»); un 200 sin la forma del contrato es un *TransportError
// invalid_response. Una nube anterior a la 1.1.0 responde 404 not_found (un *APIError).
func (client *Client) AutoLinkCheck(ctx context.Context, licenseJWS string) (*AutoLinkCheckResponse, error) {
	if licenseJWS == "" || len(licenseJWS) > contract.MaxLicenseJWSBytes {
		return nil, errors.New("la licencia no se puede presentar")
	}
	var response AutoLinkCheckResponse
	err := client.withChallengeRetry(func() error {
		response = AutoLinkCheckResponse{}
		return client.autoLinkOnce(ctx, routeAutoCheck, contract.AutoLinkCheckMessage, licenseJWS, "", &response)
	})
	if err != nil {
		return nil, err
	}
	if !response.valid() {
		client.logger.Warn("cloud_invalid_response", "route", routeAutoCheck, "result", response.Result)
		return nil, &TransportError{Reason: ReasonInvalidResponse}
	}
	return &response, nil
}

// AutoLink vincula sin clave con POST /links/auto (sección 5 bis.7): como AutoLinkCheck, con su propio desafío y el
// mensaje ADELPOS-CLOUD-V1-AUTOLINK. Responde como Link (sección 5.6), con branch_id en «link» desde la versión 1.1.1.
// Los rechazos son *APIError (entre ellos replacement_pending_approval, con el que la nube guarda la solicitud de
// reemplazo, y branch_mismatch). Solo se llama cuando una persona ya aceptó el aviso: el cliente no lo comprueba (lo
// hacen la ruta y cloudsync).
//
// expectedBranchID es el branch_id de la consulta cuyo destino aceptó la persona (versión 1.1.1, sección 5 bis.3; etapa
// N3.1): va en el cuerpo como expected_branch_id, fuera del mensaje firmado, y la nube responde 409 branch_mismatch, sin
// escribir nada, si la sucursal de la licencia ya es otra. Vacío no se manda (una consulta de una nube 1.1.0). Si no es
// un UUID en minúsculas, no se llama a la nube.
func (client *Client) AutoLink(ctx context.Context, licenseJWS string, expectedBranchID string) (*AutoLinkResponse, error) {
	if licenseJWS == "" || len(licenseJWS) > contract.MaxLicenseJWSBytes {
		return nil, errors.New("la licencia no se puede presentar")
	}
	if expectedBranchID != "" && !contract.IsUUID(expectedBranchID) {
		return nil, errors.New("el identificador de la sucursal no tiene la forma del contrato")
	}
	var response AutoLinkResponse
	err := client.withChallengeRetry(func() error {
		return client.autoLinkOnce(ctx, routeAutoLink, contract.AutoLinkMessage, licenseJWS, expectedBranchID, &response)
	})
	if err != nil {
		return nil, err
	}
	if !contract.IsUUID(response.Link.LinkID) || (response.Link.BranchID != "" && !contract.IsUUID(response.Link.BranchID)) {
		return nil, &TransportError{Reason: ReasonInvalidResponse}
	}
	return &response, nil
}

// autoLinkOnce hace un intento de una de las dos rutas de la conexión automática: desafío «link», el mensaje de esa
// ruta (build), la firma del gestor y el cuerpo de POST /links sin «link_code» (sección 5 bis.3), con
// expected_branch_id si no está vacío (solo la vinculación lo manda; no entra en el mensaje firmado).
func (client *Client) autoLinkOnce(ctx context.Context, route string, build func(contract.AutoLinkProof) ([]byte, error),
	licenseJWS string, expectedBranchID string, into any) error {
	if client.problem != nil {
		return client.problem
	}
	identity, err := client.options.Signer.CloudIdentity()
	if err != nil {
		return &SignatureError{Err: err}
	}
	challenge, err := client.requestChallenge(ctx, PurposeLink, identity)
	if err != nil {
		return err
	}
	posTime := contract.FormatInstant(client.options.Now())
	message, err := build(contract.AutoLinkProof{
		Environment:           client.options.Environment,
		Host:                  client.host,
		ChallengeID:           challenge.ChallengeID,
		Nonce:                 challenge.Nonce,
		ServerID:              identity.ServerID,
		InstallationPublicKey: identity.PublicKey,
		LicenseJWS:            licenseJWS,
		POSTime:               posTime,
	})
	if err != nil {
		return err
	}
	signature, err := client.options.Signer.SignCloud(message)
	if err != nil {
		return &SignatureError{Err: err}
	}
	fields := map[string]string{
		"server_id":               signature.ServerID,
		"installation_public_key": signature.PublicKey,
		"license_jws":             licenseJWS,
		"app_version":             client.appVersion(),
		"pos_time":                posTime,
		"challenge_id":            challenge.ChallengeID,
		"proof":                   signature.Signature,
	}
	if expectedBranchID != "" {
		fields["expected_branch_id"] = expectedBranchID
	}
	body, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return client.do(ctx, http.MethodPost, client.endpoint(route), nil, body, into)
}

// Status consulta GET /status, firmada (sección 13).
func (client *Client) Status(ctx context.Context) (*StatusResponse, error) {
	var response StatusResponse
	if err := client.signed(ctx, http.MethodGet, routeStatus, "", nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

// DeliverLicense entrega la licencia vigente con PUT /license, firmada (sección 15.2).
func (client *Client) DeliverLicense(ctx context.Context, licenseJWS string) (*LicenseResponse, error) {
	if licenseJWS == "" || len(licenseJWS) > contract.MaxLicenseJWSBytes {
		return nil, errors.New("la licencia no se puede entregar")
	}
	body, err := json.Marshal(map[string]string{"license_jws": licenseJWS})
	if err != nil {
		return nil, err
	}
	var response LicenseResponse
	if err := client.signed(ctx, http.MethodPut, routeLicense, "", body, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

// SendBatch envía un lote con POST /batches (sección 8). body es el cuerpo exacto guardado, sin comprimir: se comprime
// con gzip en cada intento y se firma tal como viaja. Si ya pasa de los límites del contrato (32 MiB sin comprimir o
// 4 MiB comprimido) no se envía: responde un *APIError local payload_too_large, para que se divida.
func (client *Client) SendBatch(ctx context.Context, body []byte) (*BatchResponse, error) {
	tooLarge := &APIError{HTTPStatus: http.StatusRequestEntityTooLarge, Code: CodePayloadTooLarge,
		Message: messagePayloadTooLarge, Local: true, Details: map[string]json.RawMessage{}}
	if len(body) > contract.MaxDecompressedBatchBytes {
		return nil, tooLarge
	}
	packed, err := gzipBody(body)
	if err != nil {
		return nil, err
	}
	if len(packed) > contract.MaxBatchBodyBytes {
		return nil, tooLarge
	}
	var response BatchResponse
	if err := client.signed(ctx, http.MethodPost, routeBatches, contract.GzipContentEncoding, packed, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

// Unlink desvincula la instalación con POST /unlink, firmada (sección 6.4; motivo by_installation).
func (client *Client) Unlink(ctx context.Context) (*UnlinkResponse, error) {
	var response UnlinkResponse
	if err := client.signed(ctx, http.MethodPost, routeUnlink, "", []byte("{}"), &response); err != nil {
		return nil, err
	}
	return &response, nil
}

// gzipBody comprime el cuerpo de un lote.
func gzipBody(body []byte) ([]byte, error) {
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write(body); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return packed.Bytes(), nil
}

// --- Firmar y enviar ---------------------------------------------------------------------------------------------------

// withChallengeRetry hace la llamada y, si la nube responde «challenge_invalid», la repite una vez (con otro desafío).
func (client *Client) withChallengeRetry(call func() error) error {
	err := call()
	if apiError := AsAPIError(err); apiError != nil && apiError.Code == CodeChallengeInvalid {
		client.logger.Warn("cloud_challenge_retry")
		err = call()
	}
	return err
}

// signed hace una petición firmada (sección 6): desafío «request», mensaje con el cuerpo tal como viaja, firma del
// gestor y los cinco encabezados. Con «challenge_invalid», otra vez con otro desafío.
func (client *Client) signed(ctx context.Context, method, route, encoding string, body []byte, into any) error {
	return client.withChallengeRetry(func() error {
		return client.signedOnce(ctx, method, route, encoding, body, into)
	})
}

func (client *Client) signedOnce(ctx context.Context, method, route, encoding string, body []byte, into any) error {
	if client.problem != nil {
		return client.problem
	}
	if encoding == "" && len(body) > contract.MaxRequestBodyBytes {
		return errors.New("el cuerpo de la petición pasa del límite del contrato")
	}
	identity, err := client.options.Signer.CloudIdentity()
	if err != nil {
		return &SignatureError{Err: err}
	}
	challenge, err := client.requestChallenge(ctx, PurposeRequest, identity)
	if err != nil {
		return err
	}
	posTime := contract.FormatInstant(client.options.Now())
	message, err := contract.RequestMessage(contract.SignedRequest{
		Environment:           client.options.Environment,
		Host:                  client.host,
		Method:                method,
		Path:                  client.path(route),
		ContentEncoding:       encoding,
		ChallengeID:           challenge.ChallengeID,
		Nonce:                 challenge.Nonce,
		ServerID:              identity.ServerID,
		InstallationPublicKey: identity.PublicKey,
		POSTime:               posTime,
		Body:                  body,
	})
	if err != nil {
		return err
	}
	signature, err := client.options.Signer.SignCloud(message)
	if err != nil {
		return &SignatureError{Err: err}
	}
	headers := map[string]string{
		HeaderServerID:    signature.ServerID,
		HeaderPublicKey:   signature.PublicKey,
		HeaderChallengeID: challenge.ChallengeID,
		HeaderPOSTime:     posTime,
		HeaderSignature:   signature.Signature,
	}
	if encoding != "" {
		headers["Content-Encoding"] = encoding
	}
	return client.do(ctx, method, client.endpoint(route), headers, body, into)
}

// requestChallenge pide un desafío para el par (sección 4) y comprueba su forma antes de usarlo en un mensaje.
func (client *Client) requestChallenge(ctx context.Context, purpose string, identity licensing.Installation) (*challenge, error) {
	body, err := json.Marshal(map[string]string{
		"purpose":                 purpose,
		"server_id":               identity.ServerID,
		"installation_public_key": identity.PublicKey,
	})
	if err != nil {
		return nil, err
	}
	var response challenge
	if err := client.do(ctx, http.MethodPost, client.endpoint(routeChallenges), nil, body, &response); err != nil {
		return nil, err
	}
	if !contract.IsUUID(response.ChallengeID) || !contract.ValidNonce(response.Nonce) {
		client.logger.Warn("cloud_invalid_response", "route", routeChallenges)
		return nil, &TransportError{Reason: ReasonInvalidResponse}
	}
	return &response, nil
}

// endpoint es la dirección completa de una ruta de la API.
func (client *Client) endpoint(route string) string {
	return client.base.String() + route
}

// path es la ruta exacta como se envía, la que va en el mensaje firmado (/api/v1/batches).
func (client *Client) path(route string) string {
	return client.base.EscapedPath() + route
}

func (client *Client) appVersion() string {
	version := strings.TrimSpace(client.options.AppVersion)
	if !contract.ValidAppVersion(version) {
		return "0.0.0"
	}
	return version
}

// do hace la petición y lee la respuesta: con 200 la decodifica en into; con cualquier otro estado devuelve un
// *APIError; sin respuesta, un *TransportError.
func (client *Client) do(ctx context.Context, method, address string, headers map[string]string, body []byte, into any) error {
	requestCtx, cancel := context.WithTimeout(ctx, client.options.Timeout)
	defer cancel()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(requestCtx, method, address, reader)
	if err != nil {
		return &TransportError{Reason: ReasonNotConfigured}
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "AD-EL POS/"+client.appVersion())
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response, err := client.http.Do(request)
	if err != nil {
		transport := classifyTransport(err)
		client.logger.Warn("cloud_unreachable", "method", method, "reason", transport.Reason)
		return transport
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return classifyTransport(err)
	}
	if len(payload) > maxResponseBytes {
		return &TransportError{Reason: ReasonInvalidResponse}
	}
	if response.StatusCode == http.StatusOK {
		if err := json.Unmarshal(payload, into); err != nil {
			client.logger.Warn("cloud_invalid_response", "method", method)
			return &TransportError{Reason: ReasonInvalidResponse}
		}
		return nil
	}
	apiError := parseAPIError(response.StatusCode, response.Header.Get("Retry-After"), payload)
	client.logger.Warn("cloud_error", "method", method, "http_status", apiError.HTTPStatus, "code", apiError.Code,
		"shaped", apiError.Shaped)
	return apiError
}

// classifyTransport da el motivo de una falla sin respuesta.
func classifyTransport(err error) *TransportError {
	if errors.Is(err, errRemoteNotAllowed) {
		return &TransportError{Reason: ReasonRemoteNotAllowed}
	}
	var certificate *tls.CertificateVerificationError
	var unknownAuthority x509.UnknownAuthorityError
	var hostname x509.HostnameError
	var invalid x509.CertificateInvalidError
	if errors.As(err, &certificate) || errors.As(err, &unknownAuthority) || errors.As(err, &hostname) || errors.As(err, &invalid) {
		return &TransportError{Reason: ReasonTLS}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &TransportError{Reason: ReasonTimeout}
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return &TransportError{Reason: ReasonTimeout}
	}
	return &TransportError{Reason: ReasonNetwork}
}
