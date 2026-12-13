package cloudsync

// La conexión automática con ADEL POS Cloud (etapa N3; contrato 1.1.0, sección 5 bis; guía 1 bis; especificación §2;
// docs/ETAPA_N3_AVANCE.md, Fase 0 §4 y decisiones N3-D4 a N3-D8, N3-D13 y N3-D14). La usan las rutas cloud/auto-check,
// cloud/auto-link y cloud/unlink con «elsewhere» (administration/cloud.go), y la consulta de fondo del ciclo
// (worker.go). Etapa N3.1 (contrato 1.1.1, secciones 5 bis.3, 5 bis.5 a 5 bis.7 y 17.5; especificación
// docs/etapas/ETAPA_N3_1_NUBE_BRANCH_ID.md §2): el destino se confirma por el branch_id de la consulta, no por el nombre.
//
// Reglas que nada de aquí rompe:
//
//   - **Nunca se vincula sin la aceptación del aviso.** Este archivo solo llama a POST /links/auto desde AutoLink, que
//     solo llama la ruta cloud/auto-link después de comprobar notice_accepted y notice_version. La consulta de fondo
//     nunca vincula: solo consulta (POST /links/auto/check) y guarda lo que dijo.
//   - **Nunca se vincula a una sucursal distinta de la que aceptó la persona** (etapa N3.1). Si la consulta trajo
//     link.branch_id (nube 1.1.1), lo que pide la pantalla debe traer ese mismo branch_id, se manda como
//     expected_branch_id en los tres botones y el 200 debe responder ese mismo branch_id; el nombre no cuenta (una
//     sucursal renombrada es la misma). Sin branch_id en la consulta (nube 1.1.0, contrato 17.5), la regla de la N3: los
//     dos nombres. Con branch_mismatch no se vincula: la pantalla vuelve a consultar y pide aceptar otra vez.
//   - **La consulta no satura la nube** (N3-D6): una consulta es GET /api/health + un desafío «link» + POST
//     /links/auto/check (y GET /status con installation_linked_elsewhere). Una a la vez por host (revisión R-2): las
//     llamadas que llegan mientras otra está en curso esperan esa misma respuesta (o, si es de otra llave del mismo host,
//     a que termine). Se reutiliza por llave (dirección, licencia y par): una respuesta 200 de la nube o un error que la
//     nube respondió (también un 200 ilegible, R-4), AutoCheckReuse (2 min; o el Retry-After si es mayor, hasta una
//     hora); sin respuesta (red, plazo, TLS), autoCheckNoAnswerReuse (10 s). El Retry-After de la consulta o de la
//     vinculación (R-3) es una espera **del host**, compartida por todas las llaves y todas las terminales: mientras
//     dura, ni la consulta ni la vinculación automáticas llaman a la nube (CLOUD_BUSY). Lo consultado se olvida al
//     vincular o al rechazar la nube una vinculación, y al desconectar; la espera del host no.
//   - **Solo en tres momentos** (N3-D7; especificación §2.1): la consulta de fondo (una vez por revisión de la licencia,
//     solo después de que el gestor aceptó una licencia nueva en este proceso: nunca al arrancar), al abrir la pantalla
//     y con «Volver a revisar» (las dos por POST cloud/auto-check). Nunca en Status ni en GET cloud/auto-check.
//   - La red nunca va dentro de una transacción ni con un candado consultivo; lo guardado de la consulta de fondo
//     (la 0035) se escribe en su transacción corta (store.go).

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/licensing"
)

// Estados de la consulta (Fase 0 §4): Go los calcula y la pantalla no calcula nada.
const (
	AutoStateReady                = "ready"
	AutoStateReadyReplacing       = "ready_replacing"
	AutoStateAlreadyLinked        = "already_linked"
	AutoStateReplacementAvailable = "replacement_available"
	AutoStateReplacementRejected  = "replacement_rejected"
	AutoStateReplacementExpired   = "replacement_expired"
	AutoStateReplacementPending   = "replacement_pending"
	AutoStateBranchNotReady       = "branch_not_ready"
	AutoStateAccountSuspended     = "account_suspended"
	AutoStateAutoLinkDisabled     = "auto_link_disabled"
	AutoStateCloudInactive        = "cloud_inactive"
	AutoStateLinkedElsewhere      = "linked_elsewhere"
	AutoStateLicenseInvalid       = "license_invalid"
	AutoStateRejectedOther        = "rejected_other"
	AutoStateUnsupported          = "unsupported"
	AutoStateFailed               = "failed"
	AutoStateNotApplicable        = "not_applicable"
)

// Intenciones de POST cloud/auto-link: lo que puede hacer el botón que presionó la persona.
const (
	AutoIntentConnect = "connect"
	AutoIntentRecover = "recover"
	AutoIntentReplace = "replace"
)

const (
	// AutoCheckReuse es lo que se reutiliza una respuesta de la nube (N3-D6): a lo más 30 consultas por hora por la
	// pantalla, la mitad de las 60 que la nube admite por dirección (contrato 16.2). ADEL_TEST_CLOUD_AUTO_REUSE lo
	// cambia solo con test_mode (N3-D14).
	AutoCheckReuse = 2 * time.Minute
	// autoCheckNoAnswerReuse es lo que se reutiliza una consulta sin respuesta de la nube: poco, para no hacer esperar
	// a quien recuperó el internet.
	autoCheckNoAnswerReuse = 10 * time.Second
	// autoCheckRetryAfterMax es lo más que se respeta un Retry-After de la nube.
	autoCheckRetryAfterMax = time.Hour
	// autoCheckTimeout limita una consulta completa (la salud, el desafío, la consulta y, con
	// installation_linked_elsewhere, GET /status), con su propio plazo e independiente de la petición que la empezó.
	autoCheckTimeout = 60 * time.Second
	// autoTestReuseMin y autoTestReuseMax son lo que acepta ADEL_TEST_CLOUD_AUTO_REUSE.
	autoTestReuseMin = time.Second
	autoTestReuseMax = AutoCheckReuse
)

// AutoTargetView es el destino que da la consulta: la sucursal (su branch_id), la cuenta y la sucursal por su nombre, y
// si vincular cerraría la vinculación de otra computadora.
type AutoTargetView struct {
	// BranchID es link.branch_id de la consulta (contrato 1.1.1; etapa N3.1): con él se confirma el destino. No viene con
	// una nube 1.1.0.
	BranchID             string `json:"branch_id,omitempty"`
	AccountName          string `json:"account_name"`
	BranchName           string `json:"branch_name"`
	ReplacesInstallation bool   `json:"replaces_installation"`
}

// AutoPlaceView es una cuenta con su sucursal: la vinculación de este par en otra sucursal (installation_linked_elsewhere,
// de GET /status), o la que respondió el 200 de POST /links/auto con otro destino (revisión R-1, con su branch_id).
type AutoPlaceView struct {
	BranchID    string `json:"branch_id,omitempty"`
	AccountName string `json:"account_name"`
	BranchName  string `json:"branch_name"`
}

// AutoErrorView es el error de una consulta «failed», con los códigos de las rutas (administration.cloudFault).
type AutoErrorView struct {
	Code              string  `json:"code"`
	Message           string  `json:"message"`
	CloudCode         *string `json:"cloud_code,omitempty"`
	RetryAfterSeconds *int    `json:"retry_after_seconds,omitempty"`
}

// AutoCheckView es la respuesta de POST cloud/auto-check (y la de «check» de GET cloud/auto-check).
type AutoCheckView struct {
	State   string `json:"state"`
	Message string `json:"message"`
	// Target es «link» de la consulta, con ready, ready_replacing, already_linked y los cuatro replacement_*.
	Target *AutoTargetView `json:"target"`
	// Replacement es «replacement» de la consulta, tal cual, con los replacement_* (null con replacement_available).
	Replacement *client.AutoLinkReplacement `json:"replacement"`
	// Elsewhere es la vinculación de este par en otra sucursal (linked_elsewhere), o null si GET /status no respondió.
	Elsewhere *AutoPlaceView `json:"elsewhere"`
	// LicenseReason es details.reason de license_invalid (se registra; no se muestra en inglés).
	LicenseReason *string `json:"license_reason"`
	// Cloud es el objeto «cloud» de la consulta, o null.
	Cloud *client.Cloud `json:"cloud"`
	// Error es el error de failed (la ruta lo arma con Problem).
	Error *AutoErrorView `json:"error"`
	// LinkCode: si se ofrece la clave (contrato 5 bis.5: siempre, salvo already_linked y tres códigos).
	LinkCode bool `json:"link_code"`
	// Intent es lo que puede mandar cloud/auto-link, o null si no hay botón que vincule.
	Intent *string `json:"intent"`
	// ServerID es el de esta computadora (para mostrarlo con una solicitud de reemplazo pendiente) y Address, la
	// dirección base consultada.
	ServerID string `json:"server_id"`
	Address  string `json:"address"`
	// CheckedAt es cuándo se consultó; RecheckAfter y RecheckWaitSeconds, hasta cuándo «Volver a revisar» queda apagado
	// (la reutilización o el Retry-After). Fresh: se consultó durante esta llamada.
	CheckedAt          string `json:"checked_at"`
	RecheckAfter       string `json:"recheck_after"`
	RecheckWaitSeconds int    `json:"recheck_wait_seconds"`
	Fresh              bool   `json:"fresh"`
	// Problem es el error de una consulta «failed» (la red, otro entorno o un error que respondió la nube), para que la
	// ruta arme Error y Message con sus códigos. No viaja.
	Problem error `json:"-"`
}

// AutoNoticeView es el aviso de la pantalla principal (N3-D9): la licencia con que la consulta de fondo dijo «ready».
type AutoNoticeView struct {
	LicenseID       string `json:"license_id"`
	LicenseRevision int64  `json:"license_revision"`
	CheckedAt       string `json:"checked_at"`
}

// AutoStatusView es la respuesta de GET cloud/auto-check: solo lo guardado, sin llamar a la nube.
type AutoStatusView struct {
	Available      bool            `json:"available"`
	ServerID       *string         `json:"server_id"`
	DefaultAddress *string         `json:"default_address"`
	Linked         bool            `json:"linked"`
	Notice         *AutoNoticeView `json:"notice"`
	Check          *AutoCheckView  `json:"check"`
}

// AutoTargetChangedError: POST cloud/auto-link (o cloud/unlink con «elsewhere») no coincide con la última consulta
// guardada para la dirección, la licencia y el par de ahora (N3-D5), o la nube respondió que la sucursal de la licencia
// ya no es la de la consulta. Reason: no_check, state, target o branch_mismatch (etapa N3.1: el 409 de la nube, que va
// en Cloud).
type AutoTargetChangedError struct {
	Reason string
	// Cloud es el rechazo de la nube con branch_mismatch (nil con los demás motivos).
	Cloud *client.APIError
}

// AutoReasonBranchMismatch es el motivo de AutoTargetChangedError con el 409 branch_mismatch de la nube.
const AutoReasonBranchMismatch = "branch_mismatch"

// Error implementa la interfaz error.
func (problem *AutoTargetChangedError) Error() string {
	return "lo que dijo ADEL POS Cloud cambió: " + problem.Reason
}

// Unwrap da el rechazo de la nube (branch_mismatch), si lo hubo.
func (problem *AutoTargetChangedError) Unwrap() error {
	if problem.Cloud == nil {
		return nil
	}
	return problem.Cloud
}

// autoAnswer es una consulta guardada: la vista (sin Fresh ni la espera, que se calculan al responder), cuándo se hizo,
// hasta cuándo se reutiliza y si la nube la respondió.
type autoAnswer struct {
	view      AutoCheckView
	checkedAt time.Time
	until     time.Time
	// busy es la espera que pidió la nube con Retry-After (revisión R-2): se guarda para el host, no para la llave.
	busy *autoBusy
	// answered: la nube respondió algo que no cambia si se repite (un 200 de la consulta, una nube anterior a la 1.1.0,
	// otro entorno o un error que no se reintenta). Solo así la consulta de fondo da por consultada la revisión.
	answered bool
	// ready: la consulta respondió «ready» (con o sin reemplazo aprobado).
	ready bool
	// fault es la firma negada a media consulta: no es un estado, no se guarda y la ruta responde su error.
	fault error
}

// autoFlight es la consulta en curso de un host, que comparten las llamadas de esa llave que llegan mientras dura.
type autoFlight struct {
	key        string
	host       string
	generation uint64
	done       chan struct{}
	// answer se escribe antes de cerrar done y solo se lee después.
	answer autoAnswer
}

// autoBusy es una espera que pidió la nube (Retry-After) para un host: su fin, el error con que la pidió y cuándo.
type autoBusy struct {
	until time.Time
	at    time.Time
	err   *client.APIError
}

// autoCacheKeys es cuántas llaves guarda la consulta (la más vieja se descarta). En la práctica hay una: la dirección
// por omisión con la licencia y el par de ahora.
const autoCacheKeys = 8

// autoCache es lo guardado de la consulta (la memoria del proceso; lo de la consulta de fondo también va a la base).
type autoCache struct {
	mutex sync.Mutex
	// generation sube al olvidar: una consulta que estaba en curso entonces ya no se guarda.
	generation uint64
	// answers es la última consulta de cada llave (dirección, licencia y par), aunque ya no se reutilice.
	answers map[string]*autoAnswer
	// flights es la consulta en curso de cada host: una a la vez por host.
	flights map[string]*autoFlight
	// busy es la espera que pidió la nube a cada host (la consulta o la vinculación). Olvidar no la quita.
	busy map[string]autoBusy
}

// autoKey es la llave de una consulta: la dirección base, el SHA-256 de la licencia y el server_id.
func autoKey(baseURL, licenseSHA, serverID string) string {
	return baseURL + "\n" + licenseSHA + "\n" + serverID
}

// autoHost es el host de una dirección base (el de los mensajes firmados): las esperas y «una a la vez» son por host.
func autoHost(baseURL string) string {
	if host, err := contract.HostFromBaseURL(baseURL); err == nil {
		return host
	}
	return baseURL
}

// initLocked prepara los mapas (con el mutex tomado).
func (cache *autoCache) initLocked() {
	if cache.answers == nil {
		cache.answers = map[string]*autoAnswer{}
		cache.flights = map[string]*autoFlight{}
		cache.busy = map[string]autoBusy{}
	}
}

// storeLocked guarda la consulta de una llave y descarta la más vieja si hay más de autoCacheKeys.
func (cache *autoCache) storeLocked(key string, answer autoAnswer) {
	cache.answers[key] = &answer
	for len(cache.answers) > autoCacheKeys {
		oldest := ""
		for current, stored := range cache.answers {
			if current != key && (oldest == "" || stored.checkedAt.Before(cache.answers[oldest].checkedAt)) {
				oldest = current
			}
		}
		delete(cache.answers, oldest)
	}
}

// busyLocked es la espera vigente de un host, si hay (con el mutex tomado).
func (cache *autoCache) busyLocked(host string, now time.Time) (autoBusy, bool) {
	busy, found := cache.busy[host]
	if !found || !now.Before(busy.until) {
		return autoBusy{}, false
	}
	return busy, true
}

// noteBusyLocked guarda la espera de un host, salvo que ya haya una más larga.
func (cache *autoCache) noteBusyLocked(host string, busy autoBusy) {
	if current, found := cache.busy[host]; found && current.until.After(busy.until) {
		return
	}
	cache.busy[host] = busy
}

// HostBusyError: la nube pidió esperar a este host (Retry-After, de cualquier origen: rate_limited, unavailable…) y la
// espera sigue, así que no se le llamó. Las rutas lo responden siempre como CLOUD_BUSY con lo que falta (revisión
// R-12), para que la pantalla apague los botones ese tiempo. Unwrap da el error con que la nube pidió esperar, con
// RetryAfter igual a lo que falta.
type HostBusyError struct {
	// RetryAfter es lo que falta de la espera (al menos un segundo, en segundos enteros).
	RetryAfter time.Duration
	// Cloud es el error con que la nube pidió esperar.
	Cloud *client.APIError
}

// Error implementa la interfaz error.
func (busy *HostBusyError) Error() string {
	return "ADEL POS Cloud pidió esperar " + busy.RetryAfter.String() + " (" + busy.Cloud.Code + ")"
}

// Unwrap da el error de la nube que pidió la espera.
func (busy *HostBusyError) Unwrap() error {
	return busy.Cloud
}

// busyError es el error de una espera del host con lo que falta de ella (CLOUD_BUSY en las rutas).
func busyError(busy autoBusy, now time.Time) *HostBusyError {
	copied := *busy.err
	remaining := busy.until.Sub(now)
	copied.RetryAfter = max(time.Second, ((remaining+time.Second-1)/time.Second)*time.Second)
	return &HostBusyError{RetryAfter: copied.RetryAfter, Cloud: &copied}
}

// autoBusyOf es la espera vigente del host de una dirección base, o nil.
func (service *Service) autoBusyOf(baseURL string) *HostBusyError {
	service.auto.mutex.Lock()
	defer service.auto.mutex.Unlock()
	service.auto.initLocked()
	now := service.now()
	if busy, found := service.auto.busyLocked(autoHost(baseURL), now); found {
		return busyError(busy, now)
	}
	return nil
}

// noteLinkBusy guarda la espera que pidió la nube a la vinculación automática (revisión R-3): rate_limited en POST
// /links/auto o en su desafío. Sin Retry-After, un minuto (como cloudRejection).
func (service *Service) noteLinkBusy(baseURL string, apiError *client.APIError) {
	wait := apiError.RetryAfter
	if wait <= 0 {
		wait = defaultRetryAfter
	}
	now := service.now()
	service.auto.mutex.Lock()
	defer service.auto.mutex.Unlock()
	service.auto.initLocked()
	service.auto.noteBusyLocked(autoHost(baseURL), autoBusy{until: now.Add(min(wait, autoCheckRetryAfterMax)), at: now,
		err: apiError})
}

// forgetAutoCheck olvida lo consultado (vincular, una vinculación rechazada por la nube, desconectar): la siguiente
// llamada consulta a la nube, y una consulta en curso ya no se guarda. Las esperas que pidió la nube se quedan, y
// también los vuelos en curso (revisión R-10): la consulta nueva espera a que termine el de la generación anterior del
// mismo host, así que nunca hay dos a la vez contra la misma nube.
func (service *Service) forgetAutoCheck() {
	service.auto.mutex.Lock()
	defer service.auto.mutex.Unlock()
	service.auto.initLocked()
	service.auto.generation++
	service.auto.answers = map[string]*autoAnswer{}
}

// noteLicenseAccepted es el segundo oyente de OnLicenseAccepted: solo anota que en este proceso se aceptó una licencia
// nueva, para que el ciclo haga la consulta de fondo (N3-D7). Nunca bloquea ni llama al gestor (corre dentro de Accept,
// con su mutex tomado).
func (service *Service) noteLicenseAccepted() {
	service.autoPending.Store(true)
}

// defaultAddress es la dirección por omisión: la de ADEL_TEST_CLOUD_ADDRESS (solo con test_mode y de loopback, N3-D14)
// o la de la compilación (vacía en la de producción).
func (service *Service) defaultAddress() string {
	if service != nil && service.testAddress != "" {
		return service.testAddress
	}
	return DefaultAddressValue()
}

// defaultAddressView es defaultAddress para las vistas (null si no hay).
func (service *Service) defaultAddressView() *string {
	address := service.defaultAddress()
	if address == "" {
		return nil
	}
	return &address
}

// normalizeAddress es la dirección base de lo que se escribió, o de la dirección por omisión si se dejó vacía.
func (service *Service) normalizeAddress(address string) (string, error) {
	if strings.TrimSpace(address) == "" {
		address = service.defaultAddress()
		if address == "" {
			return "", client.ErrAddressRequired
		}
	}
	return client.NormalizeBaseURL(address)
}

// autoReuse es lo que se reutiliza una respuesta de la nube.
func (service *Service) autoReuse() time.Duration {
	if service.autoTestReuse > 0 {
		return service.autoTestReuse
	}
	return AutoCheckReuse
}

// closedByCloud dice si la nube cerró la vinculación (hace falta vincular otra vez).
func closedByCloud(stoppedCode string) bool {
	return stoppedCode == client.CodeInstallationUnlinked || stoppedCode == client.CodeInstallationNotLinked
}

// activeLink dice si hay una vinculación vigente: guardada y no cerrada por la nube.
func (service *Service) activeLink(ctx context.Context) (bool, error) {
	state, err := service.engine.State(ctx)
	if err != nil || !state.Linked {
		return false, err
	}
	stored, err := service.store.Load(ctx)
	if err != nil {
		return false, err
	}
	return !closedByCloud(stored.StoppedCode), nil
}

// autoReadiness es lo que se revisa antes de consultar o vincular, sin la red: la dirección, que no haya una
// vinculación vigente, que se pueda firmar y la licencia vigente. Devuelve la dirección base, la licencia y el par.
func (service *Service) autoReadiness(ctx context.Context, address string) (string, licensing.CloudLicense, string, error) {
	if !service.Enabled() {
		return "", licensing.CloudLicense{}, "", ErrDisabled
	}
	baseURL, err := service.normalizeAddress(address)
	if err != nil {
		return "", licensing.CloudLicense{}, "", err
	}
	active, err := service.activeLink(ctx)
	if err != nil {
		return "", licensing.CloudLicense{}, "", err
	}
	if active {
		return "", licensing.CloudLicense{}, "", ErrAlreadyLinked
	}
	if problem := service.license.SigningProblem(); problem != nil {
		return "", licensing.CloudLicense{}, "", &client.SignatureError{Err: problem}
	}
	license, ok := service.license.CloudLicense()
	if !ok {
		return "", licensing.CloudLicense{}, "", ErrLicenseRequired
	}
	return baseURL, license, service.license.ServerID(), nil
}

// AutoCheck es POST cloud/auto-check: la consulta de la conexión automática para la pantalla (al abrirla y con «Volver
// a revisar»). Sin la función «cloud» activa o en gracia no consulta (not_applicable). Si no, la consulta compartida:
// la guardada si sigue vigente, la que esté en curso o una nueva. Responde un error solo si no se puede consultar
// (ErrDisabled, la dirección, ErrAlreadyLinked, la firma, ErrLicenseRequired) o si el contexto termina; lo que pasó con
// la nube va en el estado.
func (service *Service) AutoCheck(ctx context.Context, address string) (AutoCheckView, error) {
	baseURL, license, serverID, err := service.autoReadiness(ctx, address)
	if err != nil {
		return AutoCheckView{}, err
	}
	if !service.license.Status().Cloud.Active {
		now := contract.FormatInstant(service.now())
		return AutoCheckView{State: AutoStateNotApplicable, LinkCode: true, ServerID: serverID, Address: baseURL,
			CheckedAt: now, RecheckAfter: now}, nil
	}
	answer, fresh, err := service.sharedAutoCheck(ctx, baseURL, license, serverID)
	if err != nil {
		return AutoCheckView{}, err
	}
	if answer.fault != nil {
		return AutoCheckView{}, answer.fault
	}
	return service.autoView(answer, fresh), nil
}

// AutoStatus es GET cloud/auto-check: lo guardado, sin llamar a la nube. «notice» es el aviso de la pantalla principal:
// la consulta de fondo dijo «ready» para la licencia vigente, la instalación sigue sin vincular (o con la vinculación
// cerrada por la nube) y la licencia sigue con la función «cloud» activa o en gracia. «check» es la última consulta
// para la licencia y el par de ahora (aunque ya no se reutilice).
func (service *Service) AutoStatus(ctx context.Context) (AutoStatusView, error) {
	view := AutoStatusView{DefaultAddress: service.defaultAddressView()}
	if !service.Enabled() {
		return view, nil
	}
	view.Available = true
	serverID := service.license.ServerID()
	if serverID != "" {
		view.ServerID = &serverID
	}
	active, err := service.activeLink(ctx)
	if err != nil {
		return view, err
	}
	view.Linked = active
	license, ok := service.license.CloudLicense()
	if !ok {
		return view, nil
	}
	if !active && service.license.Status().Cloud.Active {
		stored, err := service.store.LoadAutoCheck(ctx)
		if err != nil {
			return view, err
		}
		if stored.Ready && stored.LicenseSHA256 == license.SHA256 && stored.At != nil {
			view.Notice = &AutoNoticeView{LicenseID: license.LicenseID, LicenseRevision: license.Revision,
				CheckedAt: contract.FormatInstant(*stored.At)}
		}
	}
	if answer := service.lastAutoAnswer(license.SHA256, serverID); answer != nil {
		check := service.autoView(*answer, false)
		view.Check = &check
	}
	return view, nil
}

// lastAutoAnswer es la consulta guardada más reciente de esa licencia y ese par (con cualquier dirección), o nil.
func (service *Service) lastAutoAnswer(licenseSHA, serverID string) *autoAnswer {
	service.auto.mutex.Lock()
	defer service.auto.mutex.Unlock()
	var latest *autoAnswer
	for key, stored := range service.auto.answers {
		if strings.HasSuffix(key, "\n"+licenseSHA+"\n"+serverID) && (latest == nil || stored.checkedAt.After(latest.checkedAt)) {
			latest = stored
		}
	}
	if latest == nil {
		return nil
	}
	answer := *latest
	return &answer
}

// autoAnswerFor es la consulta guardada con esa llave exacta (aunque ya no se reutilice), o nil.
func (service *Service) autoAnswerFor(key string) *autoAnswer {
	service.auto.mutex.Lock()
	defer service.auto.mutex.Unlock()
	stored := service.auto.answers[key]
	if stored == nil {
		return nil
	}
	answer := *stored
	return &answer
}

// autoView arma la vista de una consulta guardada: la espera de «Volver a revisar» es relativa a ahora.
func (service *Service) autoView(answer autoAnswer, fresh bool) AutoCheckView {
	view := answer.view
	view.CheckedAt = contract.FormatInstant(answer.checkedAt)
	view.RecheckAfter = contract.FormatInstant(answer.until)
	if wait := answer.until.Sub(service.now()); wait > 0 {
		view.RecheckWaitSeconds = int((wait + time.Second - 1) / time.Second)
	}
	view.Fresh = fresh
	return view
}

// sharedAutoCheck es la consulta compartida (N3-D6 y revisión R-2): si el host tiene una espera vigente (Retry-After de
// la consulta o de la vinculación), esa espera como un «failed» sin llamar a la nube; si no, la guardada para esa llave
// si no venció; la que esté en curso para esa llave (de la generación vigente); o, cuando el host no tiene otra en
// curso, una nueva con su propio plazo, que no depende de la petición que la empezó (si esa se cancela, la respuesta
// sirve a las demás y queda guardada). Si el host tiene en curso la de otra llave, o una de antes de olvidar (otra
// generación, revisión R-10), espera a que termine y vuelve a ver: una a la vez por host, siempre. fresh dice si se consultó
// durante esta llamada. Solo devuelve un error si el contexto de la llamada termina mientras espera.
func (service *Service) sharedAutoCheck(ctx context.Context, baseURL string, license licensing.CloudLicense,
	serverID string) (autoAnswer, bool, error) {
	cache := &service.auto
	key := autoKey(baseURL, license.SHA256, serverID)
	host := autoHost(baseURL)
	for {
		cache.mutex.Lock()
		cache.initLocked()
		now := service.now()
		if busy, found := cache.busyLocked(host, now); found {
			cache.mutex.Unlock()
			view := AutoCheckView{State: AutoStateFailed, LinkCode: true, ServerID: serverID, Address: baseURL,
				Problem: busyError(busy, now)}
			return autoAnswer{view: view, checkedAt: busy.at, until: busy.until}, false, nil
		}
		if stored := cache.answers[key]; stored != nil && now.Before(stored.until) {
			answer := *stored
			cache.mutex.Unlock()
			return answer, false, nil
		}
		flight := cache.flights[host]
		if flight != nil && (flight.key != key || flight.generation != cache.generation) {
			// Otra llave del mismo host, o una consulta de antes de olvidar, está consultando: se espera y se vuelve a ver
			// (quizá ya hay una espera del host; la de antes de olvidar no se guarda).
			cache.mutex.Unlock()
			select {
			case <-flight.done:
				continue
			case <-ctx.Done():
				return autoAnswer{}, false, ctx.Err()
			}
		}
		if flight == nil {
			flight = &autoFlight{key: key, host: host, generation: cache.generation, done: make(chan struct{})}
			cache.flights[host] = flight
			go service.flyAuto(context.WithoutCancel(ctx), flight, baseURL, license, serverID)
		}
		cache.mutex.Unlock()
		select {
		case <-flight.done:
			return flight.answer, true, nil
		case <-ctx.Done():
			return autoAnswer{}, false, ctx.Err()
		}
	}
}

// flyAuto hace la consulta compartida con su propio plazo y la guarda si nada la invalidó mientras tanto. La espera
// que pidió la nube se guarda para el host siempre (olvidar lo consultado no la quita).
func (service *Service) flyAuto(ctx context.Context, flight *autoFlight, baseURL string, license licensing.CloudLicense,
	serverID string) {
	queryCtx, cancel := context.WithTimeout(ctx, autoCheckTimeout)
	defer cancel()
	answer := service.queryAuto(queryCtx, baseURL, license, serverID)
	cache := &service.auto
	cache.mutex.Lock()
	cache.initLocked()
	if cache.flights[flight.host] == flight {
		delete(cache.flights, flight.host)
	}
	if answer.busy != nil {
		cache.noteBusyLocked(flight.host, *answer.busy)
	}
	if cache.generation == flight.generation && answer.fault == nil {
		cache.storeLocked(flight.key, answer)
	}
	flight.answer = answer
	cache.mutex.Unlock()
	close(flight.done)
}

// queryAuto hace una consulta: GET /api/health (el entorno debe ser el de la licencia), el desafío y POST
// /links/auto/check; con installation_linked_elsewhere, también GET /status (la vinculación de este par en la otra
// sucursal). Nunca llama a POST /links/auto.
func (service *Service) queryAuto(ctx context.Context, baseURL string, license licensing.CloudLicense, serverID string) autoAnswer {
	view := AutoCheckView{LinkCode: true, ServerID: serverID, Address: baseURL}
	api := service.clientFor(baseURL)
	health, err := api.Health(ctx)
	if err != nil {
		return service.failedAuto(view, err)
	}
	if health.Environment != api.Environment() {
		return service.failedAuto(view, &OtherEnvironmentError{Cloud: health.Environment, License: api.Environment()})
	}
	response, err := api.AutoLinkCheck(ctx, license.JWS)
	if err != nil {
		if apiError := client.AsAPIError(err); apiError != nil && apiError.Code == client.CodeNotFound {
			// Una nube anterior a la 1.1.0 no tiene la ruta: la clave, como hasta la N2.
			view.State = AutoStateUnsupported
			checkedAt := service.now()
			service.logger.Info("cloud_auto_check", "state", view.State)
			return autoAnswer{view: view, checkedAt: checkedAt, until: checkedAt.Add(service.autoReuse()), answered: true}
		}
		return service.failedAuto(view, err)
	}
	autoStateOf(&view, response)
	if view.State == AutoStateLinkedElsewhere {
		if status, err := api.Status(ctx); err == nil {
			view.Elsewhere = &AutoPlaceView{AccountName: status.Link.AccountName, BranchName: status.Link.BranchName}
		} else {
			service.logger.Warn("cloud_auto_elsewhere_status_failed", "reason", err.Error())
		}
	}
	checkedAt := service.now()
	service.logger.Info("cloud_auto_check", "state", view.State)
	return autoAnswer{view: view, checkedAt: checkedAt, until: checkedAt.Add(service.autoReuse()), answered: true,
		ready: response.Result == client.AutoLinkReady}
}

// failedAuto es una consulta que no dio un 200: el estado «failed» con su problema, y lo que se reutiliza.
func (service *Service) failedAuto(view AutoCheckView, err error) autoAnswer {
	checkedAt := service.now()
	var signature *client.SignatureError
	if errors.As(err, &signature) {
		return autoAnswer{fault: err, checkedAt: checkedAt, until: checkedAt}
	}
	var transport *client.TransportError
	if errors.As(err, &transport) && transport.Reason == client.ReasonInvalidResponse {
		// Revisión R-4: un 200 que no se pudo leer es una respuesta de la nube (que esta versión no entiende), no la
		// falta de internet: se reutiliza como una respuesta y la ruta lo presenta como error del programa.
		err = client.UnexpectedResponse()
	}
	view.State = AutoStateFailed
	view.Problem = err
	answer := autoAnswer{view: view, checkedAt: checkedAt, until: checkedAt.Add(autoCheckNoAnswerReuse)}
	var environment *OtherEnvironmentError
	if errors.As(err, &environment) {
		answer.until, answer.answered = checkedAt.Add(service.autoReuse()), true
	}
	if apiError := client.AsAPIError(err); apiError != nil {
		// La nube respondió: se reutiliza como una respuesta, o lo que pida su Retry-After si es mayor. El Retry-After
		// es además una espera del host (revisión R-2).
		wait := service.autoReuse()
		if apiError.RetryAfter > 0 {
			retry := min(apiError.RetryAfter, autoCheckRetryAfterMax)
			wait = max(wait, retry)
			answer.busy = &autoBusy{until: checkedAt.Add(retry), at: checkedAt, err: apiError}
		}
		answer.until, answer.answered = checkedAt.Add(wait), !apiError.Retryable
	}
	service.logger.Warn("cloud_auto_check_failed", "reason", err.Error())
	return answer
}

// autoStateOf calcula el estado de una respuesta 200 de la consulta (Fase 0 §4, la tabla de los estados).
func autoStateOf(view *AutoCheckView, response *client.AutoLinkCheckResponse) {
	view.Cloud = response.Cloud
	var target *AutoTargetView
	if response.Link != nil {
		target = &AutoTargetView{BranchID: response.Link.BranchID, AccountName: response.Link.AccountName,
			BranchName: response.Link.BranchName, ReplacesInstallation: response.Link.ReplacesInstallation}
	}
	intent := func(value string) *string { return &value }
	switch response.Result {
	case client.AutoLinkReady:
		view.State, view.Target, view.Intent = AutoStateReady, target, intent(AutoIntentConnect)
		if target.ReplacesInstallation {
			view.State = AutoStateReadyReplacing
		}
		return
	case client.AutoLinkAlreadyLinked:
		view.State, view.Target, view.Intent, view.LinkCode = AutoStateAlreadyLinked, target, intent(AutoIntentRecover), false
		return
	}
	rejection := response.Error
	view.Message = rejection.Message
	switch rejection.Code {
	case client.CodeReplacementPendingApproval:
		view.Target, view.Replacement = target, response.Replacement
		switch {
		case response.Replacement == nil:
			view.State, view.Intent = AutoStateReplacementAvailable, intent(AutoIntentReplace)
		case response.Replacement.Status == client.ReplacementRejected:
			view.State, view.Intent = AutoStateReplacementRejected, intent(AutoIntentReplace)
		case response.Replacement.Status == client.ReplacementExpired:
			view.State, view.Intent = AutoStateReplacementExpired, intent(AutoIntentReplace)
		case response.Replacement.Status == client.ReplacementPending:
			view.State = AutoStateReplacementPending
		default:
			// Un estado de la solicitud que esta versión no conoce (una 1.x posterior): el texto de la nube y la clave,
			// sin ningún botón que escriba en la nube.
			view.State, view.Target, view.Replacement = AutoStateRejectedOther, nil, nil
		}
	case client.CodeBranchNotReady:
		view.State = AutoStateBranchNotReady
	case client.CodeAccountSuspended:
		view.State, view.LinkCode = AutoStateAccountSuspended, false
	case client.CodeAutoLinkDisabled:
		view.State = AutoStateAutoLinkDisabled
	case client.CodeCloudInactive:
		view.State = AutoStateCloudInactive
	case client.CodeInstallationLinkedElsewhere:
		view.State, view.LinkCode = AutoStateLinkedElsewhere, false
	case client.CodeLicenseInvalid:
		view.State, view.LinkCode = AutoStateLicenseInvalid, false
		if reason, ok := rejection.DetailString("reason"); ok {
			view.LicenseReason = &reason
		}
	default:
		view.State = AutoStateRejectedOther
	}
}

// AutoLinkInput es lo que manda POST cloud/auto-link (ya con el aviso aceptado: lo comprueba la ruta).
type AutoLinkInput struct {
	Address string
	// Intent es connect, recover o replace.
	Intent string
	// BranchID, AccountName y BranchName son el destino que vio y aceptó la persona: el branch_id de la consulta que le
	// mostró la pantalla (vacío si esa consulta no lo trajo, con una nube 1.1.0) y los dos nombres que leyó.
	BranchID    string
	AccountName string
	BranchName  string
}

// sameAutoTarget dice si lo que aceptó la persona es el destino de la consulta guardada (etapa N3.1, especificación
// §2): por el branch_id si la consulta lo trajo (los nombres no cuentan: una sucursal renombrada es la misma) y, solo si
// ninguno de los dos lo tiene (una nube 1.1.0, contrato 17.5), por los dos nombres, como en la N3. Un branch_id de un
// lado y no del otro nunca coincide: la consulta que vio la persona y la guardada son de nubes distintas.
func sameAutoTarget(stored AutoTargetView, input AutoLinkInput) bool {
	if stored.BranchID != "" || input.BranchID != "" {
		return stored.BranchID == input.BranchID
	}
	return stored.AccountName == input.AccountName && stored.BranchName == input.BranchName
}

// linkedAcceptedTarget dice si el 200 de POST /links/auto es el destino aceptado (revisión R-1; etapa N3.1): si se mandó
// expected_branch_id, la nube debe responder ese mismo branch_id (con otro nombre, es la misma sucursal renombrada; sin
// branch_id, la nube no lo comprobó y no se adopta); si la consulta no lo trajo (una nube 1.1.0), los dos nombres.
func linkedAcceptedTarget(target AutoTargetView, link client.AutoLinkInfo) bool {
	if target.BranchID != "" {
		return link.BranchID == target.BranchID
	}
	return link.AccountName == target.AccountName && link.BranchName == target.BranchName
}

// AutoLinkResult es lo que devuelve AutoLink.
type AutoLinkResult struct {
	*LinkResult
	// Target es el destino de la última consulta con que se comparó (el que vio la persona, con su branch_id).
	Target AutoTargetView
	// BranchID es el branch_id que respondió el 200 (el de Target; vacío con una nube 1.1.0).
	BranchID string
	// ServerID es el de esta computadora.
	ServerID string
}

// AutoLinkAttempt es lo que se sabe de un intento de AutoLink que no vinculó, para auditarlo: el destino de la última
// consulta (el que aceptó la persona, con su branch_id) y el server_id, vacíos si no se llegó a comparar; y, si la nube
// vinculó (el 200 de otro destino, revisión R-1), la vinculación que respondió y si se cerró en la nube.
type AutoLinkAttempt struct {
	BaseURL  string
	Target   *AutoTargetView
	ServerID string
	// CloudLinkID y CloudPlace son la vinculación que respondió el 200 de la nube.
	CloudLinkID string
	CloudPlace  *AutoPlaceView
	// CloudClosed dice si esa vinculación (de otro destino) se cerró en la nube con POST /unlink; nil si no aplica.
	CloudClosed *bool
}

// AutoLink es POST cloud/auto-link: vincula sin clave (contrato 5 bis.7). **Solo lo llama la ruta, después de comprobar
// la aceptación del aviso y su versión.** Una sola vinculación a la vez en este proceso (revisión R-7: con la clave,
// sin ella, desconectar). Antes de llamar a la nube: si el host tiene una espera de la nube (Retry-After, de cualquier
// origen), *HostBusyError con lo que falta, sin llamar (revisiones R-3 y R-12); y lo que se pide coincide con la última
// consulta guardada para la dirección, la licencia y el par de ahora: la intención que corresponde a su estado y el mismo
// destino (N3-D5; por el branch_id desde la N3.1, sameAutoTarget; si no, *AutoTargetChangedError). Luego la salud y el
// entorno, un desafío nuevo y POST /links/auto **con el branch_id de esa consulta en expected_branch_id**, en los tres
// botones (etapa N3.1). Con 409 branch_mismatch, *AutoTargetChangedError (branch_mismatch) sin adoptar nada: la pantalla
// vuelve a consultar y pide aceptar el destino nuevo. Con el 200, **el destino que respondió la nube debe ser el que
// aceptó la persona** (revisión R-1; linkedAcceptedTarget): si no, nada se adopta, la vinculación se cierra en la nube
// (POST /unlink, motivo by_installation) y responde *AutoTargetChangedError (target). Si coincide, lo mismo que con la
// clave (completeLink: el archivo de la vinculación, el turno y adoptLink, con su época y su carga inicial), con los
// nombres del 200 (los nuevos, si el propietario renombró la sucursal). Después de una respuesta de la nube (200 o
// rechazo), la consulta guardada se olvida, salvo con rate_limited, que deja la espera del host.
func (service *Service) AutoLink(ctx context.Context, input AutoLinkInput) (*AutoLinkResult, AutoLinkAttempt, error) {
	attempt := AutoLinkAttempt{}
	release, err := service.acquireLinking(ctx)
	if err != nil {
		return nil, attempt, err
	}
	defer release()
	baseURL, license, serverID, err := service.autoReadiness(ctx, input.Address)
	if err != nil {
		return nil, attempt, err
	}
	attempt.BaseURL, attempt.ServerID = baseURL, serverID
	if busy := service.autoBusyOf(baseURL); busy != nil {
		return nil, attempt, busy
	}
	answer := service.autoAnswerFor(autoKey(baseURL, license.SHA256, serverID))
	switch {
	case answer == nil:
		return nil, attempt, &AutoTargetChangedError{Reason: "no_check"}
	case answer.view.Intent == nil || *answer.view.Intent != input.Intent:
		return nil, attempt, &AutoTargetChangedError{Reason: "state"}
	case answer.view.Target == nil || !sameAutoTarget(*answer.view.Target, input):
		return nil, attempt, &AutoTargetChangedError{Reason: "target"}
	}
	target := *answer.view.Target
	attempt.Target = &target
	api := service.clientFor(baseURL)
	health, err := api.Health(ctx)
	if err != nil {
		return nil, attempt, err
	}
	if health.Environment != api.Environment() {
		return nil, attempt, &OtherEnvironmentError{Cloud: health.Environment, License: api.Environment()}
	}
	// El branch_id de la consulta en los tres botones (vacío solo con una nube 1.1.0, que no lo trajo).
	response, err := api.AutoLink(ctx, license.JWS, target.BranchID)
	if err != nil {
		if apiError := client.AsAPIError(err); apiError != nil {
			if apiError.Code == client.CodeRateLimited {
				// La nube pidió esperar (vinculaciones por dirección): la espera es del host, para todas las terminales,
				// y lo consultado se queda (no cambió nada en la nube).
				service.noteLinkBusy(baseURL, apiError)
			} else {
				// La nube respondió (también replacement_pending_approval, con el que guardó la solicitud, y
				// branch_mismatch): «Volver a revisar» consulta enseguida.
				service.forgetAutoCheck()
			}
			if apiError.Code == client.CodeBranchMismatch {
				// La sucursal de la licencia ya no es la que se mostró (la nube no escribió nada): nunca se reintenta con
				// otro branch_id; la pantalla vuelve a consultar y la persona acepta otra vez (etapa N3.1, §2.4).
				service.logger.Warn("cloud_auto_link_branch_mismatch", "intent", input.Intent)
				return nil, attempt, &AutoTargetChangedError{Reason: AutoReasonBranchMismatch, Cloud: apiError}
			}
		}
		return nil, attempt, err
	}
	service.forgetAutoCheck()
	attempt.CloudLinkID = response.Link.LinkID
	attempt.CloudPlace = &AutoPlaceView{BranchID: response.Link.BranchID, AccountName: response.Link.AccountName,
		BranchName: response.Link.BranchName}
	if !linkedAcceptedTarget(target, response.Link) {
		// Entre la consulta y el botón la nube vinculó a otro destino (con la 1.1.1, otro branch_id o ninguno: una nube
		// que no hizo la comprobación 6 bis; con la 1.1.0, otra cuenta o sucursal con esa licencia, o un nombre
		// distinto): nadie aceptó el aviso con ese destino. No se adopta nada y se cierra en la nube. Si el cierre falla,
		// la siguiente consulta dirá already_linked (o linked_elsewhere) con el destino real, y recuperarla pide aceptar
		// el aviso con ese destino.
		closed := service.closeUnacceptedLink(ctx, api)
		attempt.CloudClosed = &closed
		service.logger.Warn("cloud_auto_link_other_target", "closed_in_cloud", closed)
		return nil, attempt, &AutoTargetChangedError{Reason: "target"}
	}
	service.logger.Info("cloud_auto_linked", "intent", input.Intent, "replaced_installation", target.ReplacesInstallation,
		"renamed", response.Link.AccountName != target.AccountName || response.Link.BranchName != target.BranchName)
	result, err := service.completeLink(ctx, baseURL, license, response.LinkResponse())
	if err != nil {
		return nil, attempt, err
	}
	return &AutoLinkResult{LinkResult: result, Target: target, BranchID: response.Link.BranchID, ServerID: serverID}, attempt, nil
}

// closeUnacceptedLink cierra en la nube, con POST /unlink firmado (motivo by_installation, que no apaga la bandera),
// una vinculación que la nube hizo a un destino que nadie aceptó (revisión R-1). Con su propio plazo, aunque la
// petición se haya cancelado. Dice si quedó cerrada (también si la nube ya la había cerrado).
func (service *Service) closeUnacceptedLink(ctx context.Context, api *client.Client) bool {
	closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), remoteTimeout)
	defer cancel()
	_, err := api.Unlink(closeCtx)
	if err == nil {
		return true
	}
	if apiError := client.AsAPIError(err); apiError != nil && closedByCloud(apiError.Code) {
		return true
	}
	service.logger.Warn("cloud_auto_link_close_failed", "reason", err.Error())
	return false
}

// UnlinkElsewhereResult es lo que devuelve UnlinkElsewhere.
type UnlinkElsewhereResult struct {
	UnlinkResult
	BaseURL string
	// Elsewhere es la vinculación que se cerró, como la dio la última consulta (nil si GET /status no respondió).
	Elsewhere *AutoPlaceView
}

// UnlinkElsewhere es POST cloud/unlink con «elsewhere» (N3-D13): cierra en la nube la vinculación de este par en otra
// sucursal (installation_linked_elsewhere), con POST /unlink firmado en esa dirección (motivo by_installation), **sin
// tocar lo local y sin adoptar esa vinculación**: adoptarla enviaría datos a otra sucursal sin que nadie aceptara el
// aviso. Solo sin una vinculación vigente aquí y si la última consulta de esa dirección dijo linked_elsewhere (si no,
// *AutoTargetChangedError). Con una respuesta de la nube, la consulta guardada se olvida.
func (service *Service) UnlinkElsewhere(ctx context.Context, address string) (*UnlinkElsewhereResult, error) {
	if !service.Enabled() {
		return nil, ErrDisabled
	}
	release, err := service.acquireLinking(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	baseURL, err := service.normalizeAddress(address)
	if err != nil {
		return nil, err
	}
	active, err := service.activeLink(ctx)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, &AutoTargetChangedError{Reason: "state"}
	}
	if problem := service.license.SigningProblem(); problem != nil {
		return nil, &client.SignatureError{Err: problem}
	}
	license, _ := service.license.CloudLicense()
	answer := service.autoAnswerFor(autoKey(baseURL, license.SHA256, service.license.ServerID()))
	if answer == nil {
		return nil, &AutoTargetChangedError{Reason: "no_check"}
	}
	if answer.view.State != AutoStateLinkedElsewhere {
		return nil, &AutoTargetChangedError{Reason: "state"}
	}
	result := &UnlinkElsewhereResult{BaseURL: baseURL, Elsewhere: answer.view.Elsewhere}
	_, err = service.clientFor(baseURL).Unlink(ctx)
	apiError := client.AsAPIError(err)
	switch {
	case err == nil:
		result.CloudUnlinked = true
	case apiError != nil && closedByCloud(apiError.Code):
		result.CloudUnlinked, result.AlreadyUnlinked = true, true
	default:
		if apiError != nil {
			service.forgetAutoCheck()
		}
		return nil, err
	}
	service.forgetAutoCheck()
	service.logger.Info("cloud_unlinked_elsewhere", "already", result.AlreadyUnlinked)
	return result, nil
}

// backgroundAutoCheck es la consulta de fondo (N3-D7), en el ciclo sin vinculación (o con la vinculación cerrada por la
// nube), con el turno ya tomado. Solo si en este proceso el gestor aceptó una licencia nueva (nunca al arrancar), la
// licencia vigente trae «cloud» activa o en gracia, hay una dirección por omisión permitida (la de la compilación o la de
// ADEL_TEST_CLOUD_ADDRESS; en test_mode, sin ADEL_CLOUD_ALLOW_REMOTE, solo loopback), se puede firmar y esa licencia
// no se consultó ya (auto_check_license_sha256). Usa la consulta compartida. Con una respuesta de la nube guarda la
// licencia, si dijo «ready» y cuándo. **Nunca llama a POST /links/auto.**
func (service *Service) backgroundAutoCheck(ctx context.Context) {
	if !service.autoPending.Load() {
		return
	}
	license, ok := service.license.CloudLicense()
	if !ok || !service.license.Status().Cloud.Active || service.license.SigningProblem() != nil {
		return
	}
	address := service.defaultAddress()
	if address == "" {
		return
	}
	baseURL, err := client.NormalizeBaseURL(address)
	if err != nil || service.clientFor(baseURL).Problem() != nil {
		return
	}
	stored, err := service.store.LoadAutoCheck(ctx)
	if err != nil {
		service.logger.Warn("cloud_auto_check_state_failed", "reason", err.Error())
		return
	}
	if stored.LicenseSHA256 == license.SHA256 {
		return
	}
	answer, _, err := service.sharedAutoCheck(ctx, baseURL, license, service.license.ServerID())
	if err != nil || answer.fault != nil || !answer.answered {
		return
	}
	checkedAt := answer.checkedAt
	if err := service.store.SaveAutoCheck(ctx, autoCheckState{LicenseSHA256: license.SHA256, Ready: answer.ready,
		At: &checkedAt}); err != nil {
		service.logger.Warn("cloud_auto_check_not_saved", "reason", err.Error())
		return
	}
	service.logger.Info("cloud_auto_check_background", "state", answer.view.State, "ready", answer.ready)
}

// clearAutoReady apaga «ready» de la consulta de fondo al vincular (con clave, sin ella o al recuperar la vinculación):
// el aviso de la pantalla principal ya no aplica, tampoco después de desconectar. Conserva la licencia consultada.
func (service *Service) clearAutoReady(ctx context.Context) {
	stored, err := service.store.LoadAutoCheck(ctx)
	if err != nil || !stored.Ready {
		return
	}
	stored.Ready = false
	if err := service.store.SaveAutoCheck(ctx, stored); err != nil {
		service.logger.Warn("cloud_auto_check_not_saved", "reason", err.Error())
	}
}
