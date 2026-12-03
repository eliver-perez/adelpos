package licensing_test

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"sync"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensetest"
	"local/ad-el-pos/server/internal/licensing"
)

// Etapa L2, Fase D (§8.7 y B9 del contrato v1.1.1, guía §6.3): el request_id y los reintentos, en todos los caminos del
// cliente en línea (activar, transferir, consultar —también la consulta diaria— y liberar).
//
//   - Un desafío nuevo es una petición nueva: lleva un request_id nuevo.
//   - Un reintento del mismo desafío (respuesta perdida, falla temporal, Retry-After corto) reenvía el mismo cuerpo,
//     byte por byte, con el mismo request_id: recibe la misma respuesta.
//   - 409 REQUEST_CONFLICT: AD-EL POS decide por el código, nunca por el message, y no reintenta con ese request_id y
//     otro cuerpo; el siguiente intento de la persona pide otro desafío con un request_id nuevo.
//
// El servidor de licencias de estas pruebas es un httptest propio (contractRecorder) que guarda cada petición tal como
// llegó y puede perder una respuesta o responder un error, delante del servidor simulado de licensetest, que firma las
// licencias con las llaves de vectors.json y aplica la regla de los reintentos (el mismo request_id con otro contenido
// recibe REQUEST_CONFLICT). Ninguna prueba habla con el servidor de licencias real.

// recordedCall es una petición tal como llegó al servidor de licencias de la prueba.
type recordedCall struct {
	path        string
	body        []byte
	requestID   string
	challengeID string
}

// injected es la respuesta que el servidor de la prueba da en lugar del simulado: un error del contrato o una respuesta
// perdida (lose: el simulado la atiende y la guarda, pero la conexión se corta sin enviarla).
type injected struct {
	lose       bool
	status     int
	code       string
	retryAfter int
}

// contractRecorder es el servidor de licencias de la prueba (ver el encabezado del archivo).
type contractRecorder struct {
	inner    http.Handler
	mutex    sync.Mutex
	calls    []recordedCall
	scripted map[string][]injected
}

// englishMessage es el message de los errores que inyecta la prueba: AD-EL POS nunca debe mostrarlo ni copiarlo.
const englishMessage = "request_id was already used with a different body"

func (recorder *contractRecorder) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(writer, "cuerpo ilegible", http.StatusBadRequest)
		return
	}
	var fields struct {
		RequestID   string `json:"request_id"`
		ChallengeID string `json:"challenge_id"`
	}
	_ = json.Unmarshal(body, &fields)
	recorder.mutex.Lock()
	recorder.calls = append(recorder.calls, recordedCall{path: request.URL.Path, body: body, requestID: fields.RequestID,
		challengeID: fields.ChallengeID})
	var next *injected
	if queue := recorder.scripted[request.URL.Path]; len(queue) > 0 {
		next = &queue[0]
		recorder.scripted[request.URL.Path] = queue[1:]
	}
	recorder.mutex.Unlock()

	forwarded := request.Clone(request.Context())
	forwarded.Body = io.NopCloser(bytes.NewReader(body))
	switch {
	case next == nil:
		recorder.inner.ServeHTTP(writer, forwarded)
	case next.lose:
		// El simulado atiende la petición (consume el desafío y guarda la respuesta), pero esta nunca llega.
		recorder.inner.ServeHTTP(httptest.NewRecorder(), forwarded)
		if hijacker, ok := writer.(http.Hijacker); ok {
			if connection, _, err := hijacker.Hijack(); err == nil {
				_ = connection.Close()
				return
			}
		}
		panic(http.ErrAbortHandler)
	default:
		var requestID any
		if fields.RequestID != "" {
			requestID = fields.RequestID
		}
		payload, _ := json.Marshal(map[string]any{"error": map[string]any{
			"code": next.code, "message": englishMessage, "request_id": requestID, "details": map[string]any{},
		}})
		writer.Header().Set("Content-Type", "application/json")
		if next.retryAfter > 0 {
			writer.Header().Set("Retry-After", strconv.Itoa(next.retryAfter))
		}
		writer.WriteHeader(next.status)
		_, _ = writer.Write(payload)
	}
}

// script agrega respuestas inyectadas, en orden, para las próximas peticiones a path.
func (recorder *contractRecorder) script(path string, responses ...injected) {
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()
	recorder.scripted[path] = append(recorder.scripted[path], responses...)
}

// recorded son las peticiones que llegaron, en orden; con path, solo las de esa ruta.
func (recorder *contractRecorder) recorded(path string) []recordedCall {
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()
	var result []recordedCall
	for _, call := range recorder.calls {
		if path == "" || call.path == path {
			result = append(result, call)
		}
	}
	return result
}

// Rutas del contrato (§8), como las ve el servidor de la prueba.
const (
	pathChallenge  = "/v1/activations/challenge"
	pathActivate   = "/v1/activations"
	pathTransfer   = "/v1/activations/transfer"
	pathRefresh    = "/v1/activations/refresh"
	pathDeactivate = "/v1/activations/deactivate"
)

// requestIDHarness arma el servidor de la prueba delante del simulado y devuelve el arnés del cliente que apunta a él.
func requestIDHarness(t *testing.T) (*clientHarness, *contractRecorder) {
	t.Helper()
	fixtures, err := licensetest.LoadFixtures(vectorsFile)
	if err != nil {
		t.Fatal(err)
	}
	simulated := licensetest.NewServer(fixtures)
	recorder := &contractRecorder{inner: simulated, scripted: map[string][]injected{}}
	listener := httptest.NewUnstartedServer(recorder)
	// Las conexiones que la prueba corta a propósito no llenan la salida.
	listener.Config.ErrorLog = log.New(io.Discard, "", 0)
	listener.StartTLS()
	t.Cleanup(listener.Close)
	roots := x509.NewCertPool()
	roots.AddCert(listener.Certificate())
	return &clientHarness{t: t, fixtures: fixtures, server: simulated, url: listener.URL, roots: roots}, recorder
}

var requestIDFormat = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// checkRequestIDs comprueba la regla de §8.7 sobre todas las peticiones de operación que llegaron: cada desafío tiene
// un solo cuerpo (sus reintentos son idénticos byte por byte) y un solo request_id, y dos desafíos distintos nunca
// comparten request_id. Devuelve cuántos desafíos se usaron en operaciones.
func checkRequestIDs(t *testing.T, recorder *contractRecorder) int {
	t.Helper()
	bodies := map[string][]byte{}
	challengeOf := map[string]string{}
	for _, call := range recorder.recorded("") {
		if call.path == pathChallenge {
			if call.requestID != "" {
				t.Errorf("el desafío no lleva request_id: %s", call.body)
			}
			continue
		}
		if !requestIDFormat.MatchString(call.requestID) || call.challengeID == "" {
			t.Errorf("%s sin request_id (UUID v4 en minúsculas) o sin desafío: %s", call.path, call.body)
			continue
		}
		if previous, seen := bodies[call.challengeID]; seen && !bytes.Equal(previous, call.body) {
			t.Errorf("el reintento del desafío %s cambió el cuerpo:\n%s\n%s", call.challengeID, previous, call.body)
		}
		bodies[call.challengeID] = call.body
		if challenge, seen := challengeOf[call.requestID]; seen && challenge != call.challengeID {
			t.Errorf("el request_id %s se usó con dos desafíos (%s y %s)", call.requestID, challenge, call.challengeID)
		}
		challengeOf[call.requestID] = call.challengeID
	}
	if len(challengeOf) != len(bodies) {
		t.Errorf("%d request_id para %d desafíos: cada desafío nuevo lleva uno nuevo", len(challengeOf), len(bodies))
	}
	return len(bodies)
}

// Cada desafío nuevo lleva un request_id nuevo, en todos los caminos: activar, la misma instalación que vuelve a
// activar, transferir, consultar (con «Buscar actualización» y la consulta diaria), la hora de «Comprobar la hora con
// internet» y liberar. Ninguna operación provoca REQUEST_CONFLICT.
func TestClientRequestIDPerChallenge(t *testing.T) {
	h, recorder := requestIDHarness(t)
	ctx := context.Background()
	original := h.station("installation-fixture-a")
	if _, err := original.client.Activate(ctx, perpetualKey); err != nil {
		t.Fatal(err)
	}
	if _, err := original.client.Activate(ctx, perpetualKey); err != nil {
		t.Fatalf("la misma instalación vuelve a activar: %v", err)
	}
	for range 2 {
		if _, err := original.client.Refresh(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := original.client.ServerTime(ctx); err != nil {
		t.Fatal(err)
	}
	newer := h.station("installation-fixture-b")
	if _, err := newer.client.Activate(ctx, perpetualKey); serverCode(t, err).Code != licensing.CodeActivationLimit {
		t.Fatal("activa en otra computadora")
	}
	if _, err := newer.client.Transfer(ctx, perpetualKey); err != nil {
		t.Fatal(err)
	}
	if _, err := original.client.Refresh(ctx); err != nil {
		t.Fatalf("la anterior recibe su cierre: %v", err)
	}
	// La consulta diaria (RunBackground) de la computadora nueva, con esperas cortas.
	background, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		newer.client.RunBackground(background, licensing.Schedule{
			First:   func() time.Duration { return time.Millisecond },
			Next:    func() time.Duration { return 5 * time.Millisecond },
			Failure: 5 * time.Millisecond,
		})
	}()
	refreshesBefore := len(recorder.recorded(pathRefresh))
	deadline := time.Now().Add(5 * time.Second)
	for len(recorder.recorded(pathRefresh)) < refreshesBefore+3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	if len(recorder.recorded(pathRefresh)) < refreshesBefore+3 {
		t.Fatal("la consulta diaria no corrió")
	}
	if _, err := newer.client.Deactivate(ctx); err != nil {
		t.Fatal(err)
	}

	used := checkRequestIDs(t, recorder)
	if used < 10 {
		t.Fatalf("se esperaban al menos 10 operaciones con desafío y hubo %d", used)
	}
	for _, path := range []string{pathActivate, pathTransfer, pathRefresh, pathDeactivate} {
		if len(recorder.recorded(path)) == 0 {
			t.Fatalf("la prueba no pasó por %s", path)
		}
	}
	for _, call := range h.server.Calls() {
		if call.Code == licensing.CodeRequestConflict || call.Replayed {
			t.Fatalf("sin respuestas perdidas, ninguna petición repite un request_id: %+v", call)
		}
	}
}

// Un reintento del mismo desafío reenvía el mismo cuerpo, byte por byte: la respuesta perdida de activar, transferir,
// consultar y liberar se recupera con la respuesta guardada, sin pedir otro desafío; también una falla temporal y un
// Retry-After corto.
func TestClientRetryKeepsTheSameBodyAndRequestID(t *testing.T) {
	h, recorder := requestIDHarness(t)
	ctx := context.Background()
	original := h.station("installation-fixture-a")
	newer := h.station("installation-fixture-b")
	lost := injected{lose: true}
	steps := []struct {
		path string
		run  func() error
	}{
		{pathActivate, func() error { _, err := original.client.Activate(ctx, perpetualKey); return err }},
		{pathRefresh, func() error { _, err := original.client.Refresh(ctx); return err }},
		{pathTransfer, func() error { _, err := newer.client.Transfer(ctx, perpetualKey); return err }},
		{pathDeactivate, func() error { _, err := newer.client.Deactivate(ctx); return err }},
	}
	for _, step := range steps {
		challenges := len(recorder.recorded(pathChallenge))
		before := len(recorder.recorded(step.path))
		recorder.script(step.path, lost)
		if err := step.run(); err != nil {
			t.Fatalf("%s se recupera con el reintento: %v", step.path, err)
		}
		calls := recorder.recorded(step.path)[before:]
		if len(calls) != 2 || !bytes.Equal(calls[0].body, calls[1].body) || calls[0].requestID != calls[1].requestID {
			t.Fatalf("%s: el reintento reenvía el mismo cuerpo: %+v", step.path, calls)
		}
		if asked := len(recorder.recorded(pathChallenge)) - challenges; asked != 1 {
			t.Fatalf("%s: un reintento no pide otro desafío (%d desafíos)", step.path, asked)
		}
	}
	replayed := 0
	for _, call := range h.server.Calls() {
		if call.Replayed {
			replayed++
		}
		if call.Code == licensing.CodeRequestConflict {
			t.Fatalf("un reintento idéntico nunca es REQUEST_CONFLICT: %+v", call)
		}
	}
	if replayed != len(steps) {
		t.Fatalf("cada reintento recibe la respuesta guardada: %d de %d", replayed, len(steps))
	}
	// Falla temporal y Retry-After corto en una consulta: tres intentos con el mismo cuerpo.
	if _, err := original.client.Activate(ctx, perpetualKey); err != nil {
		t.Fatal(err)
	}
	before := len(recorder.recorded(pathRefresh))
	recorder.script(pathRefresh, injected{status: 503, code: licensing.CodeTemporaryUnavailable},
		injected{status: 429, code: licensing.CodeRateLimited, retryAfter: 2})
	if _, err := original.client.Refresh(ctx); err != nil {
		t.Fatalf("la consulta se recupera: %v", err)
	}
	calls := recorder.recorded(pathRefresh)[before:]
	if len(calls) != 3 || !bytes.Equal(calls[0].body, calls[1].body) || !bytes.Equal(calls[1].body, calls[2].body) {
		t.Fatalf("los reintentos reenvían el mismo cuerpo: %+v", calls)
	}
	checkRequestIDs(t, recorder)
}

// 409 REQUEST_CONFLICT (§8.7): el cliente lo devuelve con su código, sin reintentar (ni con el mismo request_id y otro
// cuerpo, ni con otro desafío) y sin instalar nada; el siguiente intento de la persona pide otro desafío y lleva un
// request_id nuevo. El message del servidor de licencias nunca llega al error.
func TestClientRequestConflictIsNotRetried(t *testing.T) {
	h, recorder := requestIDHarness(t)
	ctx := context.Background()
	computer := h.station("installation-fixture-a")
	conflict := injected{status: 409, code: licensing.CodeRequestConflict}
	recorder.script(pathActivate, conflict)
	_, err := computer.client.Activate(ctx, perpetualKey)
	serverErr := serverCode(t, err)
	if serverErr.Code != licensing.CodeRequestConflict || serverErr.HTTPStatus != 409 {
		t.Fatalf("REQUEST_CONFLICT con su código: %+v", serverErr)
	}
	if bytes.Contains([]byte(err.Error()), []byte(englishMessage)) {
		t.Fatalf("el message del servidor de licencias no llega al error: %v", err)
	}
	var transport *licensing.TransportError
	if errors.As(err, &transport) {
		t.Fatal("REQUEST_CONFLICT es un error del contrato, no de transporte")
	}
	if calls := recorder.recorded(pathActivate); len(calls) != 1 || len(recorder.recorded(pathChallenge)) != 1 {
		t.Fatalf("REQUEST_CONFLICT no se reintenta: %d activaciones y %d desafíos", len(calls), len(recorder.recorded(pathChallenge)))
	}
	if status := computer.manager.Status(); status.HasLicense() {
		t.Fatalf("REQUEST_CONFLICT no instala nada: %+v", status)
	}
	first := recorder.recorded(pathActivate)[0]
	// El siguiente intento: otro desafío y otro request_id, y la activación sale bien.
	if _, err := computer.client.Activate(ctx, perpetualKey); err != nil {
		t.Fatal(err)
	}
	second := recorder.recorded(pathActivate)[1]
	if second.requestID == first.requestID || second.challengeID == first.challengeID {
		t.Fatalf("el nuevo intento lleva desafío y request_id nuevos: %+v %+v", first, second)
	}
	// Lo mismo al consultar y al liberar.
	for _, path := range []string{pathRefresh, pathDeactivate} {
		before := len(recorder.recorded(path))
		recorder.script(path, conflict)
		var err error
		if path == pathRefresh {
			_, err = computer.client.Refresh(ctx)
		} else {
			_, err = computer.client.Deactivate(ctx)
		}
		if serverCode(t, err).Code != licensing.CodeRequestConflict || len(recorder.recorded(path))-before != 1 {
			t.Fatalf("%s: REQUEST_CONFLICT sin reintento: %v", path, err)
		}
		if status := computer.manager.Status(); status.State != licensing.StateActive {
			t.Fatalf("%s: la licencia instalada no cambia: %+v", path, status)
		}
	}
	checkRequestIDs(t, recorder)
}
