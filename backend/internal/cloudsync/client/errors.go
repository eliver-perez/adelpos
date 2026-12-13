package client

// Los errores del cliente (contrato, secciones 7.1 a 7.3; guía 9). Tres clases, y nada más:
//
//   - *APIError: la nube respondió algo distinto de 200. Se decide con Code, nunca con el texto. Una respuesta sin la
//     forma del contrato (un error del servidor web antes de llegar al servicio) se traduce como dice la guía 9: con
//     5xx, «unavailable»; con 413, «payload_too_large»; con cualquier otro estado, «unexpected_response», que no se
//     reintenta. Shaped dice si traía la forma del contrato.
//   - *TransportError: no hubo una respuesta que leer (sin conexión, el plazo, TLS, un destino no permitido) o la
//     respuesta 200 no se pudo leer.
//   - *SignatureError: la firma se negó (licensing.SignCloud): sin identidad, con la instalación copiada o sin la huella
//     comprobada. Es el mismo estado que impide usar la licencia; no se envía nada.

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Códigos de error del contrato (sección 7.2).
const (
	CodeInvalidRequest              = "invalid_request"
	CodeChallengeInvalid            = "challenge_invalid"
	CodeSignatureInvalid            = "signature_invalid"
	CodeInstallationNotLinked       = "installation_not_linked"
	CodeInstallationUnlinked        = "installation_unlinked"
	CodeCloudInactive               = "cloud_inactive"
	CodeAccountSuspended            = "account_suspended"
	CodeNotFound                    = "not_found"
	CodeMethodNotAllowed            = "method_not_allowed"
	CodeSequenceGap                 = "sequence_gap"
	CodeSequenceConflict            = "sequence_conflict"
	CodeBatchIDConflict             = "batch_id_conflict"
	CodeEpochSuperseded             = "epoch_superseded"
	CodeInstallationLinkedElsewhere = "installation_linked_elsewhere"
	CodeRelinkTooSoon               = "relink_too_soon"
	CodePayloadTooLarge             = "payload_too_large"
	CodeUnsupportedMediaType        = "unsupported_media_type"
	CodeInvalidBatch                = "invalid_batch"
	CodeLicenseRejected             = "license_rejected"
	CodeLinkCodeInvalid             = "link_code_invalid"
	CodeLicenseInvalid              = "license_invalid"
	CodeLicenseNotAssigned          = "license_not_assigned"
	CodeRateLimited                 = "rate_limited"
	CodeInternalError               = "internal_error"
	CodeUnavailable                 = "unavailable"
	// Solo los responde la conexión automática (versión 1.1.0, secciones 5 bis.5 y 7.2), con «details» vacío.
	CodeBranchNotReady             = "branch_not_ready"
	CodeAutoLinkDisabled           = "auto_link_disabled"
	CodeReplacementPendingApproval = "replacement_pending_approval"
	// CodeBranchMismatch solo lo responde la vinculación automática que mandó expected_branch_id (versión 1.1.1,
	// comprobación 6 bis de 5 bis.5): la sucursal de la licencia ya no es la de la consulta. No escribe nada.
	CodeBranchMismatch = "branch_mismatch"
)

// CodeUnexpectedResponse es el código propio de una respuesta sin la forma del contrato que no es 5xx ni 413: se
// registra y no se reintenta (guía 9).
const CodeUnexpectedResponse = "unexpected_response"

// Motivos de un TransportError.
const (
	ReasonNotConfigured    = "not_configured"     // sin dirección o con una dirección inválida
	ReasonRemoteNotAllowed = "remote_not_allowed" // test_mode sin ADEL_CLOUD_ALLOW_REMOTE=1 y un destino que no es de loopback
	ReasonNetwork          = "network"            // sin conexión, DNS o conexión cortada
	ReasonTLS              = "tls"                // el certificado no se pudo verificar
	ReasonTimeout          = "timeout"            // se agotó el plazo
	ReasonInvalidResponse  = "invalid_response"   // un 200 que no es la respuesta del contrato
)

// Textos propios para una respuesta sin la forma del contrato (la nube no envió «message»). Son los mismos que la nube
// usa para esos códigos (contrato 7.2), salvo el de «unexpected_response», que la nube no tiene.
const (
	messageUnavailable     = "ADEL POS Cloud no está disponible en este momento. Tus datos están a salvo en el restaurante y se enviarán más tarde."
	messagePayloadTooLarge = "El envío a ADEL POS Cloud es demasiado grande. Se dividirá y se enviará de nuevo."
	messageUnexpected      = "ADEL POS Cloud respondió algo inesperado. Revisa la dirección en Configuración o contacta a soporte."
)

// APIError es una respuesta de la nube distinta de 200.
type APIError struct {
	// HTTPStatus es el estado HTTP de la respuesta.
	HTTPStatus int
	// Code es error.code (o el que corresponde a una respuesta sin la forma del contrato).
	Code string
	// Message es error.message: ya viene en español para mostrarse tal cual (contrato 7.1).
	Message string
	// Retryable es error.retryable.
	Retryable bool
	// Details es error.details (un objeto, quizá vacío).
	Details map[string]json.RawMessage
	// RetryAfter es el encabezado Retry-After (o details.retry_after si el encabezado no vino), o cero.
	RetryAfter time.Duration
	// Shaped indica que la respuesta tenía la forma del contrato.
	Shaped bool
	// Local indica que el error no vino de la nube: el cliente no envió el lote porque ya pasaba de los límites del
	// contrato (se trata como payload_too_large).
	Local bool
}

// Error implementa la interfaz error (sin el texto de la nube, para la bitácora).
func (apiError *APIError) Error() string {
	return fmt.Sprintf("ADEL POS Cloud respondió %d %s", apiError.HTTPStatus, apiError.Code)
}

// DetailString es details.<name> como texto (falso si no viene o no es texto).
func (apiError *APIError) DetailString(name string) (string, bool) {
	raw, found := apiError.Details[name]
	if !found {
		return "", false
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false
	}
	return value, true
}

// DetailInt es details.<name> como entero (falso si no viene o no es un entero).
func (apiError *APIError) DetailInt(name string) (int64, bool) {
	raw, found := apiError.Details[name]
	if !found {
		return 0, false
	}
	value, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

// TransportError es una falla sin una respuesta de la nube que leer.
type TransportError struct {
	Reason string
}

// Error implementa la interfaz error.
func (transport *TransportError) Error() string {
	return "no se pudo hablar con ADEL POS Cloud: " + transport.Reason
}

// SignatureError es la firma negada por el gestor de la licencia (licensing.SignCloud o CloudIdentity).
type SignatureError struct {
	Err error
}

// Error implementa la interfaz error.
func (signature *SignatureError) Error() string {
	return "la firma para ADEL POS Cloud se negó: " + signature.Err.Error()
}

// Unwrap da el error del gestor (licensing.ErrCopiedInstallation, ErrMachineUnverified, ErrIdentityUnavailable…).
func (signature *SignatureError) Unwrap() error {
	return signature.Err
}

// UnexpectedResponse es un 200 que no se pudo leer, presentado como lo que es: la nube contestó algo que esta versión
// no entiende (unexpected_response, que no se reintenta; guía 9). Lo usa la consulta de la conexión automática (etapa
// N3, revisión R-4) para reutilizarlo como una respuesta en lugar de tratarlo como «sin conexión».
func UnexpectedResponse() *APIError {
	return &APIError{HTTPStatus: 200, Code: CodeUnexpectedResponse, Message: messageUnexpected,
		Details: map[string]json.RawMessage{}}
}

// AsAPIError es el *APIError de err, o nil.
func AsAPIError(err error) *APIError {
	var apiError *APIError
	if errors.As(err, &apiError) {
		return apiError
	}
	return nil
}

// parseAPIError lee una respuesta distinta de 200. Sin la forma del contrato, la traduce como dice la guía 9.
func parseAPIError(status int, retryAfterHeader string, payload []byte) *APIError {
	var envelope struct {
		Error *struct {
			Code      string                     `json:"code"`
			Message   string                     `json:"message"`
			Retryable *bool                      `json:"retryable"`
			Details   map[string]json.RawMessage `json:"details"`
		} `json:"error"`
	}
	apiError := &APIError{HTTPStatus: status, Details: map[string]json.RawMessage{}}
	shaped := json.Unmarshal(payload, &envelope) == nil && envelope.Error != nil && envelope.Error.Code != "" &&
		envelope.Error.Retryable != nil
	if shaped {
		apiError.Code = envelope.Error.Code
		apiError.Message = envelope.Error.Message
		apiError.Retryable = *envelope.Error.Retryable
		if envelope.Error.Details != nil {
			apiError.Details = envelope.Error.Details
		}
		apiError.Shaped = true
	} else {
		switch {
		case status >= 500:
			apiError.Code, apiError.Message, apiError.Retryable = CodeUnavailable, messageUnavailable, true
		case status == 413:
			apiError.Code, apiError.Message = CodePayloadTooLarge, messagePayloadTooLarge
		default:
			apiError.Code, apiError.Message = CodeUnexpectedResponse, messageUnexpected
		}
	}
	apiError.RetryAfter = parseRetryAfter(retryAfterHeader)
	if apiError.RetryAfter == 0 {
		if seconds, ok := apiError.DetailInt("retry_after"); ok && seconds > 0 {
			apiError.RetryAfter = time.Duration(seconds) * time.Second
		}
	}
	return apiError
}

// parseRetryAfter lee Retry-After en segundos (la forma del contrato). Cero si falta o no se entiende.
func parseRetryAfter(value string) time.Duration {
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}
