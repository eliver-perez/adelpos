// Package cloudtest es una nube simulada para las pruebas automáticas del envío a ADEL POS Cloud (etapa N1, Fase E): un
// httptest.Server en loopback que habla el contrato v1.1.1 lo suficiente para probar el cliente, el trabajo de envío y
// las rutas, y que **comprueba cada firma** como la nube (contrato, secciones 4, 5.3, 5.4, 5 bis.4, 5 bis.5, 6.2 y 6.3):
// el desafío de un solo uso, de su propósito y de su par, el mensaje armado con lo que de verdad llegó (host, método,
// ruta, compresión, hora y el SHA-256 del cuerpo tal como viajó; en la conexión automática, el prefijo de **esa** ruta)
// y la firma Ed25519 con la llave pública que se presentó. Lo que no cuadra responde como la nube y queda contado en
// Failures: una prueba exige que sea cero.
//
// Cada ruta responde lo normal (vincular, la conexión automática con su sucursal, estado, licencia, lotes en orden y
// desvincular), y una prueba puede cambiar la respuesta con Hook (un error del contrato, una respuesta sin su forma,
// una espera…). Desde la etapa N3.1 la sucursal de la conexión automática tiene su branch_id (contrato 1.1.1), y la nube
// simulada puede hacerse pasar por una 1.1.0 (SetWithoutBranchID). Solo lo importan archivos de prueba: fuera de una prueba (testing.Testing) no arma nada. Nunca habla
// con cloud.sicrat.com.
package cloudtest

import (
	"bytes"
	"compress/gzip"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// Rutas que distingue la nube simulada.
const (
	RouteHealth     = "health"
	RouteChallenges = "challenges"
	RouteLinks      = "links"
	RouteStatus     = "status"
	RouteLicense    = "license"
	RouteBatches    = "batches"
	RouteUnlink     = "unlink"
	// Las dos rutas de la conexión automática (versión 1.1.0, etapa N3).
	RouteAutoCheck = "links/auto/check"
	RouteAutoLink  = "links/auto"
)

// Request es lo que llegó a una ruta, ya verificado.
type Request struct {
	Route  string
	Method string
	Header http.Header
	// Body es el cuerpo ya descomprimido (en un lote con gzip) o tal como llegó.
	Body []byte
	// Encoding es el Content-Encoding que llegó.
	Encoding string
	// Batch es el lote leído (solo en RouteBatches).
	Batch *contract.Batch
	// ServerID es el del par que firmó (o que pidió el desafío, o que vincula).
	ServerID string
}

// Reply es una respuesta que una prueba fija con Hook.
type Reply struct {
	Status int
	Header map[string]string
	Body   string
	// Delay espera antes de responder (una nube lenta); se corta si el cliente abandona la petición.
	Delay time.Duration
}

// ErrorReply arma un error con la forma del contrato (sección 7.1).
func ErrorReply(status int, code string, retryable bool, details map[string]any) *Reply {
	if details == nil {
		details = map[string]any{}
	}
	body, _ := json.Marshal(map[string]any{
		"error": map[string]any{
			"code":      code,
			"message":   "Mensaje de la nube simulada para " + code + ".",
			"retryable": retryable,
			"details":   details,
		},
		"server_time": contract.FormatInstant(time.Now()),
	})
	return &Reply{Status: status, Body: string(body)}
}

// Options configura la nube simulada.
type Options struct {
	// Environment es el de GET /api/health y el que se exige en las firmas («test» si va vacío).
	Environment string
	// TLS sirve con https (httptest.NewTLSServer); sin él, http en loopback (la nube local de pruebas).
	TLS bool
	// AnyAddress (etapa N2, N2-D4; implica TLS) sirve con un certificado propio que también vale para 0.0.0.0: la
	// dirección https://0.0.0.0:<puerto> (AnyAddressURL) no es de loopback para la guarda de test_mode, pero en macOS y
	// Linux llega a este servidor sin salir de la computadora. Sirve para probar ADEL_CLOUD_ALLOW_REMOTE sin llamar a
	// ningún servidor real. Solo GET /api/health responde por esa dirección: las firmas llevan el host de BaseURL.
	AnyAddress bool
}

// link es la vinculación de un par.
type link struct {
	id string
	// branchID es la sucursal de la conexión automática a la que pertenece (vacío en las vinculaciones con la clave, que
	// se reconocen por sus nombres).
	branchID     string
	branch       string
	account      string
	linkedAt     time.Time
	unlinked     bool
	unlinkReason string
}

type challengeRecord struct {
	nonce     string
	purpose   string
	serverID  string
	publicKey string
	used      bool
	expires   time.Time
}

// Server es la nube simulada.
type Server struct {
	t           *testing.T
	server      *httptest.Server
	environment string

	mutex      sync.Mutex
	hook       func(Request) *Reply
	challenges map[string]*challengeRecord
	links      map[string]*link
	// lastSequence es la última secuencia aceptada por época y flujo; batchIDs, los lotes aceptados por batch_id.
	lastSequence map[string]int64
	batchIDs     map[string]string
	epoch        *string
	// Lo recibido, para las pruebas.
	requests  []Request
	failures  []string
	licenses  []string
	cloudOK   bool
	legacy    []string
	revisions map[string]int64
	// checkpoints da «checkpoints» de la respuesta de cada lote aceptado (nil: la lista vacía).
	checkpoints func(*contract.Batch) []Checkpoint
	// auto es la sucursal de la conexión automática (nil: no existe, branch_not_ready).
	auto *autoBranch
	// withoutBranchID hace pasar la nube por una 1.1.0 (etapa N3.1): ni la consulta ni la vinculación traen branch_id, y
	// expected_branch_id se ignora. ignoreExpected solo lo ignora (una nube que no hace la comprobación 6 bis): sirve para
	// probar que AD-EL POS no adopta un 200 con otra sucursal.
	withoutBranchID bool
	ignoreExpected  bool
}

// autoBranch es la sucursal registrada con el license_id de la instalación (contrato 5 bis.1), con su bandera
// «Conexión automática» (5 bis.9) y las solicitudes de reemplazo de cada par (5 bis.8).
type autoBranch struct {
	// id es su branch_id (contrato 1.1.1): cambia al mover la licencia a otra sucursal (SetAutoBranch), no al renombrarla.
	id        string
	account   string
	branch    string
	enabled   bool
	suspended bool
	requests  map[string]*replacementRecord
}

// replacementRecord es la última solicitud de reemplazo de un par: pending, approved (vale para vincular), rejected o
// expired. La que ya sirvió para vincular se borra (la consulta responde null).
type replacementRecord struct {
	status      string
	requestedAt time.Time
	decidedAt   *time.Time
}

// Checkpoint es el resultado de un corte de control en la respuesta de un lote (contrato 8.7 y 12.4).
type Checkpoint struct {
	ID     string `json:"id"`
	Result string `json:"result"`
}

// New arranca la nube simulada; se cierra sola al terminar la prueba.
func New(t *testing.T, options Options) *Server {
	t.Helper()
	if !testing.Testing() {
		panic("cloudtest solo se usa en las pruebas")
	}
	server := &Server{
		t:            t,
		environment:  options.Environment,
		challenges:   map[string]*challengeRecord{},
		links:        map[string]*link{},
		lastSequence: map[string]int64{},
		batchIDs:     map[string]string{},
		cloudOK:      true,
		legacy:       []string{},
		revisions:    map[string]int64{},
	}
	if server.environment == "" {
		server.environment = contract.EnvironmentTest
	}
	handler := http.HandlerFunc(server.serve)
	if options.AnyAddress {
		server.server = httptest.NewUnstartedServer(handler)
		server.server.TLS = &tls.Config{Certificates: []tls.Certificate{anyAddressCertificate(t)}}
		server.server.StartTLS()
	} else if options.TLS {
		server.server = httptest.NewTLSServer(handler)
	} else {
		server.server = httptest.NewServer(handler)
	}
	t.Cleanup(server.server.Close)
	return server
}

// BaseURL es la dirección base de la API (termina en /api/v1).
func (server *Server) BaseURL() string {
	return server.server.URL + "/api/v1"
}

// Address es la dirección sin /api/v1 (como la escribiría el usuario).
func (server *Server) Address() string {
	return server.server.URL
}

// AnyAddressURL es https://0.0.0.0:<puerto> de un servidor con AnyAddress (sin /api/v1).
func (server *Server) AnyAddressURL() string {
	address := server.server.Listener.Addr().(*net.TCPAddr)
	return "https://0.0.0.0:" + strconv.Itoa(address.Port)
}

// anyAddressCertificate es un certificado de prueba, de una hora, para 127.0.0.1, ::1 y 0.0.0.0.
func anyAddressCertificate(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "nube simulada"},
		NotBefore:             time.Now().Add(-time.Minute),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		IPAddresses:           []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback, net.IPv4zero},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// HTTPServer es el httptest.Server (para su certificado en las pruebas con TLS).
func (server *Server) HTTPServer() *httptest.Server {
	return server.server
}

// SetHook fija la función que puede cambiar la respuesta de cada ruta (nil: lo normal). Se llama después de verificar la
// firma; si devuelve nil, la ruta responde lo normal.
func (server *Server) SetHook(hook func(Request) *Reply) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.hook = hook
}

// SetCloudActive fija «cloud.active» de las respuestas y si los lotes se aceptan (falso: 403 cloud_inactive).
func (server *Server) SetCloudActive(active bool) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.cloudOK = active
}

// SetCheckpoints fija la lista «checkpoints» de la respuesta de cada lote aceptado (también de uno repetido): answer
// recibe el lote y la devuelve; nil vuelve a la lista vacía. La nube simulada no compara nada: lo decide la prueba
// (etapa N2, N2-D3). answer corre con el servidor ocupado: no debe llamar a sus métodos.
func (server *Server) SetCheckpoints(answer func(*contract.Batch) []Checkpoint) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.checkpoints = answer
}

// AnswerCheckpoints responde result a cada ledger_checkpoint del lote, en su orden (para SetCheckpoints).
func AnswerCheckpoints(result string) func(*contract.Batch) []Checkpoint {
	return func(batch *contract.Batch) []Checkpoint {
		answers := []Checkpoint{}
		for _, record := range batch.Records {
			if record.Type == contract.TypeLedgerCheckpoint {
				answers = append(answers, Checkpoint{ID: record.ID, Result: result})
			}
		}
		return answers
	}
}

// SetLegacyComplete fija data.legacy_batches_complete.
func (server *Server) SetLegacyComplete(ids []string) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.legacy = append([]string{}, ids...)
}

// SetLicenseRevision fija la revisión que la nube tiene de un license_id (cloud.license_revision).
func (server *Server) SetLicenseRevision(licenseID string, revision int64) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.revisions[licenseID] = revision
}

// Unlink cierra la vinculación de un par desde la nube (por el dueño o el personal). Con by_admin o by_owner apaga la
// bandera «Conexión automática» de la sucursal de la conexión automática, si es la suya (contrato 5 bis.9).
func (server *Server) Unlink(serverID, reason string) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	if current, found := server.links[serverID]; found {
		current.unlinked = true
		current.unlinkReason = reason
		if server.auto != nil && (reason == "by_admin" || reason == "by_owner") && server.inAutoBranchLocked(current) {
			server.auto.enabled = false
		}
	}
}

// SetAutoBranch crea la sucursal de la conexión automática con su cuenta y su nombre, con la bandera encendida, sin
// suspender y sin solicitudes (como la crea el propietario, contrato 5 bis.1 y 5 bis.9). Es una sucursal nueva, con su
// propio branch_id: llamarla otra vez es mover la licencia a otra sucursal, aunque tenga los mismos nombres.
func (server *Server) SetAutoBranch(account, branch string) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.auto = &autoBranch{id: newUUID(), account: account, branch: branch, enabled: true,
		requests: map[string]*replacementRecord{}}
}

// RenameAutoBranch cambia el nombre de la cuenta y el de la sucursal de la conexión automática sin cambiar su branch_id
// (el propietario la renombra): las vinculaciones de esa sucursal responden con los nombres nuevos.
func (server *Server) RenameAutoBranch(account, branch string) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	for _, current := range server.links {
		if current.branchID != "" && current.branchID == server.auto.id {
			current.account, current.branch = account, branch
		}
	}
	server.auto.account, server.auto.branch = account, branch
}

// AutoBranchID es el branch_id de la sucursal de la conexión automática («» si no existe).
func (server *Server) AutoBranchID() string {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	if server.auto == nil {
		return ""
	}
	return server.auto.id
}

// SetWithoutBranchID hace pasar la nube por una 1.1.0 (sin branch_id ni la comprobación 6 bis) o la vuelve a la 1.1.1.
func (server *Server) SetWithoutBranchID(without bool) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.withoutBranchID = without
}

// SetIgnoreExpectedBranch hace que la vinculación ignore expected_branch_id (sin la comprobación 6 bis), pero siga
// respondiendo el branch_id de la sucursal en la consulta y en el 200.
func (server *Server) SetIgnoreExpectedBranch(ignore bool) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.ignoreExpected = ignore
}

// inAutoBranchLocked dice si una vinculación es de la sucursal de la conexión automática: por su branch_id, o por los
// nombres si se hizo con la clave (con el mutex tomado).
func (server *Server) inAutoBranchLocked(current *link) bool {
	if server.auto == nil {
		return false
	}
	if current.branchID != "" {
		return current.branchID == server.auto.id
	}
	return current.branch == server.auto.branch && current.account == server.auto.account
}

// SetAutoLinkEnabled enciende o apaga la bandera «Conexión automática» de la sucursal (debe existir).
func (server *Server) SetAutoLinkEnabled(enabled bool) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.auto.enabled = enabled
}

// SetBranchSuspended suspende (o reactiva) la sucursal: la conexión automática responde account_suspended.
func (server *Server) SetBranchSuspended(suspended bool) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.auto.suspended = suspended
}

// LinkOther vincula otra instalación (otro par) a la sucursal de la conexión automática: «la otra computadora».
func (server *Server) LinkOther(serverID string) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.links[serverID] = &link{id: newUUID(), branchID: server.auto.id, branch: server.auto.branch,
		account: server.auto.account, linkedAt: time.Now()}
}

// DecideReplacement aprueba o rechaza la solicitud de reemplazo de un par, como el propietario en el panel (5 bis.8).
func (server *Server) DecideReplacement(serverID string, approve bool) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	record := server.auto.requests[serverID]
	if record == nil {
		server.t.Errorf("cloudtest: el par %s no tiene una solicitud de reemplazo", serverID)
		return
	}
	now := time.Now()
	record.decidedAt = &now
	record.status = "rejected"
	if approve {
		record.status = "approved"
	}
}

// ExpireReplacement vence la aprobación de la solicitud de un par sin usarse (decided_at queda en la aprobación).
func (server *Server) ExpireReplacement(serverID string) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	if record := server.auto.requests[serverID]; record != nil && record.status == "approved" {
		record.status = "expired"
	}
}

// ReplacementStatus es el estado de la última solicitud de reemplazo de un par («» si no hay).
func (server *Server) ReplacementStatus(serverID string) string {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	if server.auto == nil || server.auto.requests[serverID] == nil {
		return ""
	}
	return server.auto.requests[serverID].status
}

// UnlinkReason es el motivo con que se cerró la vinculación de un par («» si sigue activa o no existe).
func (server *Server) UnlinkReason(serverID string) string {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	if current, found := server.links[serverID]; found && current.unlinked {
		return current.unlinkReason
	}
	return ""
}

// Linked dice si el par tiene una vinculación activa.
func (server *Server) Linked(serverID string) bool {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	current, found := server.links[serverID]
	return found && !current.unlinked
}

// Requests son las peticiones verificadas que llegaron, en orden (sin los desafíos).
func (server *Server) Requests() []Request {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return append([]Request{}, server.requests...)
}

// Count cuenta las peticiones de una ruta.
func (server *Server) Count(route string) int {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	count := 0
	for _, request := range server.requests {
		if request.Route == route {
			count++
		}
	}
	return count
}

// Challenges cuenta los desafíos entregados (de cualquier propósito; Requests no los incluye).
func (server *Server) Challenges() int {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return len(server.challenges)
}

// Batches son los lotes recibidos (verificados), en orden.
func (server *Server) Batches() []*contract.Batch {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	batches := []*contract.Batch{}
	for _, request := range server.requests {
		if request.Batch != nil {
			batches = append(batches, request.Batch)
		}
	}
	return batches
}

// Licenses son las licencias entregadas con PUT /license, en orden.
func (server *Server) Licenses() []string {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return append([]string{}, server.licenses...)
}

// Failures son las firmas, desafíos o formas que no cuadraron (una prueba exige que esté vacía).
func (server *Server) Failures() []string {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return append([]string{}, server.failures...)
}

// --- Atender ----------------------------------------------------------------------------------------------------------

func (server *Server) serve(writer http.ResponseWriter, request *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(request.Body, contract.MaxBatchBodyBytes+1))
	if err != nil {
		server.write(writer, request, ErrorReply(400, "invalid_request", false, nil))
		return
	}
	if request.URL.Path == "/api/health" && request.Method == http.MethodGet {
		server.respond(writer, request, Request{Route: RouteHealth, Method: request.Method, Header: request.Header},
			func() *Reply {
				return jsonReply(200, map[string]any{"status": "ok", "environment": server.environment})
			})
		return
	}
	route := strings.TrimPrefix(request.URL.Path, "/api/v1/")
	switch {
	case route == RouteChallenges && request.Method == http.MethodPost:
		server.serveChallenge(writer, request, raw)
	case route == RouteLinks && request.Method == http.MethodPost:
		server.serveLink(writer, request, raw)
	case (route == RouteAutoCheck || route == RouteAutoLink) && request.Method == http.MethodPost:
		server.serveAuto(writer, request, route, raw)
	case route == RouteStatus && request.Method == http.MethodGet,
		route == RouteLicense && request.Method == http.MethodPut,
		route == RouteBatches && request.Method == http.MethodPost,
		route == RouteUnlink && request.Method == http.MethodPost:
		server.serveSigned(writer, request, route, raw)
	default:
		server.write(writer, request, ErrorReply(404, "not_found", false, nil))
	}
}

// respond aplica el gancho de la prueba o la respuesta normal.
func (server *Server) respond(writer http.ResponseWriter, request *http.Request, received Request, normal func() *Reply) {
	server.mutex.Lock()
	hook := server.hook
	if received.Route != RouteChallenges {
		server.requests = append(server.requests, received)
	}
	server.mutex.Unlock()
	var reply *Reply
	if hook != nil {
		reply = hook(received)
	}
	if reply == nil {
		reply = normal()
	}
	server.write(writer, request, reply)
}

func (server *Server) write(writer http.ResponseWriter, request *http.Request, reply *Reply) {
	if reply.Delay > 0 {
		select {
		case <-time.After(reply.Delay):
		case <-request.Context().Done():
			return
		}
	}
	for name, value := range reply.Header {
		writer.Header().Set(name, value)
	}
	if writer.Header().Get("Content-Type") == "" {
		writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	}
	writer.Header().Set("Cache-Control", "no-store")
	writer.WriteHeader(reply.Status)
	_, _ = io.WriteString(writer, reply.Body)
}

func (server *Server) fail(writer http.ResponseWriter, request *http.Request, reply *Reply, problem string) {
	server.mutex.Lock()
	server.failures = append(server.failures, problem)
	server.mutex.Unlock()
	server.write(writer, request, reply)
}

func jsonReply(status int, value any) *Reply {
	body, _ := json.Marshal(value)
	return &Reply{Status: status, Body: string(body)}
}

func (server *Server) serveChallenge(writer http.ResponseWriter, request *http.Request, raw []byte) {
	var input struct {
		Purpose   string `json:"purpose"`
		ServerID  string `json:"server_id"`
		PublicKey string `json:"installation_public_key"`
	}
	if json.Unmarshal(raw, &input) != nil || (input.Purpose != "link" && input.Purpose != "request") ||
		!contract.IsUUIDv4(input.ServerID) || !validPublicKey(input.PublicKey) ||
		request.Header.Get("Content-Type") != "application/json" {
		server.fail(writer, request, ErrorReply(400, "invalid_request", false, map[string]any{"field": "body"}), "desafío inválido")
		return
	}
	received := Request{Route: RouteChallenges, Method: request.Method, Header: request.Header, Body: raw, ServerID: input.ServerID}
	server.respond(writer, request, received, func() *Reply {
		server.mutex.Lock()
		defer server.mutex.Unlock()
		if input.Purpose == "request" {
			current, found := server.links[input.ServerID]
			if !found {
				return ErrorReply(403, "installation_not_linked", false, nil)
			}
			if current.unlinked {
				return ErrorReply(403, "installation_unlinked", false, map[string]any{"reason": current.unlinkReason,
					"unlinked_at": contract.FormatInstant(time.Now())})
			}
		}
		id := newUUID()
		nonce := make([]byte, contract.NonceSize)
		_, _ = rand.Read(nonce)
		record := &challengeRecord{nonce: contract.EncodeBase64URL(nonce), purpose: input.Purpose, serverID: input.ServerID,
			publicKey: input.PublicKey, expires: time.Now().Add(5 * time.Minute)}
		server.challenges[id] = record
		return jsonReply(200, map[string]any{"challenge_id": id, "nonce": record.nonce,
			"expires_at": contract.FormatInstant(record.expires), "server_time": contract.FormatInstant(time.Now())})
	})
}

// consume gasta el desafío (en el primer intento, salga bien o mal) y lo devuelve si era de ese propósito y ese par.
func (server *Server) consume(id, purpose, serverID, publicKey string) (*challengeRecord, bool) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	record, found := server.challenges[id]
	if !found || record.used || time.Now().After(record.expires) {
		return nil, false
	}
	record.used = true
	if record.purpose != purpose || record.serverID != serverID || record.publicKey != publicKey {
		return nil, false
	}
	return record, true
}

func (server *Server) host() string {
	host, _ := contract.HostFromBaseURL(server.BaseURL())
	return host
}

func (server *Server) serveLink(writer http.ResponseWriter, request *http.Request, raw []byte) {
	var input struct {
		LinkCode    string `json:"link_code"`
		ServerID    string `json:"server_id"`
		PublicKey   string `json:"installation_public_key"`
		LicenseJWS  string `json:"license_jws"`
		AppVersion  string `json:"app_version"`
		POSTime     string `json:"pos_time"`
		ChallengeID string `json:"challenge_id"`
		Proof       string `json:"proof"`
	}
	if json.Unmarshal(raw, &input) != nil || request.Header.Get(HeaderSignature) != "" {
		server.fail(writer, request, ErrorReply(400, "invalid_request", false, map[string]any{"field": "body"}), "vincular: cuerpo")
		return
	}
	normalized, okCode := contract.NormalizeLinkCode(input.LinkCode)
	_, okTime := contract.ParseInstant(input.POSTime)
	if !okCode || !okTime || !contract.IsUUIDv4(input.ServerID) || !validPublicKey(input.PublicKey) ||
		strings.Count(input.LicenseJWS, ".") != 2 || !contract.ValidAppVersion(input.AppVersion) {
		server.fail(writer, request, ErrorReply(400, "invalid_request", false, map[string]any{"field": "body"}), "vincular: formato")
		return
	}
	record, ok := server.consume(input.ChallengeID, "link", input.ServerID, input.PublicKey)
	if !ok {
		server.fail(writer, request, ErrorReply(401, "challenge_invalid", true, nil), "vincular: desafío")
		return
	}
	message, err := contract.LinkMessage(contract.LinkProof{
		Environment: server.environment, Host: server.host(), ChallengeID: input.ChallengeID, Nonce: record.nonce,
		ServerID: input.ServerID, InstallationPublicKey: input.PublicKey, LinkCode: normalized,
		LicenseJWS: input.LicenseJWS, POSTime: input.POSTime,
	})
	if err != nil || !verify(input.PublicKey, message, input.Proof) {
		server.fail(writer, request, ErrorReply(401, "signature_invalid", false, nil), "vincular: firma")
		return
	}
	received := Request{Route: RouteLinks, Method: request.Method, Header: request.Header, Body: raw, ServerID: input.ServerID}
	server.respond(writer, request, received, func() *Reply {
		server.mutex.Lock()
		defer server.mutex.Unlock()
		current, found := server.links[input.ServerID]
		if !found || current.unlinked {
			current = &link{id: newUUID(), branch: "Centro", account: "Restaurante de Pruebas, S.A. de C.V.", linkedAt: time.Now()}
			server.links[input.ServerID] = current
		}
		server.licenses = append(server.licenses, input.LicenseJWS)
		body := server.commonLocked(current)
		return jsonReply(200, body)
	})
}

// autoMessages son los textos de la nube para los rechazos de la conexión automática (contrato 7.2 y 5 bis.6).
var autoMessages = map[string]string{
	"cloud_inactive":                "Tu licencia no incluye ADEL POS Cloud o ya venció. Los datos se guardan en el restaurante y se enviarán cuando se active.",
	"account_suspended":             "Tu cuenta de ADEL POS Cloud está suspendida. Los datos se guardan en el restaurante y se enviarán cuando se reactive.",
	"branch_not_ready":              "Tu servicio está contratado; tu cuenta aún se está preparando. Intenta más tarde o usa una clave de conexión.",
	"auto_link_disabled":            "Esta sucursal no admite la conexión automática. Pide una clave de conexión.",
	"installation_linked_elsewhere": "Esta computadora ya está conectada a otra sucursal de ADEL POS Cloud. Desconéctala primero.",
	"replacement_pending_approval":  "Esta sucursal ya está conectada desde otra computadora. Pedimos la aprobación del administrador para cambiarla; intenta de nuevo cuando la apruebe o usa una clave de conexión.",
	"check_replacement_none":        "Esta sucursal ya está conectada desde otra computadora. Puedes pedirle al administrador que conecte esta en su lugar, o usar una clave de conexión.",
	"check_replacement_pending":     "Ya pediste conectar esta computadora en lugar de la otra. Espera la aprobación del administrador o usa una clave de conexión.",
	"branch_mismatch":               "La sucursal cambió desde que revisaste. Vuelve a revisar antes de conectar.",
}

var autoStatus = map[string]int{
	"cloud_inactive": 403, "account_suspended": 403, "branch_not_ready": 404, "auto_link_disabled": 409,
	"installation_linked_elsewhere": 409, "replacement_pending_approval": 409, "branch_mismatch": 409,
}

// serveAuto verifica una petición de la conexión automática (secciones 5 bis.3 a 5 bis.5: el cuerpo de vincular sin
// la clave, el desafío «link» de ese par y la firma del mensaje de **esa** ruta) y la atiende como la nube: la consulta
// responde 200 con lo que pasaría; la vinculación vincula o rechaza.
func (server *Server) serveAuto(writer http.ResponseWriter, request *http.Request, route string, raw []byte) {
	var input struct {
		ServerID    string  `json:"server_id"`
		PublicKey   string  `json:"installation_public_key"`
		LicenseJWS  string  `json:"license_jws"`
		AppVersion  string  `json:"app_version"`
		POSTime     string  `json:"pos_time"`
		ChallengeID string  `json:"challenge_id"`
		Proof       string  `json:"proof"`
		LinkCode    *string `json:"link_code"`
		// ExpectedBranchID es opcional y solo lo lee la vinculación (contrato 1.1.1, 5 bis.3): ausente o null es lo mismo.
		ExpectedBranchID json.RawMessage `json:"expected_branch_id"`
	}
	if json.Unmarshal(raw, &input) != nil || request.Header.Get(HeaderSignature) != "" ||
		request.Header.Get("Content-Type") != "application/json" {
		server.fail(writer, request, ErrorReply(400, "invalid_request", false, map[string]any{"field": "body"}), route+": cuerpo")
		return
	}
	_, okTime := contract.ParseInstant(input.POSTime)
	if input.LinkCode != nil || !okTime || !contract.IsUUIDv4(input.ServerID) || !validPublicKey(input.PublicKey) ||
		strings.Count(input.LicenseJWS, ".") != 2 || !contract.ValidAppVersion(input.AppVersion) {
		server.fail(writer, request, ErrorReply(400, "invalid_request", false, map[string]any{"field": "body"}), route+": formato")
		return
	}
	expected := ""
	if route == RouteAutoLink && len(input.ExpectedBranchID) > 0 && string(input.ExpectedBranchID) != "null" {
		if json.Unmarshal(input.ExpectedBranchID, &expected) != nil || !contract.IsUUID(expected) {
			server.fail(writer, request, ErrorReply(400, "invalid_request", false,
				map[string]any{"field": "expected_branch_id"}), route+": expected_branch_id")
			return
		}
	}
	record, ok := server.consume(input.ChallengeID, "link", input.ServerID, input.PublicKey)
	if !ok {
		server.fail(writer, request, ErrorReply(401, "challenge_invalid", true, nil), route+": desafío")
		return
	}
	build := contract.AutoLinkMessage
	if route == RouteAutoCheck {
		build = contract.AutoLinkCheckMessage
	}
	message, err := build(contract.AutoLinkProof{
		Environment: server.environment, Host: server.host(), ChallengeID: input.ChallengeID, Nonce: record.nonce,
		ServerID: input.ServerID, InstallationPublicKey: input.PublicKey, LicenseJWS: input.LicenseJWS,
		POSTime: input.POSTime,
	})
	if err != nil || !verify(input.PublicKey, message, input.Proof) {
		server.fail(writer, request, ErrorReply(401, "signature_invalid", false, nil), route+": firma")
		return
	}
	received := Request{Route: route, Method: request.Method, Header: request.Header, Body: raw, ServerID: input.ServerID}
	server.respond(writer, request, received, func() *Reply {
		server.mutex.Lock()
		defer server.mutex.Unlock()
		if route == RouteAutoCheck {
			return server.autoCheckLocked(input.ServerID)
		}
		return server.autoLinkLocked(input.ServerID, input.LicenseJWS, expected)
	})
}

// autoDecisionLocked decide como la nube (comprobaciones 5 a 9 de 5 bis.5, con la 6 bis de la 1.1.1 si la vinculación
// trae expected): el resultado, el código del rechazo y la vinculación de la otra computadora que se reemplazaría (con
// un reemplazo aprobado).
func (server *Server) autoDecisionLocked(serverID string, expected string) (result string, code string, other *link) {
	if !server.cloudOK {
		return "rejected", "cloud_inactive", nil
	}
	branch := server.auto
	if branch == nil {
		return "rejected", "branch_not_ready", nil
	}
	if branch.suspended {
		return "rejected", "account_suspended", nil
	}
	if expected != "" && !server.withoutBranchID && !server.ignoreExpected && expected != branch.id {
		return "rejected", "branch_mismatch", nil
	}
	own, found := server.links[serverID]
	ownActive := found && !own.unlinked
	if ownActive && server.inAutoBranchLocked(own) {
		return "already_linked", "", nil
	}
	if !branch.enabled {
		return "rejected", "auto_link_disabled", nil
	}
	if ownActive {
		return "rejected", "installation_linked_elsewhere", nil
	}
	for id, current := range server.links {
		if id != serverID && !current.unlinked && server.inAutoBranchLocked(current) {
			if request := branch.requests[serverID]; request != nil && request.status == "approved" {
				return "ready", "", current
			}
			return "rejected", "replacement_pending_approval", nil
		}
	}
	return "ready", "", nil
}

func (server *Server) autoTargetLocked(replaces bool) map[string]any {
	target := map[string]any{"account_name": server.auto.account, "branch_name": server.auto.branch, "replaces_installation": replaces}
	if !server.withoutBranchID {
		target["branch_id"] = server.auto.id
	}
	return target
}

// autoCheckLocked es la respuesta 200 de la consulta (5 bis.6).
func (server *Server) autoCheckLocked(serverID string) *Reply {
	result, code, other := server.autoDecisionLocked(serverID, "")
	body := map[string]any{"result": result, "link": nil, "error": nil, "server_time": contract.FormatInstant(time.Now())}
	body["cloud"] = server.commonLocked(&link{})["cloud"]
	switch {
	case result != "rejected":
		body["link"] = server.autoTargetLocked(other != nil)
	case code == "replacement_pending_approval":
		body["link"] = server.autoTargetLocked(true)
		message := autoMessages["check_replacement_none"]
		var replacement any
		if request := server.auto.requests[serverID]; request != nil {
			value := map[string]any{"status": request.status, "requested_at": contract.FormatInstant(request.requestedAt), "decided_at": nil}
			if request.decidedAt != nil {
				value["decided_at"] = contract.FormatInstant(*request.decidedAt)
			}
			if request.status == "pending" {
				message = autoMessages["check_replacement_pending"]
			}
			replacement = value
		}
		body["replacement"] = replacement
		body["error"] = map[string]any{"code": code, "message": message, "retryable": false, "details": map[string]any{}}
	default:
		body["error"] = map[string]any{"code": code, "message": autoMessages[code], "retryable": false, "details": map[string]any{}}
	}
	return jsonReply(200, body)
}

// autoLinkLocked vincula como 5 bis.7, o rechaza; con replacement_pending_approval guarda la solicitud (5 bis.8). Con
// branch_mismatch no escribe nada (5 bis.5). El 200 trae el branch_id de la sucursal (1.1.1).
func (server *Server) autoLinkLocked(serverID, licenseJWS, expected string) *Reply {
	result, code, other := server.autoDecisionLocked(serverID, expected)
	if result == "rejected" {
		if code == "replacement_pending_approval" {
			if request := server.auto.requests[serverID]; request == nil || request.status != "pending" {
				server.auto.requests[serverID] = &replacementRecord{status: "pending", requestedAt: time.Now()}
			}
		}
		return &Reply{Status: autoStatus[code], Body: mustJSON(map[string]any{
			"error":       map[string]any{"code": code, "message": autoMessages[code], "retryable": false, "details": map[string]any{}},
			"server_time": contract.FormatInstant(time.Now()),
		})}
	}
	current := server.links[serverID]
	if result == "ready" {
		if other != nil {
			other.unlinked = true
			other.unlinkReason = "replaced"
		}
		delete(server.auto.requests, serverID)
		current = &link{id: newUUID(), branchID: server.auto.id, branch: server.auto.branch, account: server.auto.account,
			linkedAt: time.Now()}
		server.links[serverID] = current
	}
	server.licenses = append(server.licenses, licenseJWS)
	body := server.commonLocked(current)
	if !server.withoutBranchID {
		branchID := current.branchID
		if branchID == "" {
			branchID = server.auto.id
		}
		body["link"].(map[string]any)["branch_id"] = branchID
	}
	return jsonReply(200, body)
}

func mustJSON(value any) string {
	body, _ := json.Marshal(value)
	return string(body)
}

// commonLocked arma link, cloud, data, clock y server_time (con el mutex tomado).
func (server *Server) commonLocked(current *link) map[string]any {
	now := time.Now()
	reason := "active"
	if !server.cloudOK {
		reason = "not_in_features"
	}
	var revision any
	for _, value := range server.revisions {
		revision = value
	}
	return map[string]any{
		"link": map[string]any{"link_id": current.id, "branch_name": current.branch, "account_name": current.account,
			"linked_at": contract.FormatInstant(current.linkedAt)},
		"cloud": map[string]any{"active": server.cloudOK, "reason": reason, "license_id": "10000000-0000-4000-8000-0000000000c1",
			"license_revision": revision, "until": nil, "grace_ends_at": nil, "evaluated_at": contract.FormatInstant(now)},
		"data": map[string]any{
			"epoch": server.epoch,
			"streams": map[string]any{
				"live":    map[string]any{"last_sequence": server.lastSequence[server.sequenceKey("live")], "last_batch_at": nil},
				"history": map[string]any{"last_sequence": server.lastSequence[server.sequenceKey("history")], "last_batch_at": nil, "complete": false, "sent_records": 0, "total_records": 0},
			},
			"legacy_batches_complete": server.legacy, "quarantined_records": 0, "missing_after_restore": 0,
		},
		"clock": map[string]any{"pos_time": contract.FormatInstant(now), "server_time": contract.FormatInstant(now),
			"skew_seconds": 0, "warning": false},
		"server_time": contract.FormatInstant(now),
	}
}

func (server *Server) sequenceKey(stream string) string {
	epoch := ""
	if server.epoch != nil {
		epoch = *server.epoch
	}
	return epoch + "/" + stream
}

// serveSigned verifica una petición firmada (sección 6.3) y la atiende.
func (server *Server) serveSigned(writer http.ResponseWriter, request *http.Request, route string, raw []byte) {
	serverID := request.Header.Get(HeaderServerID)
	publicKey := request.Header.Get(HeaderPublicKey)
	challengeID := request.Header.Get(HeaderChallengeID)
	posTime := request.Header.Get(HeaderPOSTime)
	signature := request.Header.Get(HeaderSignature)
	encoding := request.Header.Get("Content-Encoding")
	if _, ok := contract.ParseInstant(posTime); !ok || !contract.IsUUIDv4(serverID) || !validPublicKey(publicKey) {
		server.fail(writer, request, ErrorReply(400, "invalid_request", false, map[string]any{"field": "headers"}), route+": encabezados")
		return
	}
	if encoding != "" && (route != RouteBatches || encoding != "gzip") {
		server.fail(writer, request, ErrorReply(415, "unsupported_media_type", false, nil), route+": compresión")
		return
	}
	if len(raw) > 0 && request.Header.Get("Content-Type") != "application/json" {
		server.fail(writer, request, ErrorReply(415, "unsupported_media_type", false, nil), route+": tipo")
		return
	}
	record, ok := server.consume(challengeID, "request", serverID, publicKey)
	if !ok {
		server.fail(writer, request, ErrorReply(401, "challenge_invalid", true, nil), route+": desafío")
		return
	}
	message, err := contract.RequestMessage(contract.SignedRequest{
		Environment: server.environment, Host: server.host(), Method: request.Method, Path: request.URL.RequestURI(),
		ContentEncoding: encoding, ChallengeID: challengeID, Nonce: record.nonce, ServerID: serverID,
		InstallationPublicKey: publicKey, POSTime: posTime, Body: raw,
	})
	if err != nil || !verify(publicKey, message, signature) {
		server.fail(writer, request, ErrorReply(401, "signature_invalid", false, nil), route+": firma")
		return
	}
	server.mutex.Lock()
	current, linked := server.links[serverID]
	server.mutex.Unlock()
	if !linked {
		server.write(writer, request, ErrorReply(403, "installation_not_linked", false, nil))
		return
	}
	if current.unlinked {
		server.write(writer, request, ErrorReply(403, "installation_unlinked", false, map[string]any{"reason": current.unlinkReason,
			"unlinked_at": contract.FormatInstant(time.Now())}))
		return
	}
	body := raw
	if encoding == "gzip" {
		reader, err := gzip.NewReader(bytes.NewReader(raw))
		if err == nil {
			body, err = io.ReadAll(io.LimitReader(reader, contract.MaxDecompressedBatchBytes+1))
		}
		if err != nil {
			server.fail(writer, request, ErrorReply(400, "invalid_request", false, map[string]any{"field": "body"}), route+": gzip")
			return
		}
	}
	received := Request{Route: route, Method: request.Method, Header: request.Header, Body: body, Encoding: encoding, ServerID: serverID}
	if route == RouteBatches {
		batch, problem := contract.ParseBatch(body)
		if problem != nil {
			server.fail(writer, request, ErrorReply(422, "invalid_batch", false, map[string]any{"field": problem.Field}), "lote: "+problem.Error())
			return
		}
		received.Batch = batch
	}
	server.respond(writer, request, received, func() *Reply {
		return server.normalSigned(route, current, received)
	})
}

// normalSigned es la respuesta normal de una ruta firmada.
func (server *Server) normalSigned(route string, current *link, received Request) *Reply {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	switch route {
	case RouteStatus:
		body := server.commonLocked(current)
		body["last_contact_at"] = nil
		return jsonReply(200, body)
	case RouteLicense:
		var input struct {
			LicenseJWS string `json:"license_jws"`
		}
		_ = json.Unmarshal(received.Body, &input)
		server.licenses = append(server.licenses, input.LicenseJWS)
		body := server.commonLocked(current)
		delete(body, "link")
		delete(body, "data")
		body["license"] = map[string]any{"license_id": "10000000-0000-4000-8000-0000000000c1", "license_revision": 1, "changed": true}
		return jsonReply(200, body)
	case RouteUnlink:
		current.unlinked = true
		current.unlinkReason = "by_installation"
		now := contract.FormatInstant(time.Now())
		return jsonReply(200, map[string]any{"unlinked": true, "unlinked_at": now, "server_time": now})
	case RouteBatches:
		return server.acceptBatchLocked(current, received.Batch, received.Body)
	}
	return ErrorReply(404, "not_found", false, nil)
}

// acceptBatchLocked aplica las reglas de secuencia (sección 8.4) en lo básico: la siguiente se acepta, la repetida con
// el mismo batch_id es duplicate, un hueco es sequence_gap y una secuencia ya usada con otro lote, sequence_conflict.
func (server *Server) acceptBatchLocked(current *link, batch *contract.Batch, body []byte) *Reply {
	if !server.cloudOK {
		return ErrorReply(403, "cloud_inactive", false, map[string]any{"reason": "not_in_features"})
	}
	if server.epoch == nil || *server.epoch != batch.DataEpoch {
		epoch := batch.DataEpoch
		server.epoch = &epoch
	}
	key := server.sequenceKey(batch.Stream)
	digest := contract.SHA256Hex(body)
	duplicate := false
	if seen, found := server.batchIDs[batch.DataEpoch+"/"+batch.BatchID]; found {
		if seen != fmt.Sprintf("%s/%d/%s", batch.Stream, batch.Sequence, digest) {
			return ErrorReply(409, "batch_id_conflict", false, map[string]any{"batch_id": batch.BatchID})
		}
		duplicate = true
	} else {
		last := server.lastSequence[key]
		switch {
		case batch.Sequence > last+1:
			return ErrorReply(409, "sequence_gap", false, map[string]any{"stream": batch.Stream, "expected_sequence": last + 1})
		case batch.Sequence <= last:
			return ErrorReply(409, "sequence_conflict", false, map[string]any{"stream": batch.Stream,
				"sequence": batch.Sequence, "last_sequence": last})
		}
		server.lastSequence[key] = batch.Sequence
		server.batchIDs[batch.DataEpoch+"/"+batch.BatchID] = fmt.Sprintf("%s/%d/%s", batch.Stream, batch.Sequence, digest)
	}
	body2 := server.commonLocked(current)
	delete(body2, "link")
	body2["stream"] = batch.Stream
	body2["accepted_sequence"] = batch.Sequence
	body2["duplicate"] = duplicate
	body2["records"] = map[string]any{"applied": len(batch.Records), "unchanged": 0, "quarantined": 0, "excluded_columns_dropped": 0}
	checkpoints := []Checkpoint{}
	if server.checkpoints != nil {
		if answers := server.checkpoints(batch); answers != nil {
			checkpoints = answers
		}
	}
	body2["checkpoints"] = checkpoints
	return jsonReply(200, body2)
}

// Encabezados de una petición firmada (los mismos del cliente).
const (
	HeaderServerID    = "X-AdelPOS-Server-Id"
	HeaderPublicKey   = "X-AdelPOS-Public-Key"
	HeaderChallengeID = "X-AdelPOS-Challenge-Id"
	HeaderPOSTime     = "X-AdelPOS-POS-Time"
	HeaderSignature   = "X-AdelPOS-Signature"
)

func validPublicKey(text string) bool {
	raw, ok := contract.DecodeBase64URL(text)
	return ok && len(raw) == ed25519.PublicKeySize
}

// verify comprueba una firma Ed25519 en base64url de 64 bytes con la llave pública presentada.
func verify(publicKey string, message []byte, signature string) bool {
	key, okKey := contract.DecodeBase64URL(publicKey)
	raw, okSignature := contract.DecodeBase64URL(signature)
	if !okKey || !okSignature || len(key) != ed25519.PublicKeySize || len(raw) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(key), message, raw)
}

func newUUID() string {
	var value [16]byte
	_, _ = rand.Read(value[:])
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	text := hex.EncodeToString(value[:])
	return text[0:8] + "-" + text[8:12] + "-" + text[12:16] + "-" + text[16:20] + "-" + text[20:32]
}

// RetryAfter es el encabezado Retry-After de una respuesta de prueba.
func RetryAfter(seconds int) map[string]string {
	return map[string]string{"Retry-After": strconv.Itoa(seconds)}
}
