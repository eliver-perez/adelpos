package cloudsync

// El estado para la pantalla «Reportes en línea» (guía 1.3; la pantalla es de la N2): lo local (el motor y el estado
// propio del envío), siempre al momento, y, si se pide y hay vinculación, lo que responde GET /status, que se reutiliza
// unos segundos (remotestatus.go). Go calcula todo lo que se muestra, también el porcentaje de la carga inicial; la
// pantalla no calcula nada.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/licensing"
)

// Valores de StatusView.State, en orden de prioridad.
const (
	// StateUnavailable: esta versión no tiene el motor del envío.
	StateUnavailable = "unavailable"
	// StateNotLinked: sin vinculación.
	StateNotLinked = "not_linked"
	// StateStopped: dejó de enviar (la nube cerró la vinculación, hay una época más reciente, un flujo detenido por un
	// conflicto o un error del programa). Ver Stopped.
	StateStopped = "stopped"
	// StateIdentity: la firma se niega (instalación copiada, sin huella o sin identidad). Ver Identity.
	StateIdentity = "identity"
	// StatePaused: el envío espera (la nube no responde, rate_limited, cloud_inactive o account_suspended). Ver Pause.
	StatePaused = "paused"
	// StateSending: hay lotes pendientes o la carga inicial no terminó.
	StateSending = "sending"
	// StateUpToDate: todo lo armado ya llegó.
	StateUpToDate = "up_to_date"
)

// StatusView es la respuesta de GET cloud/status.
type StatusView struct {
	// Available: el envío existe en esta versión. Sin él, todo lo demás va vacío.
	Available bool   `json:"available"`
	State     string `json:"state"`
	Linked    bool   `json:"linked"`
	// CloudURL es la dirección guardada (termina en /api/v1); DefaultAddress, la de la compilación (null en la de
	// producción, que no trae ninguna).
	CloudURL       *string   `json:"cloud_url"`
	DefaultAddress *string   `json:"default_address"`
	Link           *LinkView `json:"link"`
	// LastAcceptedAt es la «Última sincronización»: el último lote con 200 (last_accepted_at del motor, que lo escribe
	// al confirmarlo). LastContactAt, la última respuesta de la nube.
	LastAcceptedAt *string `json:"last_accepted_at"`
	LastContactAt  *string `json:"last_contact_at"`
	// History es el avance de la carga inicial («Cargando historial: 45 %»).
	History HistoryView `json:"history"`
	// PendingBatches son los lotes armados que esperan su 200.
	PendingBatches PendingView `json:"pending_batches"`
	Pause          *PauseView  `json:"pause"`
	Stopped        *StopView   `json:"stopped"`
	LastError      *ErrorView  `json:"last_error"`
	// Identity: el envío está detenido por la identidad (el mismo estado que impide usar la licencia).
	Identity *IdentityView `json:"identity"`
	// Clock es el aviso de hora de la última respuesta (contrato 14): la más reciente entre la del trabajo de envío y la
	// de Remote.
	Clock ClockView `json:"clock"`
	// Cloud es el objeto «cloud» de la última respuesta de la nube, tal como llegó (contrato 15.3): manda sobre lo que
	// AD-EL POS evalúa con su licencia (guía 1.3). Es el de la respuesta más reciente: la última del trabajo de envío
	// (un lote, la licencia) o la de Remote.
	Cloud json.RawMessage `json:"cloud"`
	// QuarantinedRecords es data.quarantined_records: un error del programa que se avisa a soporte.
	QuarantinedRecords int64 `json:"quarantined_records"`
	// Checkpoint es el último corte de control que la nube comparó (etapa N2, N2-D3): con «mismatch», la pantalla avisa
	// «un corte de control que no cuadró» con «Avisa a soporte». null sin vincular o si todavía no hay ninguno.
	Checkpoint *CheckpointView `json:"checkpoint"`
	// Delayed: una transacción de la base lleva abierta desde DelayedSince (más de 10 minutos): retrasa sus propios
	// renglones de salida («Aviso de envío retrasado»).
	Delayed      bool    `json:"delayed"`
	DelayedSince *string `json:"delayed_since"`
	// License es la entrega de la licencia vigente a la nube.
	License LicenseDeliveryView `json:"license"`
	// Remote es lo que respondió GET /status (null si no se consultó o falló: ver RemoteError, con su hora en At). Se
	// reutiliza unos segundos (RemoteStatusReuse; un error, menos): RemoteCheckedAt es la hora de esa consulta, null si
	// no se consultó.
	Remote          *client.StatusResponse `json:"remote"`
	RemoteError     *ErrorView             `json:"remote_error"`
	RemoteCheckedAt *string                `json:"remote_checked_at"`
}

// LinkView es la vinculación guardada.
type LinkView struct {
	LinkID      string `json:"link_id"`
	BranchName  string `json:"branch_name"`
	AccountName string `json:"account_name"`
	LinkedAt    string `json:"linked_at"`
}

// HistoryView es el avance de la carga inicial de la época vigente.
type HistoryView struct {
	Started      bool  `json:"started"`
	SentRecords  int64 `json:"sent_records"`
	TotalRecords int64 `json:"total_records"`
	Complete     bool  `json:"complete"`
	// Percent es sent_records entre total_records, entero de 0 a 100 (100 con la carga cerrada).
	Percent int `json:"percent"`
}

// PendingView son los lotes pendientes por flujo.
type PendingView struct {
	Live    int `json:"live"`
	History int `json:"history"`
}

// PauseView es la espera vigente.
type PauseView struct {
	// Reason es el código que la causó (unavailable, network, rate_limited, cloud_inactive…).
	Reason string `json:"reason"`
	Until  string `json:"until"`
}

// StopView es lo que dejó de enviarse: todo («all») o un flujo, con su código y el texto para mostrar.
type StopView struct {
	Scope   string `json:"scope"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ErrorView es un error para mostrar: su código, el texto (el de la nube cuando lo mandó) y cuándo.
type ErrorView struct {
	Code    string  `json:"code"`
	Message string  `json:"message"`
	At      *string `json:"at"`
}

// IdentityView explica por qué no se firma.
type IdentityView struct {
	// Reason: copied, machine_unverified o identity_unavailable.
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

// ClockView es el aviso de hora.
type ClockView struct {
	Warning bool    `json:"warning"`
	Message *string `json:"message"`
}

// CheckpointView es el último corte de control comparado: «match» o «mismatch», cuándo llegó ese resultado y el id del
// corte (para soporte: la alerta control_mismatch de la nube lo nombra).
type CheckpointView struct {
	Result string `json:"result"`
	At     string `json:"at"`
	ID     string `json:"id"`
}

// LicenseDeliveryView es la entrega de la licencia: si la nube ya tiene la vigente y, si la rechazó, su motivo.
type LicenseDeliveryView struct {
	Delivered      bool    `json:"delivered"`
	RejectedReason *string `json:"rejected_reason"`
}

// Status arma el estado. Lo local se lee siempre. Con remote y una vinculación vigente, también GET /status: la respuesta
// guardada si es de esta vinculación y época y no venció (RemoteStatusReuse; un error, remoteErrorReuse), o una
// consulta con su propio plazo (si la nube tarda o falla, se responde lo local con RemoteError). Solo devuelve un error
// si falla lo local o si el contexto termina.
func (service *Service) Status(ctx context.Context, remote bool) (StatusView, error) {
	view := StatusView{State: StateUnavailable}
	// La de la compilación, o la de ADEL_TEST_CLOUD_ADDRESS con test_mode (etapa N3, N3-D14).
	view.DefaultAddress = service.defaultAddressView()
	if !service.Enabled() {
		return view, nil
	}
	view.Available = true
	// Antes de leer lo local: si vincular, desconectar o una época nueva pasan a la mitad, lo que se consulte para esta
	// llamada no se guarda.
	generation := service.remoteGeneration()
	engineState, err := service.engine.State(ctx)
	if err != nil {
		return view, err
	}
	stored, err := service.store.Load(ctx)
	if err != nil {
		return view, err
	}
	view.Linked = engineState.Linked
	view.State = StateNotLinked
	if !engineState.Linked {
		return view, nil
	}
	service.fillLocal(&view, engineState, stored)
	if remote && view.Stopped == nil && view.Identity == nil {
		answer, err := service.remoteStatus(ctx, generation, engineState)
		if err != nil {
			return view, err
		}
		checkedAt := contract.FormatInstant(answer.checkedAt)
		view.RemoteCheckedAt = &checkedAt
		if answer.response == nil {
			problem := *answer.problem
			view.RemoteError = &problem
		} else {
			response := *answer.response
			view.Remote = &response
			// El objeto «cloud» y el aviso de hora, de la respuesta más reciente: esta, si se consultó ahora o es
			// posterior a la última respuesta que recibió el trabajo de envío (un lote, la licencia).
			if answer.fresh || stored.LastContactAt == nil || answer.checkedAt.After(*stored.LastContactAt) {
				view.Clock.Warning = response.Clock.Warning
				if raw, err := json.Marshal(response.Cloud); err == nil {
					view.Cloud = raw
				}
			}
		}
	}
	if view.Clock.Warning {
		message := contract.ClockWarningMessage
		view.Clock.Message = &message
	}
	return view, nil
}

// fillLocal llena lo que sale del motor y del estado propio.
func (service *Service) fillLocal(view *StatusView, engineState EngineState, stored syncState) {
	url := engineState.CloudURL
	view.CloudURL = &url
	view.Link = &LinkView{
		LinkID:      engineState.Link.LinkID,
		BranchName:  engineState.Link.BranchName,
		AccountName: engineState.Link.AccountName,
		LinkedAt:    contract.FormatInstant(engineState.Link.LinkedAt),
	}
	view.LastAcceptedAt = optionalInstant(&engineState.LastAcceptedAt)
	view.LastContactAt = optionalInstant(stored.LastContactAt)
	view.History = HistoryView{
		Started:      engineState.HistoryStarted,
		SentRecords:  engineState.HistorySent,
		TotalRecords: engineState.HistoryTotal,
		Complete:     engineState.HistoryComplete,
		Percent:      historyPercent(engineState),
	}
	view.PendingBatches = PendingView{Live: engineState.PendingLive, History: engineState.PendingHistory}
	if stored.LastErrorCode != "" {
		view.LastError = &ErrorView{Code: stored.LastErrorCode, Message: stored.LastErrorMessage,
			At: optionalInstant(stored.LastErrorAt)}
	}
	view.Clock.Warning = stored.ClockWarning
	if len(stored.Cloud) > 0 {
		view.Cloud = stored.Cloud
	}
	view.QuarantinedRecords = stored.QuarantinedRecords
	if stored.CheckpointResult != "" && stored.CheckpointAt != nil {
		view.Checkpoint = &CheckpointView{Result: stored.CheckpointResult, At: contract.FormatInstant(*stored.CheckpointAt),
			ID: stored.CheckpointID}
	}
	if !engineState.OldestTransactionAt.IsZero() && service.now().Sub(engineState.OldestTransactionAt) > longTransaction {
		view.Delayed = true
		view.DelayedSince = optionalInstant(&engineState.OldestTransactionAt)
	}
	if license, ok := service.license.CloudLicense(); ok {
		view.License.Delivered = license.SHA256 == stored.LicenseDeliveredSHA256
		if license.SHA256 == stored.LicenseRejectedSHA256 && stored.LicenseRejectedReason != "" {
			reason := stored.LicenseRejectedReason
			view.License.RejectedReason = &reason
		}
	}
	view.Stopped = service.stopView(stored)
	if problem := service.license.SigningProblem(); problem != nil {
		view.Identity = identityView(problem)
	}
	now := service.now()
	if stored.PausedUntil != nil && now.Before(*stored.PausedUntil) {
		view.Pause = &PauseView{Reason: stored.PauseReason, Until: contract.FormatInstant(*stored.PausedUntil)}
	}
	switch {
	case view.Stopped != nil:
		view.State = StateStopped
	case view.Identity != nil:
		view.State = StateIdentity
	case view.Pause != nil:
		view.State = StatePaused
	case engineState.PendingLive > 0 || engineState.PendingHistory > 0 || !engineState.HistoryComplete:
		view.State = StateSending
	default:
		view.State = StateUpToDate
	}
}

// stopView es lo que dejó de enviarse, con el texto que pide el contrato (7.2) para cada caso.
func (service *Service) stopView(stored syncState) *StopView {
	switch stored.StoppedCode {
	case client.CodeInstallationNotLinked, client.CodeInstallationUnlinked:
		return &StopView{Scope: scopeAll, Code: stored.StoppedCode, Message: MessageNotLinked}
	case "":
	default:
		return &StopView{Scope: scopeAll, Code: stored.StoppedCode, Message: supportMessage(stored.LastErrorMessage)}
	}
	if stop, found := service.programStopOf(scopeAll); found {
		return &StopView{Scope: scopeAll, Code: stop.Code, Message: fallbackMessage(stop.Message)}
	}
	for _, stream := range []string{contract.StreamLive, contract.StreamHistory} {
		code := stored.LiveStoppedCode
		if stream == contract.StreamHistory {
			code = stored.HistoryStoppedCode
		}
		if code != "" {
			return &StopView{Scope: stream, Code: code, Message: supportMessage(stored.LastErrorMessage)}
		}
		if stop, found := service.programStopOf(stream); found {
			return &StopView{Scope: stream, Code: stop.Code, Message: fallbackMessage(stop.Message)}
		}
	}
	return nil
}

// supportMessage es el texto de un conflicto: el de la nube y «Contacta a soporte.». Los mensajes del contrato para
// sequence_conflict, batch_id_conflict y epoch_superseded ya terminan así (openapi.yaml de contracts/nube/v1): entonces
// no se agrega otra vez (etapa N2; sin contar los espacios finales), para que la pantalla no lo muestre dos veces.
func supportMessage(cloudMessage string) string {
	message := strings.TrimRightFunc(cloudMessage, unicode.IsSpace)
	if message == "" {
		return MessageContactSupport
	}
	if strings.HasSuffix(message, MessageContactSupport) {
		return message
	}
	return message + " " + MessageContactSupport
}

func fallbackMessage(message string) string {
	if message == "" {
		return "El envío a ADEL POS Cloud se detuvo por un error. Contacta a soporte."
	}
	return message
}

// historyPercent es el avance de la carga inicial, entero de 0 a 100.
func historyPercent(state EngineState) int {
	if state.HistoryComplete {
		return 100
	}
	if state.HistoryTotal <= 0 || state.HistorySent <= 0 {
		return 0
	}
	percent := int(state.HistorySent * 100 / state.HistoryTotal)
	if percent > 99 {
		return 99
	}
	return percent
}

// identityView explica la firma negada.
func identityView(problem error) *IdentityView {
	switch {
	case errors.Is(problem, licensing.ErrCopiedInstallation):
		return &IdentityView{Reason: "copied", Message: "Esta instalación se copió de otra computadora: no se envía nada a ADEL POS Cloud hasta crear una identidad nueva para esta computadora."}
	case errors.Is(problem, licensing.ErrMachineUnverified):
		return &IdentityView{Reason: "machine_unverified", Message: "No se pudo comprobar esta computadora: no se envía nada a ADEL POS Cloud. Reinicia el servidor; si sigue igual, comunícate con soporte."}
	}
	return &IdentityView{Reason: "identity_unavailable", Message: "La identidad de esta computadora no está disponible: no se envía nada a ADEL POS Cloud. Comunícate con soporte."}
}

// errorView es un error de una llamada para mostrar.
func errorView(err error) *ErrorView {
	if apiError := client.AsAPIError(err); apiError != nil {
		message := apiError.Message
		if apiError.Code == client.CodeInstallationNotLinked || apiError.Code == client.CodeInstallationUnlinked {
			message = MessageNotLinked
		}
		return &ErrorView{Code: apiError.Code, Message: message}
	}
	var transport *client.TransportError
	if errors.As(err, &transport) {
		if transport.Reason == client.ReasonNotConfigured || transport.Reason == client.ReasonRemoteNotAllowed {
			return &ErrorView{Code: transport.Reason, Message: MessageAddress}
		}
		return &ErrorView{Code: transport.Reason, Message: MessageUnreachable}
	}
	var signature *client.SignatureError
	if errors.As(err, &signature) {
		code, message := signatureProblem(signature.Err)
		return &ErrorView{Code: code, Message: message}
	}
	return &ErrorView{Code: "unexpected", Message: "No se pudo consultar ADEL POS Cloud."}
}

// signatureProblem es el código y el texto de una firma negada (etapa N1, revisión G2-O2), lo mismo que responden las
// rutas cloud/*: «identity» con el texto de identityView si la identidad no puede firmar (instalación copiada, sin
// huella comprobada o sin identidad); «identity_changed» si la identidad cambió entre pedir el desafío y firmar
// (licensing.ErrCloudPairMismatch); y «signature_failed» con cualquier otra negativa (licensing.ErrNotCloudMessage: un
// error del programa). Nunca se presenta como una falla del servidor de licencias ni de la identidad.
func signatureProblem(problem error) (string, string) {
	switch {
	case errors.Is(problem, licensing.ErrCopiedInstallation), errors.Is(problem, licensing.ErrMachineUnverified),
		errors.Is(problem, licensing.ErrIdentityUnavailable):
		return "identity", identityView(problem).Message
	case errors.Is(problem, licensing.ErrCloudPairMismatch):
		return "identity_changed", MessageIdentityChanged
	}
	return "signature_failed", MessageSignatureFailed
}

func optionalInstant(value *time.Time) *string {
	if value == nil || value.IsZero() {
		return nil
	}
	text := contract.FormatInstant(*value)
	return &text
}

// DefaultAddressValue es la dirección de la nube de esta compilación (vacía en la de producción).
func DefaultAddressValue() string {
	return client.DefaultAddress
}
