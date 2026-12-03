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
	"sync"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensetest"
	"local/ad-el-pos/server/internal/licensing"
)

// Etapa L2, Fase C: el `server_time` del desafío (contrato 1.1, §8.1) es solo orientativo (L2-D1 y D-9). Estas pruebas
// usan un servidor httptest propio, con TLS en loopback, delante del servidor de licencias simulado: deja pasar todo y
// cambia el `server_time` de las respuestas, para no depender de lo que el simulador envíe en el desafío. Ninguna habla
// con el servidor de licencias real.

// timeProxy es ese servidor propio.
type timeProxy struct {
	t         *testing.T
	simulated *licensetest.Server
	url       string
	roots     *x509.CertPool

	mutex sync.Mutex
	// challengeTime es el server_time que responde el desafío; vacío, el desafío no lo trae (un servidor 1.0).
	challengeTime string
	// responseTime, si no está vacío, reemplaza el server_time de las respuestas 200 de activar, transferir, consultar y
	// liberar.
	responseTime string
	// challenges son las acciones de los desafíos pedidos, en orden.
	challenges []string
}

func newTimeProxy(t *testing.T, simulated *licensetest.Server) *timeProxy {
	t.Helper()
	proxy := &timeProxy{t: t, simulated: simulated}
	listener := httptest.NewUnstartedServer(proxy)
	listener.Config.ErrorLog = log.New(io.Discard, "", 0)
	listener.StartTLS()
	t.Cleanup(listener.Close)
	proxy.url = listener.URL
	proxy.roots = x509.NewCertPool()
	proxy.roots.AddCert(listener.Certificate())
	return proxy
}

func (proxy *timeProxy) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(writer, "cuerpo ilegible", http.StatusBadRequest)
		return
	}
	challenge := request.URL.Path == "/v1/activations/challenge"
	if challenge {
		var fields struct {
			Action string `json:"action"`
		}
		_ = json.Unmarshal(body, &fields)
		proxy.mutex.Lock()
		proxy.challenges = append(proxy.challenges, fields.Action)
		proxy.mutex.Unlock()
	}
	request.Body = io.NopCloser(bytes.NewReader(body))
	recorder := httptest.NewRecorder()
	proxy.simulated.ServeHTTP(recorder, request)
	payload := recorder.Body.Bytes()
	if recorder.Code == http.StatusOK {
		var fields map[string]any
		if json.Unmarshal(payload, &fields) == nil {
			proxy.mutex.Lock()
			switch {
			case challenge && proxy.challengeTime == "":
				delete(fields, "server_time")
			case challenge:
				fields["server_time"] = proxy.challengeTime
			case proxy.responseTime != "":
				fields["server_time"] = proxy.responseTime
			}
			proxy.mutex.Unlock()
			payload, _ = json.Marshal(fields)
		}
	}
	for name, values := range recorder.Header() {
		for _, value := range values {
			writer.Header().Add(name, value)
		}
	}
	writer.Header().Del("Content-Length")
	writer.WriteHeader(recorder.Code)
	_, _ = writer.Write(payload)
}

func (proxy *timeProxy) set(challengeTime, responseTime string) {
	proxy.mutex.Lock()
	defer proxy.mutex.Unlock()
	proxy.challengeTime, proxy.responseTime = challengeTime, responseTime
}

// takeChallenges devuelve las acciones de los desafíos pedidos desde la última vez.
func (proxy *timeProxy) takeChallenges() []string {
	proxy.mutex.Lock()
	defer proxy.mutex.Unlock()
	taken := proxy.challenges
	proxy.challenges = nil
	return taken
}

// client es un cliente del gestor que habla con este servidor propio.
func (proxy *timeProxy) client(manager *licensing.Manager) *licensing.Client {
	return licensing.NewClient(manager, licensing.ClientOptions{
		BaseURL: proxy.url, AppVersion: "0.19.0", TestMode: true, RootCAs: proxy.roots,
		Sleep: func(context.Context, time.Duration) error { return nil },
	})
}

func contractInstant(instant time.Time) string {
	return instant.UTC().Format("2006-01-02T15:04:05.000000Z")
}

func near(t *testing.T, what string, got, want time.Time) {
	t.Helper()
	if difference := got.Sub(want); difference > time.Minute || difference < -time.Minute {
		t.Fatalf("%s: %s, se esperaba cerca de %s", what, got.Format(time.RFC3339), want.Format(time.RFC3339))
	}
}

// El server_time del desafío nunca toca la última hora confiable (L2-D1; especificación §7: «un server_time en el futuro
// ya no la sube»): ni muy adelante al activar, consultar y liberar, ni muy atrás.
func TestL2ChallengeServerTimeNeverFeedsTrustedTime(t *testing.T) {
	h := newClientHarness(t)
	proxy := newTimeProxy(t, h.server)
	computer := h.station("installation-fixture-a")
	client := proxy.client(computer.manager)
	ctx := context.Background()
	now := time.Now().UTC()

	proxy.set(contractInstant(now.Add(120*time.Hour)), "")
	if _, err := client.Activate(ctx, perpetualKey); err != nil {
		t.Fatal(err)
	}
	near(t, "activar con el desafío 5 días adelante", computer.manager.TrustedTime(), now)
	if _, err := client.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	near(t, "consultar con el desafío 5 días adelante", computer.manager.TrustedTime(), now)

	// Muy atrás tampoco la baja.
	before := computer.manager.TrustedTime()
	proxy.set(contractInstant(now.Add(-120*time.Hour)), "")
	if _, err := client.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	if computer.manager.TrustedTime().Before(before) {
		t.Fatalf("el desafío 5 días atrás no la baja: %s", computer.manager.TrustedTime())
	}

	proxy.set(contractInstant(now.Add(120*time.Hour)), "")
	if _, err := client.Deactivate(ctx); err != nil {
		t.Fatal(err)
	}
	near(t, "liberar con el desafío 5 días adelante", computer.manager.TrustedTime(), now)
	if computer.manager.Clock().Blocked {
		t.Fatal("el desafío no bloquea nada")
	}
}

// El server_time de una respuesta correcta con su licencia verificada y aceptada sí sube la última hora confiable, como
// en la L1 (L2-D1: §5.6 del contrato y guía §6, paso 4). El de una respuesta cuya licencia no pasa la §10, no.
func TestL2ResponseServerTimeWithAcceptedLicenseRaisesTrustedTime(t *testing.T) {
	h := newClientHarness(t)
	proxy := newTimeProxy(t, h.server)
	computer := h.station("installation-fixture-a")
	client := proxy.client(computer.manager)
	ctx := context.Background()
	now := time.Now().UTC()

	// La licencia se firma con la hora real (su issued_at); la respuesta dice 3 horas adelante.
	proxy.set(contractInstant(now), contractInstant(now.Add(3*time.Hour)))
	if _, err := client.Activate(ctx, perpetualKey); err != nil {
		t.Fatal(err)
	}
	near(t, "el server_time de la respuesta aceptada", computer.manager.TrustedTime(), now.Add(3*time.Hour))

	// Una licencia alterada se ignora y su server_time también.
	h.server.AlterNext()
	proxy.set(contractInstant(now), contractInstant(now.Add(9*time.Hour)))
	_, err := client.Refresh(ctx)
	var rejected *licensing.ResponseRejectedError
	if !errors.As(err, &rejected) {
		t.Fatalf("la licencia alterada se rechaza: %v", err)
	}
	near(t, "el server_time de una licencia rechazada no cuenta", computer.manager.TrustedTime(), now.Add(3*time.Hour))
}

// «Comprobar la hora con internet» pide solo un desafío (D-9): `activate` sin activación y `refresh` con ella. Lee su
// server_time o, sin él (un servidor 1.0) o con una forma inválida, su expires_at menos 5 minutos. Nunca hace la
// consulta de actualización, así que no instala la revisión nueva que espera, y no toca la última hora confiable.
func TestL2ServerTimeAsksOnlyForAChallenge(t *testing.T) {
	h := newClientHarness(t)
	proxy := newTimeProxy(t, h.server)
	computer := h.station("installation-fixture-a")
	client := proxy.client(computer.manager)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	// Sin activación: el desafío de activate y su server_time.
	internet := now.Add(-3 * time.Hour)
	proxy.set(contractInstant(internet), "")
	got, err := client.ServerTime(ctx)
	if err != nil || got.Source != licensing.ServerTimeFromChallenge || !got.Time.Equal(internet) {
		t.Fatalf("sin activación, el server_time del desafío: %+v %v", got, err)
	}
	if actions := proxy.takeChallenges(); len(actions) != 1 || actions[0] != licensing.ActionActivate {
		t.Fatalf("sin activación, un desafío de activate: %v", actions)
	}
	if !computer.manager.TrustedTime().IsZero() {
		t.Fatalf("la hora del desafío no es hora confiable: %s", computer.manager.TrustedTime())
	}

	// Un servidor 1.0 sin server_time, o uno con una forma inválida: el expires_at menos 5 minutos.
	for _, value := range []string{"", "ayer"} {
		proxy.set(value, "")
		got, err = client.ServerTime(ctx)
		if err != nil || got.Source != licensing.ServerTimeFromChallengeExpiry {
			t.Fatalf("server_time %q: %+v %v", value, got, err)
		}
		near(t, "el expires_at del desafío menos 5 minutos", got.Time, now)
	}
	proxy.takeChallenges()

	// Con activación: el desafío de refresh, sin la consulta.
	proxy.set(contractInstant(now), "")
	if _, err := client.Activate(ctx, perpetualKey); err != nil {
		t.Fatal(err)
	}
	trusted := computer.manager.TrustedTime()
	if err := h.server.Renew(perpetualKey, 1); err != nil {
		t.Fatal(err)
	}
	proxy.takeChallenges()
	refreshes := countCalls(h.server, licensing.ActionRefresh)
	for _, internet := range []time.Time{now.Add(120 * time.Hour), now.Add(-120 * time.Hour)} {
		proxy.set(contractInstant(internet), "")
		got, err = client.ServerTime(ctx)
		if err != nil || got.Source != licensing.ServerTimeFromChallenge || !got.Time.Equal(internet) {
			t.Fatalf("con activación, el server_time del desafío: %+v %v", got, err)
		}
		if actions := proxy.takeChallenges(); len(actions) != 1 || actions[0] != licensing.ActionRefresh {
			t.Fatalf("con activación, un desafío de refresh: %v", actions)
		}
		if !computer.manager.TrustedTime().Equal(trusted) {
			t.Fatalf("la hora del desafío ni sube ni baja la hora confiable: %s, antes %s", computer.manager.TrustedTime(), trusted)
		}
	}
	if countCalls(h.server, licensing.ActionRefresh) != refreshes {
		t.Fatal("«Comprobar la hora» no hace la consulta de actualización")
	}
	if status := computer.manager.Status(); status.Revision != 1 {
		t.Fatalf("no instala la revisión nueva: revisión %d", status.Revision)
	}
}

func countCalls(server *licensetest.Server, action string) int {
	count := 0
	for _, call := range server.Calls() {
		if call.Action == action {
			count++
		}
	}
	return count
}
