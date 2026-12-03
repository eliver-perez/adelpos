package administration

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/licensing"
)

// Rutas de la protección de la hora («hora no confiable»), desde la etapa L2 (contrato de licencias v1.1.1, §5.6, §8.1
// y §9.3; decisiones L2-D1, D-9 y D-14):
//
//   - POST license/time-check: «Comprobar la hora con internet» (este archivo). Desde la Fase C solo compara y avisa:
//     lee el `server_time` de un desafío y responde si el reloj coincide (± 10 min) o 409 LICENSE_TIME_MISMATCH con la
//     hora del servidor; si coincide y el sistema sigue detenido, unlock_required. Nunca cambia la última hora
//     confiable. Hasta la L1 (§6.3, L1-D5 y L1-D53) también la bajaba; eso se quitó.
//   - POST license/time-unlock: «Importar archivo de desbloqueo», el .unlock del panel de licencias (license_unlock.go,
//     Fase B). Es la única forma de bajar la última hora confiable que queda.
//
// El desbloqueo de soporte de la L1 (§6.4, L1-D19: POST license/support-request y POST license/support-unlock, con
// su código de solicitud y la respuesta firmada con la llave de soporte) se retiró en la Fase R (especificación §2.2).
// Esas rutas ya no existen y responden 404, como cualquier ruta license/* desconocida (routes.go).
//
// Son de la pantalla «Sistema detenido por la fecha y hora de la computadora» (y de Configuración › Licencia), que se
// muestran en la computadora principal: solo se aceptan por la escucha local (request.Local) y con una sesión de
// cualquier usuario, sin permiso especial, porque quien esté en la caja debe poder resolverlo. La puerta las deja pasar
// en todos los estados y con la hora no confiable (RowLicense). Las demás rutas license/* (activar, transferir,
// consultar…) son de license.go.
//
// Revisión R2 de la L1, hallazgo R2-1: lo que baja la hora corre después de confirmar la petición (completeDeferred) y
// en este orden: se comprueba todo sin cambiar nada; la auditoría con los dos valores se confirma en su propia
// transacción corta; solo entonces se baja la hora, en sus dos copias (R2-3). Desde la L2 eso solo lo hace el .unlock (el detalle,
// en license_unlock.go). La comprobación con internet ya no baja nada: solo se audita (license.clock_internet_check).

// LicenseServerClock entrega la hora del servidor de licencias para la §6.3 (etapa L2, Fase C; D-9): el `server_time` de
// un desafío que no se usa (`refresh` con activación, `activate` sin ella) o, de un servidor de licencias 1.0 sin él, su
// `expires_at` menos 300 s. Es solo orientativa (contrato 1.1, §8.1): sirve para avisar, nunca para cambiar la última
// hora confiable. Lo implementa el cliente en línea (licensing.Client.ServerTime). Un error que ya es un *Fault se
// publica tal cual; cualquier otro se informa como LICENSE_SERVER_UNAVAILABLE.
type LicenseServerClock interface {
	ServerTime(ctx context.Context) (time.Time, error)
}

// timeCheckTimeout limita la consulta al servidor de licencias: el cliente pide el desafío, con sus reintentos, dentro
// del plazo de las rutas de la licencia (licenseTimeout).
const timeCheckTimeout = 60 * time.Second

// clockAuditTimeout limita cada transacción corta de la auditoría de estas rutas.
const clockAuditTimeout = 10 * time.Second

// Acciones de la auditoría de estas rutas. Hasta la etapa L1, la §6.3 también escribía license.clock_corrected cuando
// bajaba la hora; desde la L2 ya no la baja (D-9) y esa acción solo queda en las auditorías anteriores. Las del
// desbloqueo de soporte retirado (license.support_*) también se quedan en el historial y en sus nombres del escritorio
// (auditActions.ts), pero ya no se escriben.
const (
	timeCheckAction = "license.clock_internet_check"
)

// licenseClockRoute indica si la ruta es de este archivo o del desbloqueo de hora (license_unlock.go, etapa L2, Fase B).
func licenseClockRoute(route string) bool {
	return route == "license/time-check" || route == timeUnlockRoute
}

func (service *Service) licenseClockRoutes(ctx context.Context, tx pgx.Tx, request Request, principal Principal, route string) (any, error) {
	// Etapa L2, Fase B: «Importar archivo de desbloqueo» (license_unlock.go), con sus propias comprobaciones.
	if route == timeUnlockRoute {
		return service.timeUnlock(request, principal)
	}
	if request.Method != "POST" {
		return nil, &Fault{Status: 404, Code: "NOT_FOUND", Message: "Ruta no disponible."}
	}
	// Revisión R2, hallazgo R2-6: desde otra terminal no es un problema de permisos, así que es un 409, como los rechazos
	// de la puerta: un 403 dentro de runProtected quedaría en la auditoría como un acceso denegado.
	if !request.Local {
		return nil, &Fault{Status: 409, Code: "LICENSE_LOCAL_ONLY",
			Message: "Esto se hace en la computadora principal, en la pantalla de la fecha y hora."}
	}
	if service.License == nil {
		return nil, identityUnavailable()
	}
	return service.checkTimeWithInternet(ctx, tx, request, principal)
}

func identityUnavailable() error {
	return &Fault{Status: 503, Code: "IDENTITY_UNAVAILABLE",
		Message: "La identidad de este servidor no está disponible. Reinicia el servidor; si sigue igual, comunícate con soporte."}
}

func stateNotSaved() error {
	return &Fault{Status: 503, Code: "LICENSE_STATE_NOT_SAVED",
		Message: "No se pudo guardar el cambio en esta computadora. Inténtalo de nuevo; si sigue igual, comunícate con soporte."}
}

// supportInstallationFault es el error de una instalación que no puede aceptar un desbloqueo de la hora (revisión R2,
// hallazgo R2-5), o nil si el error es otro. Una carpeta de datos copiada de otra computadora tiene la misma identidad
// que la original: primero se crea una identidad nueva, como para activar. Etapa L2: era del desbloqueo de soporte
// retirado (Fase R) y se conserva para el archivo .unlock (Fase B, decisión D-14).
func supportInstallationFault(err error) *Fault {
	switch {
	case errors.Is(err, licensing.ErrIdentityUnavailable):
		return identityUnavailable().(*Fault)
	case errors.Is(err, licensing.ErrCopiedInstallation):
		return &Fault{Status: 409, Code: "LICENSE_INSTALLATION_COPIED",
			Message: "Esta instalación se copió de otra computadora. Crea una identidad nueva para esta computadora en la " +
				"pantalla de la licencia."}
	case errors.Is(err, licensing.ErrMachineUnverified):
		return &Fault{Status: 503, Code: "IDENTITY_UNAVAILABLE",
			Message: "No se pudo comprobar esta computadora. Reinicia el servidor; si sigue igual, comunícate con soporte.",
			Details: map[string]string{"reason": "machine_unverified"}}
	case errors.Is(err, licensing.ErrStateNotSaved):
		return stateNotSaved().(*Fault)
	}
	return nil
}

// clockAudit escribe una auditoría de estas rutas en su propia transacción corta y la confirma. Devuelve la zona horaria
// del restaurante, para la respuesta.
func (service *Service) clockAudit(ctx context.Context, principal Principal, action string, before, after any,
	success bool) (*time.Location, string, error) {
	tx, err := service.Pool.Begin(ctx)
	if err != nil {
		return time.UTC, "UTC", err
	}
	defer tx.Rollback(context.Background())
	location, timezone, err := restaurantLocation(ctx, tx)
	if err != nil {
		return time.UTC, "UTC", err
	}
	if err := audit(ctx, tx, principal, action, "license", nil, before, after, success); err != nil {
		return time.UTC, "UTC", err
	}
	if err := tx.Commit(ctx); err != nil {
		return time.UTC, "UTC", err
	}
	return location, timezone, nil
}

// auditNotApplied registra que una baja de la hora ya auditada no se aplicó (R2-1): la misma acción, con success=false,
// applied=false y el motivo. Corre con su propio plazo, aunque el de la petición ya se haya agotado; si tampoco se puede
// escribir, solo queda en la bitácora.
func (service *Service) auditNotApplied(ctx context.Context, principal Principal, action string, before any,
	after map[string]any, reason string) {
	details := make(map[string]any, len(after)+2)
	for key, value := range after {
		details[key] = value
	}
	details["applied"] = false
	details["reason"] = reason
	auditContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), clockAuditTimeout)
	defer cancel()
	if _, _, err := service.clockAudit(auditContext, principal, action, before, details, false); err != nil && service.Logger != nil {
		service.Logger.Error("license_clock_not_applied_unaudited", "action", action, "reason", err.Error())
	}
}

// decodeOptional lee un cuerpo JSON que puede venir vacío.
func decodeOptional(body []byte, destination any) error {
	if strings.TrimSpace(string(body)) == "" {
		return nil
	}
	return decode(body, destination)
}

// timeCheck es «Comprobar la hora con internet» ya autorizada: la consulta al servidor de licencias corre después de
// confirmar la autenticación (completeDeferred), fuera de la transacción, como las operaciones en línea de la Fase B: la
// red nunca retiene una conexión de la base ni un lock.
type timeCheck struct {
	principal Principal
}

// checkTimeWithInternet autoriza «Comprobar la hora con internet» (§6.3, L1-D5); la comprobación la hace
// completeTimeCheck.
func (service *Service) checkTimeWithInternet(ctx context.Context, tx pgx.Tx, request Request, principal Principal) (any, error) {
	var input struct{}
	if err := decodeOptional(request.Body, &input); err != nil {
		return nil, err
	}
	if service.LicenseServerClock == nil {
		return nil, &Fault{Status: 503, Code: "LICENSE_SERVER_UNAVAILABLE",
			Message: "No se pudo comprobar la hora con internet. Revisa la conexión a internet e inténtalo de nuevo."}
	}
	return &timeCheck{principal: principal}, nil
}

// completeTimeCheck compara la hora del servidor de licencias con el reloj de la computadora principal y solo avisa
// (etapa L2, Fase C; D-9 y L2-D1): nunca cambia la última hora confiable, ni hacia atrás ni hacia adelante. Esa hora no
// va firmada (contrato 1.1, §8.1) y la §5.6 solo permite bajar la última hora confiable con el desbloqueo.
//
//   - Si no coinciden (± ClockMargin), se rechaza con LICENSE_TIME_MISMATCH y la hora del servidor, para corregir el
//     reloj a esa hora.
//   - Si coinciden, el reloj está bien. Si aun así sigue «Hora no confiable», la última hora confiable quedó en el
//     futuro (por ejemplo, la computadora tuvo la fecha adelantada y registró algo): la respuesta lo dice con
//     unlock_required, porque solo un archivo de desbloqueo la corrige. Si no, ya no hay nada que hacer.
//
// La respuesta conserva los campos de la L1 por compatibilidad (replaced siempre es false). Cada comprobación queda en
// la auditoría (license.clock_internet_check, con success solo si coincide), en una transacción corta aparte, después
// de la consulta: la red nunca retiene una conexión de la base. Una instalación que ya bajó su hora con la L1 conserva
// lo que tiene: aquí no se escribe nada de la hora.
func (service *Service) completeTimeCheck(ctx context.Context, check *timeCheck) (any, error) {
	serverContext, cancel := context.WithTimeout(ctx, timeCheckTimeout)
	serverTime, err := service.LicenseServerClock.ServerTime(serverContext)
	cancel()
	if err != nil {
		var fault *Fault
		if errors.As(err, &fault) {
			return nil, fault
		}
		return nil, &Fault{Status: 503, Code: "LICENSE_SERVER_UNAVAILABLE",
			Message: "No se pudo comprobar la hora con internet. Revisa la conexión a internet e inténtalo de nuevo."}
	}
	serverTime = serverTime.UTC()
	manager := service.License
	// El server_time no va firmado (solo lo protege el TLS). Como piso, nunca puede ser anterior a la emisión de la
	// licencia vigente, que sí está firmada por el mismo servidor: una hora así no se usa ni para avisar.
	if status := manager.Status(); status.HasLicense() && serverTime.Before(status.IssuedAt.Add(-licensing.ClockMargin)) {
		return nil, &Fault{Status: 502, Code: "LICENSE_RESPONSE_INVALID",
			Message: "La hora que respondió el servidor de licencias no es válida. Inténtalo más tarde o comunícate con soporte."}
	}
	clock := manager.Clock()
	matches := licensing.ServerTimeMatches(clock.LocalTime, serverTime)
	unlockRequired := matches && clock.Blocked
	auditContext, cancelAudit := context.WithTimeout(context.WithoutCancel(ctx), clockAuditTimeout)
	defer cancelAudit()
	tx, err := service.Pool.Begin(auditContext)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	location, timezone, err := restaurantLocation(auditContext, tx)
	if err != nil {
		return nil, err
	}
	details := map[string]any{
		"local_time":         clock.LocalTime,
		"server_time":        serverTime,
		"last_activity_time": nullableTime(clock.LastActivity),
		"margin_minutes":     int(licensing.ClockMargin / time.Minute),
		"matches":            matches,
		"blocked":            clock.Blocked,
		"unlock_required":    unlockRequired,
	}
	if err := audit(auditContext, tx, check.principal, timeCheckAction, "license", nil, nil, details, matches); err != nil {
		return nil, err
	}
	if err := tx.Commit(auditContext); err != nil {
		return nil, err
	}
	if !matches {
		difference := clock.LocalTime.Sub(serverTime)
		return nil, &Fault{Status: 409, Code: "LICENSE_TIME_MISMATCH",
			Message: "La fecha y hora de esta computadora no coinciden con la de internet. Corrígela a " +
				licensing.ScreenTime(serverTime, location) + " y vuelve a comprobar.",
			Details: map[string]any{
				"server_time":        serverTime,
				"local_time":         clock.LocalTime,
				"server_time_text":   licensing.ScreenTime(serverTime, location),
				"local_time_text":    licensing.ScreenTime(clock.LocalTime, location),
				"difference_minutes": int(difference / time.Minute),
				"timezone":           timezone,
			}}
	}
	// Si el reloj se acaba de corregir, las terminales se enteran en el momento (el vigilante también lo vería en su
	// siguiente revisión).
	service.notifyLicense(ctx)
	return map[string]any{
		"matches":                     true,
		"replaced":                    false,
		"unlock_required":             unlockRequired,
		"server_time":                 serverTime,
		"server_time_text":            licensing.ScreenTime(serverTime, location),
		"previous_last_activity_time": nullableTime(clock.LastActivity),
		"clock":                       clockDetails(clock, manager.Status(), location, timezone),
	}, nil
}

// licenseClientClock adapta el cliente del servidor de licencias (licensing.Client.ServerTime: solo un desafío, D-9) a
// LicenseServerClock, con los códigos de error de las rutas de la licencia (licenseFault).
type licenseClientClock struct {
	client *licensing.Client
}

// LicenseClientClock es la hora del servidor de licencias para la §6.3, a partir del cliente de la Fase B (serveHTTP).
func LicenseClientClock(client *licensing.Client) LicenseServerClock {
	return licenseClientClock{client: client}
}

func (clock licenseClientClock) ServerTime(ctx context.Context) (time.Time, error) {
	if clock.client == nil {
		return time.Time{}, licenseFault(&licensing.TransportError{Reason: licensing.ReasonNotConfigured})
	}
	value, err := clock.client.ServerTime(ctx)
	if err != nil {
		return time.Time{}, licenseFault(err)
	}
	return value.Time, nil
}

// licenseNotice es una respuesta de una ruta de la licencia que cambió el estado dentro de la transacción (importar un
// .lic, la identidad nueva): después de confirmarla, completeDeferred avisa a las terminales (notifyLicense) y entrega
// la respuesta.
type licenseNotice struct {
	result any
}

// notifyLicense revisa la licencia y la hora en el momento y publica license.changed si algo cambió (CheckLicense), en
// su propia transacción. Se llama siempre fuera de la transacción de una petición. Un fallo solo queda en la bitácora:
// el vigilante lo vuelve a intentar en su siguiente revisión.
func (service *Service) notifyLicense(ctx context.Context) {
	if err := service.CheckLicense(context.WithoutCancel(ctx)); err != nil && service.Logger != nil {
		service.Logger.Warn("license_notice_failed", "reason", err.Error())
	}
}

func nullableTime(instant time.Time) *time.Time {
	if instant.IsZero() {
		return nil
	}
	return &instant
}
