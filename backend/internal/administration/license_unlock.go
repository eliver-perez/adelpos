package administration

import (
	"context"
	"errors"

	"local/ad-el-pos/server/internal/licensing"
)

// Etapa L2, Fase B: POST license/time-unlock, «Importar archivo de desbloqueo» (archivo .unlock del panel de licencias;
// contrato v1.1.1 §9.3; especificación §2.1; decisiones D-6, D-7, D-14, L2-D4 y L2-D8).
//
//   - Cuerpo: {"unlock": "<texto del archivo>"}. El escritorio no lo ve: Rust lo lee con el diálogo nativo
//     (license_files.rs, license_import_unlock_file) y lo envía aquí.
//   - Solo por la escucha local (la computadora principal), con la sesión de cualquier usuario y sin permiso especial,
//     como «Comprobar la hora con internet»: quien esté en la caja debe poder resolverlo. La puerta la deja pasar en todos
//     los estados y con la hora no confiable (license/* es la fila de la licencia, sin fecha: la fila «Importar un
//     desbloqueo de hora» de la §6).
//   - Se acepta aunque el reloj no esté bloqueado (el contrato lo permite).
//   - Un rechazo del archivo es 400 LICENSE_UNLOCK_INVALID con details.reason (licensing.UnlockReason*, L2-D8); una
//     instalación copiada o sin huella, LICENSE_INSTALLATION_COPIED o IDENTITY_UNAVAILABLE (D-14); si no se pudo guardar,
//     503 LICENSE_STATE_NOT_SAVED. Los textos del escritorio salen del código y del motivo (services/license.ts).
//
// El orden es el de la revisión R2 de la L1 (hallazgo R2-1, igual que la §6.3 de entonces): corre después de confirmar
// la petición (completeDeferred); se comprueba todo sin cambiar nada (licensing.Manager.CheckUnlock); la auditoría
// license.time_unlocked, con lo que trae el archivo y las dos horas confiables, se confirma en su propia transacción
// corta; solo entonces se aplica (AcceptUnlock), que lo vuelve a comprobar todo. Si la auditoría no se confirma, no se
// aplica nada y el archivo sigue sin usar. Si la aplicación falla después, se audita la misma acción con success=false y
// applied=false y se responde con el error: la hora no cambió. Un rechazo se audita como license.time_unlock_rejected
// con su motivo y no gasta nada. Las importaciones van de una en una (timeUnlockMutex), así que la segunda de dos
// importaciones del mismo archivo se audita como rechazo («ya usado») y no como un desbloqueo que no se aplicó.

// timeUnlockRoute es la ruta de esta sección (licenseClockRoute la envía aquí).
const timeUnlockRoute = "license/time-unlock"

// Acciones de la auditoría del desbloqueo de hora.
const (
	timeUnlockedAction        = "license.time_unlocked"
	timeUnlockRejectedAction  = "license.time_unlock_rejected"
	timeUnlockInvalidCode     = "LICENSE_UNLOCK_INVALID"
	timeUnlockLocalOnlyNotice = "El archivo de desbloqueo se importa en la computadora principal."
)

// timeUnlockMessages son los mensajes de un archivo rechazado, por motivo (los mismos que arma el escritorio por el
// código y el motivo; Go los envía para cualquier otro cliente).
var timeUnlockMessages = map[string]string{
	licensing.UnlockReasonAltered: "El archivo de desbloqueo está alterado o dañado y no se aplicó. Pide a soporte que " +
		"te lo envíe otra vez, sin abrirlo ni editarlo.",
	licensing.UnlockReasonUntrustedKey: "El archivo de desbloqueo está firmado con una llave que esta computadora no " +
		"reconoce y no se aplicó. Pide a soporte uno nuevo.",
	licensing.UnlockReasonOtherInstallation: "El archivo de desbloqueo es de otra computadora y no se aplicó. Pide a " +
		"soporte uno para esta computadora.",
	licensing.UnlockReasonOtherLicense: "El archivo de desbloqueo es de otra licencia o de una activación anterior y no " +
		"se aplicó. Pide a soporte uno nuevo para la licencia de esta computadora.",
	licensing.UnlockReasonNotActivated: "Esta computadora no tiene una licencia activada, así que el archivo de " +
		"desbloqueo no se puede aplicar.",
	licensing.UnlockReasonNotYetValid: "Primero corrige la fecha y hora de la computadora y después importa el archivo " +
		"de desbloqueo: la hora de la computadora es anterior a la fecha en que se emitió.",
	licensing.UnlockReasonExpired: "El archivo de desbloqueo venció: vale 24 horas desde que se emitió. Revisa que la " +
		"fecha y hora de la computadora sean correctas; si lo son, pide uno nuevo a soporte.",
	licensing.UnlockReasonUsed: "Este archivo de desbloqueo ya se usó en esta computadora: cada archivo sirve una sola " +
		"vez. Si el sistema sigue detenido, pide uno nuevo a soporte.",
}

// timeUnlockAttempt es un desbloqueo ya autorizado: se comprueba, se audita y se aplica después de confirmar la
// petición (completeTimeUnlock).
type timeUnlockAttempt struct {
	principal Principal
	content   string
}

// timeUnlock autoriza la importación de un archivo de desbloqueo; la comprobación y el desbloqueo los hace
// completeTimeUnlock.
func (service *Service) timeUnlock(request Request, principal Principal) (any, error) {
	if request.Method != "POST" {
		return nil, &Fault{Status: 404, Code: "NOT_FOUND", Message: "Ruta no disponible."}
	}
	// Desde otra terminal no es un problema de permisos: 409 y no un acceso denegado (revisión R2 de la L1, R2-6).
	if !request.Local {
		return nil, &Fault{Status: 409, Code: "LICENSE_LOCAL_ONLY", Message: timeUnlockLocalOnlyNotice}
	}
	if service.License == nil {
		return nil, identityUnavailable()
	}
	var input struct {
		Unlock string `json:"unlock"`
	}
	if err := decodeLicenseBody(request.Body, &input); err != nil {
		return nil, err
	}
	if input.Unlock == "" {
		return nil, invalid("Elige el archivo de desbloqueo que te envió soporte.")
	}
	return &timeUnlockAttempt{principal: principal, content: input.Unlock}, nil
}

// completeTimeUnlock comprueba, audita y aplica el desbloqueo (ver el orden arriba).
func (service *Service) completeTimeUnlock(ctx context.Context, attempt *timeUnlockAttempt) (any, error) {
	service.timeUnlockMutex.Lock()
	defer service.timeUnlockMutex.Unlock()
	manager := service.License
	auditContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), clockAuditTimeout)
	defer cancel()

	checked, err := manager.CheckUnlock(attempt.content)
	if err != nil {
		return nil, service.timeUnlockRejected(auditContext, attempt, checked, err)
	}
	previous := map[string]any{"last_activity_time": nullableTime(checked.PreviousTrustedTime)}
	details := timeUnlockDetails(checked.Unlock)
	details["last_activity_time"] = checked.NewTrustedTime
	details["local_time"] = checked.LocalTime
	location, timezone, err := service.clockAudit(auditContext, attempt.principal, timeUnlockedAction, previous, details, true)
	if err != nil {
		return nil, err
	}
	applied, err := manager.AcceptUnlock(attempt.content)
	if err != nil {
		// Ya auditado y no aplicado: por ejemplo, no se pudo guardar, o algo cambió en medio (otra licencia aceptada).
		// El archivo no se gastó.
		reason := "not_saved"
		var rejected *licensing.UnlockError
		if errors.As(err, &rejected) {
			reason = rejected.Reason
		}
		service.auditNotApplied(ctx, attempt.principal, timeUnlockedAction, previous, details, reason)
		return nil, timeUnlockFault(err)
	}
	// Las terminales se enteran en el momento: se audita license.clock_unblocked y se publica license.changed (el
	// vigilante también lo vería en su siguiente revisión).
	service.notifyLicense(ctx)
	return map[string]any{
		"accepted":                    true,
		"unlock_id":                   applied.Unlock.UnlockID,
		"issued_at":                   applied.Unlock.IssuedAt,
		"previous_last_activity_time": nullableTime(applied.PreviousTrustedTime),
		"last_activity_time":          applied.NewTrustedTime,
		"clock":                       clockDetails(manager.Clock(), manager.Status(), location, timezone),
	}, nil
}

// timeUnlockDetails es lo que trae el archivo, para la auditoría (L2-D4): sin motivo, que no viene en el archivo (se
// consulta en el panel por el unlock_id).
func timeUnlockDetails(unlock licensing.Unlock) map[string]any {
	return map[string]any{
		"unlock_id":     unlock.UnlockID,
		"license_id":    unlock.LicenseID,
		"activation_id": unlock.ActivationID,
		"issued_at":     unlock.IssuedAt,
		"expires_at":    unlock.ExpiresAt,
		"kid":           unlock.Kid,
		"sha256":        unlock.SHA256,
	}
}

// timeUnlockRejected audita un desbloqueo rechazado antes de aplicarse (license.time_unlock_rejected, con el motivo,
// el motivo exacto del verificador, la hora local y lo que trae el archivo si su firma es válida) y devuelve su error.
// Si la auditoría no se puede escribir, el error es ese: no se cambió nada.
func (service *Service) timeUnlockRejected(ctx context.Context, attempt *timeUnlockAttempt, checked licensing.UnlockResult,
	err error) error {
	details := map[string]any{}
	var rejected *licensing.UnlockError
	switch {
	case errors.As(err, &rejected):
		if rejected.Unlock != nil {
			details = timeUnlockDetails(*rejected.Unlock)
		}
		details["reason"] = rejected.Reason
		details["code"] = rejected.Code
	case errors.Is(err, licensing.ErrCopiedInstallation):
		details["reason"] = "installation_copied"
	case errors.Is(err, licensing.ErrMachineUnverified):
		details["reason"] = "machine_unverified"
	default:
		// Sin identidad o sin poder leer el estado o la base: no es un rechazo del archivo.
		return timeUnlockFault(err)
	}
	if !checked.LocalTime.IsZero() {
		details["local_time"] = checked.LocalTime
	}
	if _, _, auditErr := service.clockAudit(ctx, attempt.principal, timeUnlockRejectedAction, nil, details, false); auditErr != nil {
		return auditErr
	}
	return timeUnlockFault(err)
}

// timeUnlockFault es el error público de un desbloqueo que no se aplicó.
func timeUnlockFault(err error) error {
	var rejected *licensing.UnlockError
	if errors.As(err, &rejected) {
		message, known := timeUnlockMessages[rejected.Reason]
		if !known {
			message = timeUnlockMessages[licensing.UnlockReasonAltered]
		}
		return &Fault{Status: 400, Code: timeUnlockInvalidCode, Message: message,
			Details: map[string]any{"reason": rejected.Reason}}
	}
	if errors.Is(err, licensing.ErrCopiedInstallation) {
		return &Fault{Status: 409, Code: "LICENSE_INSTALLATION_COPIED",
			Message: "Esta instalación se copió de otra computadora: el archivo de desbloqueo no se puede aplicar aquí. Crea " +
				"una identidad nueva para esta computadora en la pantalla de la licencia."}
	}
	if fault := supportInstallationFault(err); fault != nil {
		return fault
	}
	return err
}
