// Package cloudsync es el envío a ADEL POS Cloud del servidor principal (etapa N1; especificación §7 y §8; guía de
// integración, secciones 1, 2, 7 a 10 y 13). Este archivo y los de su carpeta (Fase E) son el trabajo de envío en segundo
// plano, la entrega de la licencia y lo que usan las rutas cloud/* (administration/cloud.go): vincular, el estado y
// desconectar. El motor (la época, la lectura por diferencia de instantáneas, la carga inicial y la cola de lotes) es
// internal/cloudsync/engine (Fase C), que se usa por la interfaz Engine; los registros propios son
// internal/cloudsync/records (Fase D); el sobre, los mensajes firmados y los formatos, internal/cloudsync/contract
// (Fase A); el cliente HTTP, internal/cloudsync/client.
//
// Reglas que nada de aquí rompe:
//
//   - **Solo el servidor principal envía** (serveHTTP arranca Run y lo espera al apagar), con **su propio pool de dos
//     conexiones** (OpenPool): nunca le quita una conexión a una venta.
//   - Cada ciclo toma **7820148312** (SendLock) con pg_try_advisory_lock de sesión, solo y sin esperar: ocupado, ese
//     ciclo no envía. No toma ningún otro candado ni toca ninguna transacción de una venta: si la nube no responde, el
//     restaurante no se entera.
//   - **Ningún error borra un lote: solo un 200** (Engine.Accepted).
//   - La licencia se entrega en el ciclo, nunca dentro de su aceptación (licensing.OnLicenseAccepted solo despierta al
//     trabajo).
package cloudsync

import (
	"context"
	"crypto/x509"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/licensing"
)

// LicenseSource es lo que el envío necesita del gestor de la licencia (lo cumple *licensing.Manager).
type LicenseSource interface {
	client.Signer
	// CloudLicense es la licencia vigente del gestor (la que se presenta al vincular y se entrega con PUT /license).
	CloudLicense() (licensing.CloudLicense, bool)
	// Status es el estado de la licencia (su entorno de firma).
	Status() licensing.Status
	// SigningProblem dice por qué no se puede firmar (sin identidad, copiada o sin huella), o nil.
	SigningProblem() error
	// ServerID es el server_id de la identidad cargada.
	ServerID() string
	// OnLicenseAccepted registra el aviso de cada revisión nueva aceptada.
	OnLicenseAccepted(notify func())
}

// Options configura el envío.
type Options struct {
	// Pool es el pool propio del envío (OpenPool), para el candado y su estado.
	Pool *pgxpool.Pool
	// Engine es el motor. Sin él el envío está desactivado: Run termina enseguida y las rutas responden que la función no
	// está disponible.
	Engine Engine
	// License es el gestor de la licencia: firma, la licencia vigente y su aviso.
	License LicenseSource
	// LinkFile es la ruta del archivo de la vinculación fuera de la base (linkfile.go); vacía, no se guarda.
	LinkFile string
	// AppVersion es la versión de AD-EL POS.
	AppVersion string
	// TestMode: el servidor de las pruebas solo habla con loopback (client.Options.TestMode), salvo AllowRemote.
	TestMode bool
	// AllowRemote: con TestMode, también con direcciones que no son de loopback (ADEL_CLOUD_ALLOW_REMOTE=1, etapa N2,
	// N2-D4; client.Options.AllowRemote). Solo la prueba a mano contra la nube de pruebas real.
	AllowRemote bool
	// RootCAs reemplaza a las autoridades del sistema (pruebas con una nube simulada con TLS).
	RootCAs *x509.CertPool
	// Logger recibe los avisos técnicos (sin licencias, claves ni cuerpos).
	Logger *slog.Logger
	// Now es el reloj. Sin valor, time.Now.
	Now func() time.Time
	// Interval es la espera entre ciclos sin nada pendiente (sin valor, cada 5 minutos, guía 2).
	Interval time.Duration
	// RequestTimeout es el plazo de cada petición a la nube (sin valor, client.RequestTimeout).
	RequestTimeout time.Duration
	// AutoCheckAddress (etapa N3, N3-D14; ADEL_TEST_CLOUD_ADDRESS) reemplaza a la dirección de la compilación como
	// dirección por omisión (la de la consulta de fondo de la conexión automática, default_address y una vinculación sin
	// dirección). Solo con TestMode y solo una dirección de loopback (client.LoopbackAddress); si no, se ignora.
	AutoCheckAddress string
	// AutoCheckReuse (etapa N3, N3-D14; ADEL_TEST_CLOUD_AUTO_REUSE) reemplaza a AutoCheckReuse (2 min), de 1 s a 2 min.
	// Solo con TestMode; si no, se ignora.
	AutoCheckReuse time.Duration

	// store y locker reemplazan a los de PostgreSQL (pruebas sin base).
	store  stateStore
	locker locker
}

// Valores del calendario (guía 2 y 9; contrato 7.2 y 15.4).
const (
	// DefaultInterval es la espera entre ciclos cuando no hay nada pendiente.
	DefaultInterval = 5 * time.Minute
	// backoffFirst y backoffMax son la espera creciente: a los 30 s y al doble cada vez, hasta 30 minutos.
	backoffFirst = 30 * time.Second
	backoffMax   = 30 * time.Minute
	// hourlyPause es la pausa de cloud_inactive y account_suspended: se reintenta cada hora.
	hourlyPause = time.Hour
	// cycleBudget es lo que un ciclo sigue empezando envíos mientras haya lotes pendientes; después suelta el candado y
	// el turno, y el siguiente empieza enseguida (así las rutas nunca esperan un ciclo largo de la carga inicial).
	cycleBudget = 30 * time.Second
	// defaultRetryAfter es la espera de un rate_limited que no dijo cuánto.
	defaultRetryAfter = time.Minute
	// longTransaction es la edad desde la que una transacción abierta se avisa como «envío retrasado».
	longTransaction = 10 * time.Minute
)

// ErrDisabled: esta versión no tiene el motor del envío (la función no está disponible).
var ErrDisabled = errors.New("el envío a ADEL POS Cloud no está disponible en esta versión")

// Service es el envío: el trabajo de fondo y las operaciones de las rutas. Es seguro para uso concurrente.
type Service struct {
	options Options
	engine  Engine
	license LicenseSource
	store   stateStore
	locker  locker
	logger  *slog.Logger
	now     func() time.Time

	// turn deja una sola cosa a la vez sobre el estado local en este proceso: un ciclo del trabajo, vincular o
	// desconectar (se espera con el contexto; el candado 7820148312 lo resuelve entre procesos).
	turn chan struct{}
	// wake despierta al trabajo antes de su espera: una licencia nueva, una vinculación nueva.
	wake chan struct{}
	// linking deja una sola operación de vinculación a la vez en este proceso (etapa N3, revisión R-7): vincular con la
	// clave o sin ella y desconectar (también en otra sucursal). La segunda espera con su contexto y después ve lo que
	// dejó la primera (CLOUD_ALREADY_LINKED). Es solo memoria: ni candados consultivos ni transacciones, y el ciclo y las
	// ventas nunca lo esperan (se toma antes del turno, nunca con él).
	linking chan struct{}

	mutex sync.Mutex
	// clients guarda el cliente de cada dirección (reutiliza sus conexiones).
	clients map[string]*client.Client
	// programStops son los flujos detenidos por un error del programa (invalid_request, invalid_batch,
	// unsupported_media_type, method_not_allowed, not_found, signature_invalid, una respuesta inesperada): no se
	// reintentan en este proceso; al reiniciar el servidor se vuelve a intentar. La llave es «live», «history» o «all».
	programStops map[string]programStop
	// programEpoch es la época en que se detuvo un flujo por un error del programa: con otra, esas paradas ya no aplican.
	programEpoch string
	// startupCheckpoint: el siguiente BuildLive es el primero desde que arrancó (el corte de arranque).
	startupCheckpoint bool
	// statusChecked: ya se consultó GET /status después de arrancar (revisión de la licencia de la nube).
	statusChecked bool
	// legacyEpoch es la época en que se guardó por última vez data.legacy_batches_complete de una respuesta de la nube
	// (GET /status, vincular o un lote): antes de la carga inicial de otra época se vuelve a consultar.
	legacyEpoch string
	// identityProblem es la firma negada en el último ciclo (instalación copiada, sin huella o sin identidad).
	identityProblem error

	// remote es la última consulta de GET /status para la pantalla, que se reutiliza unos segundos (remotestatus.go).
	remote remoteCache
	// auto es la última consulta de la conexión automática, compartida y reutilizada (autolink.go, etapa N3).
	auto autoCache
	// autoPending: en este proceso el gestor aceptó una licencia nueva (OnLicenseAccepted); nace apagada, así que la
	// consulta de fondo nunca corre al arrancar (N3-D7).
	autoPending atomic.Bool
	// testAddress y autoTestReuse son AutoCheckAddress y AutoCheckReuse ya revisados (vacíos sin test_mode).
	testAddress   string
	autoTestReuse time.Duration
}

// programStop es un error del programa que detuvo un flujo en este proceso.
type programStop struct {
	Code    string
	Message string
}

// New prepara el envío. Con Engine nil queda desactivado.
func New(options Options) *Service {
	service := &Service{
		options:           options,
		engine:            options.Engine,
		license:           options.License,
		store:             options.store,
		locker:            options.locker,
		logger:            options.Logger,
		now:               options.Now,
		turn:              make(chan struct{}, 1),
		wake:              make(chan struct{}, 1),
		linking:           make(chan struct{}, 1),
		clients:           map[string]*client.Client{},
		programStops:      map[string]programStop{},
		startupCheckpoint: true,
	}
	if service.logger == nil {
		service.logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if service.now == nil {
		service.now = time.Now
	}
	if service.options.Interval <= 0 {
		service.options.Interval = DefaultInterval
	}
	if service.store == nil && options.Pool != nil {
		service.store = pgStore{pool: options.Pool}
	}
	if service.locker == nil && options.Pool != nil {
		service.locker = pgLocker{pool: options.Pool}
	}
	if options.TestMode {
		if client.LoopbackAddress(options.AutoCheckAddress) {
			service.testAddress = strings.TrimSpace(options.AutoCheckAddress)
		}
		if options.AutoCheckReuse >= autoTestReuseMin && options.AutoCheckReuse <= autoTestReuseMax {
			service.autoTestReuse = options.AutoCheckReuse
		}
	}
	if service.license != nil {
		// Etapa N3: primero se anota que el ciclo haga la consulta de fondo de la conexión automática (autolink.go), y
		// después se despierta al trabajo, para que el ciclo despertado ya vea la bandera (observación O-1 de la Fase D).
		service.license.OnLicenseAccepted(service.noteLicenseAccepted)
		// Una licencia nueva solo despierta al trabajo: la entrega va en su ciclo (cloudlicense.go de licensing).
		service.license.OnLicenseAccepted(service.Wake)
	}
	return service
}

// Enabled dice si el envío está disponible (con motor, gestor de la licencia y estado).
func (service *Service) Enabled() bool {
	return service != nil && service.engine != nil && service.license != nil && service.store != nil && service.locker != nil
}

// Wake despierta al trabajo sin esperar (nunca bloquea).
func (service *Service) Wake() {
	select {
	case service.wake <- struct{}{}:
	default:
	}
}

// acquireTurn espera el turno local (un ciclo, vincular o desconectar) hasta que se cancele el contexto.
func (service *Service) acquireTurn(ctx context.Context) (func(), error) {
	select {
	case service.turn <- struct{}{}:
		return func() {
			<-service.turn
		}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// acquireLinking espera el turno de las operaciones de vinculación (revisión R-7) hasta que se cancele el contexto.
func (service *Service) acquireLinking(ctx context.Context) (func(), error) {
	select {
	case service.linking <- struct{}{}:
		return func() {
			<-service.linking
		}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// clientFor es el cliente de una dirección, firmando con el entorno de la licencia (el de la compilación: la licencia
// solo se acepta si es de ese entorno).
func (service *Service) clientFor(baseURL string) *client.Client {
	environment := service.environment()
	service.mutex.Lock()
	defer service.mutex.Unlock()
	key := environment + " " + baseURL
	if existing, found := service.clients[key]; found {
		return existing
	}
	created := client.New(client.Options{
		BaseURL:     baseURL,
		Environment: environment,
		AppVersion:  service.options.AppVersion,
		Signer:      service.license,
		TestMode:    service.options.TestMode,
		AllowRemote: service.options.AllowRemote,
		RootCAs:     service.options.RootCAs,
		Now:         service.now,
		Timeout:     service.options.RequestTimeout,
		Logger:      service.logger,
	})
	service.clients[key] = created
	return created
}

// environment es el entorno que se firma: el de la licencia vigente, o el de la compilación si no hay licencia.
func (service *Service) environment() string {
	if license, ok := service.license.CloudLicense(); ok && license.Environment != "" {
		return license.Environment
	}
	return service.license.Status().Environment
}

// Run es el trabajo de envío mientras el servidor funciona: un ciclo, y espera (o lo despiertan) hasta el siguiente.
// Termina al cancelarse el contexto (el apagado), sin dejar ninguna transacción ni candado tomados. Sin motor, termina
// enseguida.
func (service *Service) Run(ctx context.Context) {
	if !service.Enabled() {
		service.logger.Info("cloud_sync_disabled")
		return
	}
	for {
		wait := service.Cycle(ctx)
		if ctx.Err() != nil {
			return
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-service.wake:
			timer.Stop()
		case <-timer.C:
		}
	}
}

// setProgramStop detiene un flujo (o todo, con «all») por un error del programa en este proceso.
func (service *Service) setProgramStop(scope, code, message string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.programStops[scope] = programStop{Code: code, Message: message}
}

// programStopOf es el error del programa que detuvo un flujo (o todo), si hay.
func (service *Service) programStopOf(scope string) (programStop, bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	stop, found := service.programStops[scope]
	return stop, found
}

// clearProgramStops quita las paradas del programa (una época nueva, vincular o desconectar).
func (service *Service) clearProgramStops() {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.programStops = map[string]programStop{}
}

// noteProgramEpoch anota la época de las paradas del programa de un flujo.
func (service *Service) noteProgramEpoch(epoch string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.programEpoch = epoch
}

// clearStreamStopsOfOtherEpoch quita las paradas de un flujo que son de otra época (la empezara quien la empezara: el
// trabajo, el motor al armar, la importación del historial o vincular).
func (service *Service) clearStreamStopsOfOtherEpoch(run *cycleRun) {
	epoch := run.engine.Epoch
	if (run.state.LiveStoppedCode != "" || run.state.HistoryStoppedCode != "") && run.state.StoppedEpoch != epoch {
		service.logger.Info("cloud_sync_stream_stops_cleared", "reason", "epoch_changed")
		run.state.LiveStoppedCode, run.state.HistoryStoppedCode, run.state.StoppedEpoch = "", "", ""
		run.dirty = true
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.programEpoch != "" && service.programEpoch != epoch {
		delete(service.programStops, "live")
		delete(service.programStops, "history")
		service.programEpoch = ""
	}
}
