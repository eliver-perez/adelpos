package administration

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync"
	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/licensing"
)

// Rutas de «Reportes en línea» (ADEL POS Cloud) de la etapa N1, Fase E (especificación §8.2; guía de integración 1.2 y
// 1.3; la pantalla es de la N2). Todas piden «Administrar Reportes en línea» (cloud.manage, solo el rol Administrador
// de fábrica; N1-E-D4):
//
//   - GET cloud/status: el estado del envío (lo local y, con vinculación, GET /status de la nube).
//   - POST cloud/link {address?, link_code, notice_accepted: true, notice_version}: vincular. Antes consulta GET
//     /api/health y, si la nube es de otro entorno que la licencia, responde «Esta dirección es de otro entorno» sin
//     presentar la clave (C10). notice_accepted es el aviso de la guía 1.4, que el dueño acepta en la pantalla antes de
//     conectar, y notice_version la versión de ese texto (etapa N2, N2-D2): se audita con la operación (quién y cuándo
//     son el actor y la hora de la fila de auditoría). Sin address, la dirección de la compilación (vacía en la de
//     producción).
//   - POST cloud/unlink {confirmed: true, force?}: desconectar (POST /unlink; la nube conserva los datos). Con force, si
//     la nube no responde, se desconecta solo aquí.
//   - POST cloud/new-epoch {confirmed: true}: empezar una época nueva por indicación de soporte (especificación §4.3;
//     contrato 8.4 y 11.2): la salida de sequence_conflict después de restaurar la carpeta de datos completa. Quita las
//     paradas de la época anterior y la carga inicial se vuelve a enviar completa. No llama a la red (N1-X-D2).
//
// Como las rutas de la licencia en línea, la red va **después de confirmar** la transacción de la petición
// (completeDeferred): la red nunca retiene una conexión de la base ni un candado. La auditoría (cloud.linked,
// cloud.link_failed, cloud.unlinked, cloud.unlink_failed, cloud.new_epoch y cloud.new_epoch_failed) va en una
// transacción corta aparte, correcta o no, y nunca lleva la clave de conexión. Los textos de los rechazos de la nube son su «message» (ya en español para mostrarse,
// contrato 7.1).

// cloudManagePermission es «Administrar Reportes en línea» (migración 0033, sección «Fase E»).
const cloudManagePermission = "cloud.manage"

// cloudTimeout es el plazo de las rutas cloud/*: la salud, un desafío y la vinculación (cada petición con su plazo de
// 75 s, client.RequestTimeout), y la parte local.
const cloudTimeout = 150 * time.Second

func isCloudRoute(path string) bool {
	return strings.HasPrefix(path, "/api/v1/cloud/")
}

// cloudRoutesList son las rutas cloud/* con su método.
var cloudRoutesList = map[string]string{
	"cloud/status":    "GET",
	"cloud/link":      "POST",
	"cloud/unlink":    "POST",
	"cloud/new-epoch": "POST",
}

// noticeVersionPattern es la forma de notice_version (etapa N2, N2-D2): la versión del texto del aviso que mostró la
// pantalla, corta y sin espacios («1»).
var noticeVersionPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

// cloudOperation es una operación autorizada que se completa después de confirmar la autenticación.
type cloudOperation struct {
	principal Principal
	action    string
	address   string
	linkCode  string
	// noticeVersion es la versión del aviso aceptado al vincular (se audita).
	noticeVersion string
	force         bool
}

func (service *Service) cloudRoutes(_ context.Context, _ pgx.Tx, request Request, principal Principal, route string) (any, error) {
	method, known := cloudRoutesList[route]
	if !known {
		return nil, &Fault{Status: 404, Code: "NOT_FOUND", Message: "Ruta no disponible."}
	}
	if request.Method != method {
		return nil, &Fault{Status: 405, Code: "METHOD_NOT_ALLOWED", Message: "Operación no disponible."}
	}
	if err := principal.require(cloudManagePermission); err != nil {
		return nil, err
	}
	switch route {
	case "cloud/status":
		return &cloudOperation{principal: principal, action: "status"}, nil
	case "cloud/link":
		var input struct {
			Address        string `json:"address"`
			LinkCode       string `json:"link_code"`
			NoticeAccepted bool   `json:"notice_accepted"`
			NoticeVersion  string `json:"notice_version"`
		}
		if err := decodeLicenseBody(request.Body, &input); err != nil {
			return nil, err
		}
		// El aviso aceptado y la versión de su texto (N2-D2): sin cualquiera de los dos, o con una versión mal formada,
		// no se vincula.
		if !input.NoticeAccepted || !noticeVersionPattern.MatchString(input.NoticeVersion) {
			return nil, &Fault{Status: 400, Code: "CLOUD_NOTICE_REQUIRED",
				Message: "Antes de conectar, lee y acepta el aviso de qué datos se guardan en Reportes en línea."}
		}
		if service.Cloud == nil {
			return nil, cloudFault(cloudsync.ErrDisabled)
		}
		// Lo que se revisa sin la red: la dirección, la clave, la licencia vigente y que se pueda firmar.
		if _, err := service.Cloud.CheckLinkInput(input.Address, input.LinkCode); err != nil {
			return nil, cloudFault(err)
		}
		return &cloudOperation{principal: principal, action: "link", address: input.Address, linkCode: input.LinkCode,
			noticeVersion: input.NoticeVersion}, nil
	case "cloud/new-epoch":
		var input struct {
			Confirmed bool `json:"confirmed"`
		}
		if err := decodeLicenseBody(request.Body, &input); err != nil {
			return nil, err
		}
		if !input.Confirmed {
			return nil, invalid("Confirma que soporte te pidió empezar una época nueva: el historial de la sucursal se vuelve a enviar completo a Reportes en línea.")
		}
		if service.Cloud == nil {
			return nil, cloudFault(cloudsync.ErrDisabled)
		}
		return &cloudOperation{principal: principal, action: "new_epoch"}, nil
	default:
		var input struct {
			Confirmed bool `json:"confirmed"`
			Force     bool `json:"force"`
		}
		if err := decodeLicenseBody(request.Body, &input); err != nil {
			return nil, err
		}
		if !input.Confirmed {
			return nil, invalid("Confirma que quieres desconectar esta sucursal de Reportes en línea.")
		}
		if service.Cloud == nil {
			return nil, cloudFault(cloudsync.ErrDisabled)
		}
		return &cloudOperation{principal: principal, action: "unlink", force: input.Force}, nil
	}
}

// completeCloudOperation hace la operación ya fuera de la transacción de la petición y la audita aparte.
func (service *Service) completeCloudOperation(ctx context.Context, operation *cloudOperation) (any, error) {
	switch operation.action {
	case "status":
		if service.Cloud == nil {
			return cloudsync.New(cloudsync.Options{}).Status(ctx, false)
		}
		view, err := service.Cloud.Status(ctx, true)
		if err != nil {
			return nil, cloudFault(err)
		}
		return view, nil
	case "link":
		result, err := service.Cloud.Link(ctx, operation.address, operation.linkCode)
		// La versión del aviso que aceptó quien vinculó (N2-D2), salga bien o mal.
		details := map[string]any{"notice_version": operation.noticeVersion}
		var fault *Fault
		if err != nil {
			fault = cloudFault(err)
			details["code"] = fault.Code
			if apiError := client.AsAPIError(err); apiError != nil {
				details["cloud_code"] = apiError.Code
			}
		} else {
			details["cloud_url"] = result.BaseURL
			details["link_id"] = result.Response.Link.LinkID
			details["branch_name"] = result.Response.Link.BranchName
			details["account_name"] = result.Response.Link.AccountName
			details["cloud_active"] = result.Response.Cloud.Active
			details["new_epoch"] = result.NewEpoch
		}
		service.auditCloud(ctx, operation.principal, "cloud.linked", "cloud.link_failed", details, fault)
		if fault != nil {
			return nil, fault
		}
		return service.cloudStatusAfter(ctx)
	case "new_epoch":
		return service.completeCloudNewEpoch(ctx, operation)
	default:
		result, err := service.Cloud.Unlink(ctx, operation.force)
		details := map[string]any{"force": operation.force}
		var fault *Fault
		if err != nil {
			fault = cloudFault(err)
			details["code"] = fault.Code
		} else {
			details["cloud_unlinked"] = result.CloudUnlinked
			details["already_unlinked"] = result.AlreadyUnlinked
			if result.CloudError != nil {
				details["cloud_error"] = cloudFault(result.CloudError).Code
			}
		}
		service.auditCloud(ctx, operation.principal, "cloud.unlinked", "cloud.unlink_failed", details, fault)
		if fault != nil {
			return nil, fault
		}
		status, err := service.cloudStatusAfter(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"cloud_unlinked":   result.CloudUnlinked,
			"already_unlinked": result.AlreadyUnlinked,
			"status":           status,
		}, nil
	}
}

// completeCloudNewEpoch empieza la época nueva que pidió soporte (cloudsync.Service.NewEpoch, sin red) y la audita
// aparte: el motivo, las dos épocas (textos opacos que viajan en cada lote: soporte las compara con la alerta
// data_restored de la nube) y las paradas que quitó; o el código del error. Sin vinculación, CLOUD_NOT_LINKED sin cambiar
// nada.
func (service *Service) completeCloudNewEpoch(ctx context.Context, operation *cloudOperation) (any, error) {
	result, err := service.Cloud.NewEpoch(ctx)
	details := map[string]any{"reason": cloudsync.EpochReasonSupport}
	var fault *Fault
	if err != nil {
		fault = cloudFault(err)
		details["code"] = fault.Code
	} else {
		details["previous_epoch"] = result.PreviousEpoch
		details["epoch"] = result.Epoch
		details["released"] = result.Released
	}
	service.auditCloud(ctx, operation.principal, "cloud.new_epoch", "cloud.new_epoch_failed", details, fault)
	if fault != nil {
		return nil, fault
	}
	status, err := service.cloudStatusAfter(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"released": result.Released, "status": status}, nil
}

// cloudStatusAfter es el estado local después de vincular, desconectar o empezar una época nueva (sin otra consulta a
// la nube).
func (service *Service) cloudStatusAfter(ctx context.Context) (any, error) {
	view, err := service.Cloud.Status(context.WithoutCancel(ctx), false)
	if err != nil {
		return nil, cloudFault(err)
	}
	return view, nil
}

// auditCloud registra la operación en una transacción corta aparte (correcta o no; nunca con la clave de conexión).
func (service *Service) auditCloud(ctx context.Context, principal Principal, success, failure string, details map[string]any, fault *Fault) {
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	action := success
	if fault != nil {
		action = failure
	}
	err := func() error {
		tx, err := service.Pool.Begin(auditCtx)
		if err != nil {
			return err
		}
		defer tx.Rollback(context.Background())
		if err := audit(auditCtx, tx, principal, action, "cloud", nil, nil, details, fault == nil); err != nil {
			return err
		}
		return tx.Commit(auditCtx)
	}()
	if err != nil && service.Logger != nil {
		service.Logger.Error("cloud_audit_failed", "reason", err.Error())
	}
}

// cloudFault traduce un error del envío a su código estable. Los rechazos de la nube llevan su «message», que ya viene
// en español para mostrarse (contrato 7.1), y su código en details.cloud_code.
func cloudFault(err error) *Fault {
	var environment *cloudsync.OtherEnvironmentError
	var local *cloudsync.LocalSaveError
	var signature *client.SignatureError
	var transport *client.TransportError
	switch {
	case errors.Is(err, cloudsync.ErrDisabled):
		return &Fault{Status: 503, Code: "CLOUD_NOT_AVAILABLE", Message: "Reportes en línea no está disponible en esta versión."}
	case errors.Is(err, client.ErrAddressRequired):
		return &Fault{Status: 400, Code: "CLOUD_ADDRESS_REQUIRED", Message: "Escribe la dirección de ADEL POS Cloud."}
	case errors.Is(err, client.ErrAddressInvalid):
		return &Fault{Status: 400, Code: "CLOUD_ADDRESS_INVALID", Message: "La dirección de ADEL POS Cloud no es válida: debe empezar con https://."}
	case errors.Is(err, cloudsync.ErrLinkCodeInvalid):
		return &Fault{Status: 400, Code: "CLOUD_LINK_CODE_INVALID", Message: "La clave de conexión no tiene el formato correcto: CLD-XXXX-XXXX-XXXX."}
	case errors.Is(err, cloudsync.ErrLicenseRequired):
		return &Fault{Status: 409, Code: "CLOUD_LICENSE_REQUIRED", Message: "Para conectar Reportes en línea, esta computadora necesita una licencia activada."}
	case errors.Is(err, cloudsync.ErrAlreadyLinked):
		return &Fault{Status: 409, Code: "CLOUD_ALREADY_LINKED", Message: "Esta sucursal ya está conectada a Reportes en línea. Para conectarla a otra, desconéctala primero."}
	case errors.Is(err, cloudsync.ErrNotLinked):
		return &Fault{Status: 409, Code: "CLOUD_NOT_LINKED", Message: "Esta sucursal no está conectada a Reportes en línea."}
	case errors.As(err, &environment):
		return &Fault{Status: 409, Code: "CLOUD_OTHER_ENVIRONMENT", Message: "Esta dirección es de otro entorno.",
			Details: map[string]string{"cloud_environment": environment.Cloud, "license_environment": environment.License}}
	case errors.As(err, &local):
		return &Fault{Status: 503, Code: "CLOUD_LOCAL_SAVE_FAILED", Message: "La sucursal quedó conectada en ADEL POS Cloud, pero esta computadora no pudo guardarlo. Se completará sola en unos minutos; si no, comunícate con soporte."}
	case errors.As(err, &signature):
		return cloudSignatureFault(signature.Err)
	case errors.As(err, &transport):
		if transport.Reason == client.ReasonNotConfigured {
			return &Fault{Status: 400, Code: "CLOUD_ADDRESS_INVALID", Message: "La dirección de ADEL POS Cloud no es válida: debe empezar con https://."}
		}
		return &Fault{Status: 503, Code: "CLOUD_UNREACHABLE", Message: "No se pudo conectar con ADEL POS Cloud. Revisa la conexión a internet y la dirección, e inténtalo de nuevo.",
			Details: map[string]string{"reason": transport.Reason}}
	case errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled):
		return &Fault{Status: 503, Code: "CLOUD_UNREACHABLE", Message: "ADEL POS Cloud tardó demasiado en responder. Inténtalo de nuevo.",
			Details: map[string]string{"reason": client.ReasonTimeout}}
	}
	if apiError := client.AsAPIError(err); apiError != nil {
		return cloudRejection(apiError)
	}
	return &Fault{Status: 503, Code: "CLOUD_UNAVAILABLE", Message: "No se pudo completar la operación de Reportes en línea. Inténtalo de nuevo."}
}

// cloudSignatureFault es la firma para la nube negada por el gestor de la licencia (etapa N1, revisión G2-O2). Sin
// identidad, con la instalación copiada o sin la huella comprobada son los códigos de la licencia
// (IDENTITY_UNAVAILABLE, LICENSE_INSTALLATION_COPIED): es el mismo estado que impide usarla, y el que dice
// cloud/status en «identity». Cualquier otra negativa es de la firma de la nube y nunca un problema del servidor de
// licencias, que no interviene:
//
//   - CLOUD_IDENTITY_CHANGED (409): la identidad cambió entre pedir el desafío y firmar (licensing.ErrCloudPairMismatch,
//     una identidad nueva a media operación). No se firmó con otra llave ni salió nada; al reintentar se usa la vigente.
//   - CLOUD_SIGNATURE_FAILED (500): el mensaje no es de la nube (licensing.ErrNotCloudMessage) o cualquier otro error de
//     la firma. Es un error del programa: no se envió nada y reintentar no lo arregla.
func cloudSignatureFault(err error) *Fault {
	switch {
	case errors.Is(err, licensing.ErrCopiedInstallation), errors.Is(err, licensing.ErrMachineUnverified),
		errors.Is(err, licensing.ErrIdentityUnavailable):
		return licenseFault(err)
	case errors.Is(err, licensing.ErrCloudPairMismatch):
		return &Fault{Status: 409, Code: "CLOUD_IDENTITY_CHANGED", Message: "La identidad de esta computadora cambió durante la operación de Reportes en línea. No se envió nada; inténtalo de nuevo.",
			Details: map[string]string{"reason": "pair_mismatch"}}
	}
	reason := "unexpected"
	if errors.Is(err, licensing.ErrNotCloudMessage) {
		reason = "not_cloud_message"
	}
	return &Fault{Status: 500, Code: "CLOUD_SIGNATURE_FAILED", Message: "No se pudo firmar la operación de Reportes en línea por un error del programa. No se envió nada; comunícate con soporte.",
		Details: map[string]string{"reason": reason}}
}

// cloudRejection es la respuesta de la nube distinta de 200: CLOUD_BUSY (rate_limited, con los segundos de espera),
// CLOUD_UNAVAILABLE (la nube falla y se puede reintentar) o CLOUD_REJECTED (cualquier otro: la clave no sirve, la
// licencia no corresponde a la sucursal, la computadora ya está conectada a otra sucursal…), siempre con el texto de la
// nube.
func cloudRejection(apiError *client.APIError) *Fault {
	details := map[string]any{"cloud_code": apiError.Code}
	if reason, ok := apiError.DetailString("reason"); ok {
		details["reason"] = reason
	}
	if apiError.RetryAfter > 0 {
		details["retry_after_seconds"] = int(apiError.RetryAfter / time.Second)
	}
	message := apiError.Message
	if message == "" {
		message = "ADEL POS Cloud no aceptó la operación."
	}
	switch {
	case apiError.Code == client.CodeRateLimited:
		if _, found := details["retry_after_seconds"]; !found {
			details["retry_after_seconds"] = 60
		}
		return &Fault{Status: 429, Code: "CLOUD_BUSY", Message: message, Details: details}
	case apiError.Retryable:
		return &Fault{Status: 503, Code: "CLOUD_UNAVAILABLE", Message: message, Details: details}
	case apiError.Code == client.CodeInstallationNotLinked || apiError.Code == client.CodeInstallationUnlinked:
		return &Fault{Status: 409, Code: "CLOUD_REJECTED", Message: cloudsync.MessageNotLinked, Details: details}
	}
	return &Fault{Status: 409, Code: "CLOUD_REJECTED", Message: message, Details: details}
}
