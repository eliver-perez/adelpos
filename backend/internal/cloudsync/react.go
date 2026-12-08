package cloudsync

// Cómo reacciona el trabajo a cada respuesta que no es 200 (contrato 7.2; guía 9). **Ningún error borra un lote**: en
// el peor caso el envío se pausa o se detiene, y los lotes esperan en la cola.
//
//	Qué hace                                   Códigos
//	Espera lo que diga Retry-After             rate_limited
//	Espera creciente (30 s → 30 min)           internal_error, unavailable (y 5xx sin la forma del contrato), sin
//	                                           conexión, plazo agotado, TLS, una respuesta 200 ilegible, y
//	                                           challenge_invalid después de su reintento
//	Pausa de una hora                          cloud_inactive (la licencia nueva se entrega en cuanto llega),
//	                                           account_suspended
//	Corrige y sigue                            sequence_gap (la cola siempre manda primero el lote pendiente más
//	                                           antiguo, así que si la nube espera uno anterior ya no se tiene:
//	                                           época nueva), payload_too_large (dividir el lote)
//	Detiene ese flujo («Contacta a soporte»)   sequence_conflict, batch_id_conflict (hasta una época nueva)
//	Deja de enviar                             epoch_superseded («Contacta a soporte»), installation_not_linked,
//	                                           installation_unlinked («Esta sucursal ya no está conectada»)
//	Error del programa: no reintenta           invalid_request, invalid_batch (ese flujo), unsupported_media_type,
//	                                           method_not_allowed, not_found, signature_invalid y una respuesta sin
//	                                           la forma del contrato que no es 5xx ni 413 (en este proceso; al
//	                                           reiniciar se intenta otra vez)
//	Un código desconocido                      con retryable, espera creciente; sin él, como error del programa
//	Firma negada                               pausa, y el estado lo dice (instalación copiada o sin huella en
//	                                           «identity»; la identidad que cambió a media operación o un error del
//	                                           programa en «last_error»: identity_changed, signature_failed)

import (
	"context"
	"errors"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
)

// scopeAll es la parada del programa de todo el envío (las otras son «live» y «history»).
const scopeAll = "all"

// Textos propios para el estado (los de la nube vienen en su «message»).
const (
	// MessageNotLinked es lo que muestra el punto de venta con installation_not_linked o installation_unlinked
	// (contrato 7.2).
	MessageNotLinked = "Esta sucursal ya no está conectada a ADEL POS Cloud."
	// MessageContactSupport acompaña a sequence_conflict, batch_id_conflict y epoch_superseded (contrato 7.2).
	MessageContactSupport = "Contacta a soporte."
	// MessageUnreachable es el de una falla de red, de plazo o de TLS (no hay respuesta de la nube).
	MessageUnreachable = "No se pudo conectar con ADEL POS Cloud. Tus datos están a salvo en el restaurante y se enviarán más tarde."
	// MessageAddress es el de una dirección inválida o no permitida.
	MessageAddress = "La dirección de ADEL POS Cloud no es válida. Revísala en Configuración."
	// MessageIdentityChanged es el de una firma negada porque la identidad cambió a media operación
	// (licensing.ErrCloudPairMismatch).
	MessageIdentityChanged = "La identidad de esta computadora cambió durante la operación con ADEL POS Cloud. No se envió nada; se intentará de nuevo."
	// MessageSignatureFailed es el de cualquier otra firma negada que no es de la identidad: un error del programa.
	MessageSignatureFailed = "No se pudo firmar la petición para ADEL POS Cloud por un error del programa. No se envió nada; comunícate con soporte."
)

// outcome es lo que un error deja hacer al ciclo: resume, seguir enviando (se dividió el lote o empezó una época
// nueva); si no, terminar el ciclo con la espera wait.
type outcome struct {
	wait   time.Duration
	resume bool
}

// react aplica la tabla de arriba. batch es el lote enviado (nil en GET /status y PUT /license).
func (service *Service) react(ctx context.Context, run *cycleRun, err error, batch *Batch) outcome {
	interval := service.options.Interval
	var signature *client.SignatureError
	if errors.As(err, &signature) {
		service.identityProblem = signature.Err
		service.logger.Warn("cloud_sync_signature_refused", "reason", signature.Err.Error())
		// La identidad que no puede firmar ya la dice el estado en «identity». Cualquier otra negativa (la identidad
		// cambió a media operación o un error del programa) queda como el último error, con su propio código (G2-O2).
		if code, message := signatureProblem(signature.Err); code != "identity" {
			service.noteError(run, code, message)
		}
		return outcome{wait: interval}
	}
	var transport *client.TransportError
	if errors.As(err, &transport) {
		if transport.Reason == client.ReasonNotConfigured || transport.Reason == client.ReasonRemoteNotAllowed {
			service.logger.Error("cloud_sync_address_invalid", "reason", transport.Reason)
			service.setProgramStop(scopeAll, transport.Reason, MessageAddress)
			service.noteError(run, transport.Reason, MessageAddress)
			return outcome{wait: interval}
		}
		message := MessageUnreachable
		if transport.Reason == client.ReasonInvalidResponse {
			message = "ADEL POS Cloud respondió algo inesperado. Se intentará de nuevo."
		}
		return service.backoff(run, transport.Reason, message, 0)
	}
	apiError := client.AsAPIError(err)
	if apiError == nil {
		// Un error local antes de enviar (por ejemplo, al armar el mensaje): un error del programa.
		service.logger.Error("cloud_sync_failed", "reason", err.Error())
		return outcome{wait: interval}
	}
	code, message := apiError.Code, apiError.Message
	switch code {
	case client.CodeRateLimited:
		wait := apiError.RetryAfter
		if wait <= 0 {
			wait = defaultRetryAfter
		}
		service.pause(run, code, message, wait)
		return outcome{wait: wait}
	case client.CodeInternalError, client.CodeUnavailable, client.CodeChallengeInvalid:
		return service.backoff(run, code, message, apiError.RetryAfter)
	case client.CodeCloudInactive, client.CodeAccountSuspended:
		service.logger.Warn("cloud_sync_paused", "code", code)
		service.pause(run, code, message, hourlyPause)
		return outcome{wait: capWait(hourlyPause, interval)}
	case client.CodeSequenceGap:
		return service.sequenceGap(ctx, run, apiError, batch)
	case client.CodeSequenceConflict, client.CodeBatchIDConflict:
		if batch == nil {
			return service.programError(run, apiError, nil)
		}
		service.logger.Error("cloud_sync_stream_stopped", "code", code, "stream", batch.Stream, "sequence", batch.Sequence)
		if batch.Stream == "history" {
			run.state.HistoryStoppedCode = code
		} else {
			run.state.LiveStoppedCode = code
		}
		run.state.StoppedEpoch = batch.Epoch
		service.noteError(run, code, message)
		// El otro flujo sigue (contrato 8.4: se detiene ese flujo).
		return outcome{resume: true}
	case client.CodeEpochSuperseded, client.CodeInstallationNotLinked, client.CodeInstallationUnlinked:
		reason, _ := apiError.DetailString("reason")
		service.logger.Error("cloud_sync_stopped", "code", code, "reason", reason)
		run.state.StoppedCode = code
		if code != client.CodeEpochSuperseded {
			// La vinculación se cerró en la nube: el archivo de fuera de la base ya no sirve para recuperarla.
			if err := removeLinkFile(service.options.LinkFile); err != nil {
				service.logger.Warn("cloud_link_file_not_removed", "reason", err.Error())
			}
		}
		service.noteError(run, code, message)
		return outcome{wait: interval}
	case client.CodePayloadTooLarge:
		if batch == nil {
			return service.programError(run, apiError, nil)
		}
		service.logger.Warn("cloud_batch_split", "stream", batch.Stream, "sequence", batch.Sequence, "records", batch.RecordCount,
			"local", apiError.Local)
		if batch.RecordCount < 2 {
			// Un lote de un solo registro no se puede dividir: un error del programa en ese flujo.
			return service.programError(run, apiError, batch)
		}
		if err := service.engine.Split(ctx, batch); err != nil {
			service.logger.Error("cloud_batch_split_failed", "reason", err.Error())
			return service.backoff(run, code, message, 0)
		}
		return outcome{resume: true}
	case client.CodeInvalidBatch:
		return service.programError(run, apiError, batch)
	case client.CodeInvalidRequest, client.CodeUnsupportedMediaType, client.CodeMethodNotAllowed, client.CodeNotFound,
		client.CodeSignatureInvalid, client.CodeUnexpectedResponse:
		return service.programError(run, apiError, nil)
	}
	// Un código de una versión 1.x posterior (contrato 17.1): según su retryable.
	if apiError.Retryable {
		return service.backoff(run, code, message, apiError.RetryAfter)
	}
	return service.programError(run, apiError, batch)
}

// sequenceGap: la nube espera una secuencia anterior a la del lote. La cola siempre envía primero el pendiente más
// antiguo de su flujo, así que ese lote ya no está: la salida segura es una época nueva (contrato 8.4 y 11.2; guía 6).
func (service *Service) sequenceGap(ctx context.Context, run *cycleRun, apiError *client.APIError, batch *Batch) outcome {
	if batch == nil {
		return service.programError(run, apiError, nil)
	}
	expected, _ := apiError.DetailInt("expected_sequence")
	service.logger.Warn("cloud_sequence_gap", "stream", batch.Stream, "sequence", batch.Sequence, "expected", expected)
	if expected >= batch.Sequence {
		// No debería pasar: la nube espera uno posterior al que se envió. No se arriesga nada: error del programa.
		return service.programError(run, apiError, batch)
	}
	if err := service.engine.NewEpoch(ctx, "sequence_gap"); err != nil {
		service.logger.Error("cloud_new_epoch_failed", "reason", err.Error())
		return service.backoff(run, apiError.Code, apiError.Message, 0)
	}
	service.resetForNewEpoch(run)
	service.noteError(run, apiError.Code, apiError.Message)
	return outcome{resume: true}
}

// programError detiene, en este proceso, ese flujo (con un lote) o todo el envío, y lo registra: es un error del
// programa que hay que corregir (guía 9). Al reiniciar el servidor se intenta otra vez.
func (service *Service) programError(run *cycleRun, apiError *client.APIError, batch *Batch) outcome {
	scope := scopeAll
	if batch != nil {
		scope = batch.Stream
	}
	field, _ := apiError.DetailString("field")
	service.logger.Error("cloud_sync_program_error", "code", apiError.Code, "http_status", apiError.HTTPStatus,
		"scope", scope, "field", field)
	service.setProgramStop(scope, apiError.Code, apiError.Message)
	if batch != nil {
		service.noteProgramEpoch(batch.Epoch)
	}
	service.noteError(run, apiError.Code, apiError.Message)
	if batch != nil {
		return outcome{resume: true}
	}
	return outcome{wait: service.options.Interval}
}

// backoff es la espera creciente: 30 s, 1 min, 2 min… hasta 30 min, o Retry-After si es mayor (se respeta siempre).
func (service *Service) backoff(run *cycleRun, code, message string, retryAfter time.Duration) outcome {
	wait := backoffWait(run.state.RetryAttempts)
	if retryAfter > wait {
		wait = retryAfter
	}
	run.state.RetryAttempts++
	service.pause(run, code, message, wait)
	return outcome{wait: wait}
}

// backoffWait es la espera de la falla número attempts+1.
func backoffWait(attempts int) time.Duration {
	wait := backoffFirst
	for range attempts {
		wait *= 2
		if wait >= backoffMax {
			return backoffMax
		}
	}
	return wait
}

// pause anota la espera, su motivo y el error.
func (service *Service) pause(run *cycleRun, reason, message string, wait time.Duration) {
	until := service.now().Add(wait)
	run.state.PausedUntil = &until
	run.state.PauseReason = reason
	service.noteError(run, reason, message)
}
