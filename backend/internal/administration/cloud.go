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
	"local/ad-el-pos/server/internal/cloudsync/contract"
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
// Etapa N3 (la conexión automática del contrato 1.1.0; docs/ETAPA_N3_AVANCE.md, Fase 0 §4; N3-D4, N3-D5, N3-D12 y
// N3-D13), con el mismo permiso:
//
//   - GET cloud/auto-check: lo guardado de la conexión automática (el aviso de la pantalla principal y la última
//     consulta). **Nunca llama a la nube.**
//   - POST cloud/auto-check {address?}: la consulta (cloudsync.Service.AutoCheck: una a la vez, reutilizada 2 min). No
//     vincula ni se audita (no cambia nada).
//   - POST cloud/auto-link {address?, intent, notice_accepted: true, notice_version, target: {branch_id?, account_name,
//     branch_name}}: vincular sin clave. **Ningún intent vincula sin la aceptación del aviso**: sin notice_accepted o
//     con notice_version mal formada responde CLOUD_NOTICE_REQUIRED antes de mirar nada más y sin tocar la nube. Desde
//     la etapa N3.1 (contrato 1.1.1), target.branch_id es el de la consulta que mostró la pantalla: el destino se
//     confirma por él (cloudsync.AutoLink lo manda como expected_branch_id), y con branch_mismatch responde
//     CLOUD_AUTO_TARGET_CHANGED (reason: branch_mismatch) para que la pantalla vuelva a consultar.
//   - POST cloud/unlink {confirmed: true, elsewhere: true, address?}: con installation_linked_elsewhere, cierra en la
//     nube la vinculación de este par en otra sucursal, sin tocar lo local ni adoptarla.
//
// Como las rutas de la licencia en línea, la red va **después de confirmar** la transacción de la petición
// (completeDeferred): la red nunca retiene una conexión de la base ni un candado. La auditoría (cloud.linked,
// cloud.link_failed, cloud.unlinked, cloud.unlink_failed, cloud.new_epoch, cloud.new_epoch_failed y, desde la etapa N3,
// cloud.replacement_requested) va en una transacción corta aparte, correcta o no, y nunca lleva la clave de conexión. Los textos de los rechazos de la nube son su «message» (ya en español para mostrarse,
// contrato 7.1).

// cloudManagePermission es «Administrar Reportes en línea» (migración 0033, sección «Fase E»).
const cloudManagePermission = "cloud.manage"

// cloudTimeout es el plazo de las rutas cloud/*: la salud, un desafío y la vinculación (cada petición con su plazo de
// 75 s, client.RequestTimeout), y la parte local.
const cloudTimeout = 150 * time.Second

func isCloudRoute(path string) bool {
	return strings.HasPrefix(path, "/api/v1/cloud/")
}

// cloudRoutesList son las rutas cloud/* con sus métodos.
var cloudRoutesList = map[string][]string{
	"cloud/status":     {"GET"},
	"cloud/link":       {"POST"},
	"cloud/unlink":     {"POST"},
	"cloud/new-epoch":  {"POST"},
	"cloud/auto-check": {"GET", "POST"},
	"cloud/auto-link":  {"POST"},
}

// cloudNoticeFault es la falta del aviso (N2-D2): sin notice_accepted o con notice_version mal formada no se vincula,
// con la clave ni sin ella (etapa N3: en los tres intent de cloud/auto-link).
func cloudNoticeFault() *Fault {
	return &Fault{Status: 400, Code: "CLOUD_NOTICE_REQUIRED",
		Message: "Antes de conectar, lee y acepta el aviso de qué datos se guardan en Reportes en línea."}
}

// cloudNoticeAccepted dice si el cuerpo trae el aviso aceptado con la versión de su texto.
func cloudNoticeAccepted(accepted bool, version string) bool {
	return accepted && noticeVersionPattern.MatchString(version)
}

// cloudTargetNoticeVersions son las versiones del aviso que dicen el destino («Vas a conectar esta computadora a
// Cuenta — Sucursal»; N3-D11). cloud/auto-link solo acepta una de ellas (etapa N3, revisión R-5): la versión 1 es el
// aviso de la N2, sin destino. cloud/link (la clave) acepta cualquier versión bien formada, porque un escritorio 0.21.0
// con un servidor 0.22.0 manda «1». Una versión nueva con destino se agrega aquí.
var cloudTargetNoticeVersions = map[string]bool{"2": true}

// cloudAutoIntents son los intent de cloud/auto-link (cloudsync.AutoIntent*).
var cloudAutoIntents = map[string]bool{
	cloudsync.AutoIntentConnect: true,
	cloudsync.AutoIntentRecover: true,
	cloudsync.AutoIntentReplace: true,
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
	// Etapa N3: intent y el destino que vio la persona (cloud/auto-link), y elsewhere (cloud/unlink). Etapa N3.1: el
	// branch_id de ese destino (vacío si la consulta no lo trajo, con una nube 1.1.0).
	intent      string
	branchID    string
	accountName string
	branchName  string
	elsewhere   bool
}

func (service *Service) cloudRoutes(_ context.Context, _ pgx.Tx, request Request, principal Principal, route string) (any, error) {
	methods, known := cloudRoutesList[route]
	if !known {
		return nil, &Fault{Status: 404, Code: "NOT_FOUND", Message: "Ruta no disponible."}
	}
	allowed := false
	for _, method := range methods {
		allowed = allowed || request.Method == method
	}
	if !allowed {
		return nil, &Fault{Status: 405, Code: "METHOD_NOT_ALLOWED", Message: "Operación no disponible."}
	}
	if err := principal.require(cloudManagePermission); err != nil {
		return nil, err
	}
	switch route {
	case "cloud/status":
		return &cloudOperation{principal: principal, action: "status"}, nil
	case "cloud/auto-check":
		if request.Method == "GET" {
			return &cloudOperation{principal: principal, action: "auto_status"}, nil
		}
		var input struct {
			Address string `json:"address"`
		}
		// El cuerpo es opcional: sin él, la dirección por omisión.
		if len(request.Body) > 0 {
			if err := decodeLicenseBody(request.Body, &input); err != nil {
				return nil, err
			}
		}
		if service.Cloud == nil {
			return nil, cloudFault(cloudsync.ErrDisabled)
		}
		return &cloudOperation{principal: principal, action: "auto_check", address: input.Address}, nil
	case "cloud/auto-link":
		var input struct {
			Address        string `json:"address"`
			Intent         string `json:"intent"`
			NoticeAccepted bool   `json:"notice_accepted"`
			NoticeVersion  string `json:"notice_version"`
			Target         *struct {
				// BranchID es el branch_id de la consulta que mostró la pantalla (etapa N3.1): con él se compara el
				// destino. Sin él, solo si la consulta no lo trajo (una nube 1.1.0).
				BranchID    string `json:"branch_id"`
				AccountName string `json:"account_name"`
				BranchName  string `json:"branch_name"`
				// ReplacesInstallation se acepta y no se usa: la pantalla puede devolver el destino tal como lo dio
				// cloud/auto-check. Lo que se compara es el branch_id (o, sin él, los dos nombres) y la intención, con el
				// estado guardado.
				ReplacesInstallation *bool `json:"replaces_installation"`
			} `json:"target"`
		}
		if err := decodeLicenseBody(request.Body, &input); err != nil {
			return nil, err
		}
		// El aviso primero, en los tres intent (especificación §2.2: los tres botones pueden vincular): sin él, o con una
		// versión que no dice el destino (revisión R-5), nada más se revisa y la nube no se toca.
		if !cloudNoticeAccepted(input.NoticeAccepted, input.NoticeVersion) || !cloudTargetNoticeVersions[input.NoticeVersion] {
			return nil, cloudNoticeFault()
		}
		if !cloudAutoIntents[input.Intent] {
			return nil, invalid("Indica qué quieres hacer: conectar, recuperar la conexión o pedir el cambio.")
		}
		if input.Target == nil || strings.TrimSpace(input.Target.AccountName) == "" || strings.TrimSpace(input.Target.BranchName) == "" {
			return nil, invalid("Falta la cuenta y la sucursal a la que se conecta esta computadora.")
		}
		if input.Target.BranchID != "" && !contract.IsUUID(input.Target.BranchID) {
			return nil, invalid("El identificador de la sucursal no es válido.")
		}
		if service.Cloud == nil {
			return nil, cloudFault(cloudsync.ErrDisabled)
		}
		return &cloudOperation{principal: principal, action: "auto_link", address: input.Address, intent: input.Intent,
			noticeVersion: input.NoticeVersion, branchID: input.Target.BranchID, accountName: input.Target.AccountName,
			branchName: input.Target.BranchName}, nil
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
		if !cloudNoticeAccepted(input.NoticeAccepted, input.NoticeVersion) {
			return nil, cloudNoticeFault()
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
			// Etapa N3 (N3-D13): elsewhere cierra en la nube la vinculación de este par en otra sucursal, en esa
			// dirección (vacía: la por omisión). Sin elsewhere, address no se usa.
			Elsewhere bool   `json:"elsewhere"`
			Address   string `json:"address"`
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
		if input.Elsewhere {
			return &cloudOperation{principal: principal, action: "unlink_elsewhere", address: input.Address, elsewhere: true}, nil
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
	case "auto_status":
		if service.Cloud == nil {
			return cloudsync.New(cloudsync.Options{}).AutoStatus(ctx)
		}
		view, err := service.Cloud.AutoStatus(ctx)
		if err != nil {
			return nil, cloudFault(err)
		}
		if view.Check != nil {
			fillAutoProblem(view.Check)
		}
		return view, nil
	case "auto_check":
		view, err := service.Cloud.AutoCheck(ctx, operation.address)
		if err != nil {
			return nil, cloudFault(err)
		}
		fillAutoProblem(&view)
		return view, nil
	case "auto_link":
		return service.completeCloudAutoLink(ctx, operation)
	case "unlink_elsewhere":
		return service.completeCloudUnlinkElsewhere(ctx, operation)
	case "link":
		result, err := service.Cloud.Link(ctx, operation.address, operation.linkCode)
		// La versión del aviso que aceptó quien vinculó (N2-D2), salga bien o mal. Etapa N3: y el método (con la clave).
		details := map[string]any{"notice_version": operation.noticeVersion, "method": "link_code"}
		var fault *Fault
		if err != nil {
			fault = cloudFault(err)
			details["code"] = fault.Code
			if apiError := client.AsAPIError(err); apiError != nil {
				details["cloud_code"] = apiError.Code
			}
			auditLocalSave(details, err)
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

// completeCloudAutoLink vincula sin clave (cloudsync.Service.AutoLink: la comparación con la última consulta, la salud,
// POST /links/auto con expected_branch_id y, con el 200, lo mismo que con la clave) y lo audita aparte (N3-D12):
// cloud.linked con el método automático, la intención, la versión del aviso y el destino que vio la persona (desde la
// etapa N3.1, con el branch_id aceptado en target.branch_id y el que respondió la nube en branch_id);
// cloud.replacement_requested con el 409 replacement_pending_approval (la nube guardó la solicitud); cloud.link_failed
// con cualquier otro error (también branch_mismatch). Responde el estado local, como cloud/link.
func (service *Service) completeCloudAutoLink(ctx context.Context, operation *cloudOperation) (any, error) {
	result, attempt, err := service.Cloud.AutoLink(ctx, cloudsync.AutoLinkInput{Address: operation.address,
		Intent: operation.intent, BranchID: operation.branchID, AccountName: operation.accountName,
		BranchName: operation.branchName})
	accepted := map[string]string{"account_name": operation.accountName, "branch_name": operation.branchName}
	if operation.branchID != "" {
		accepted["branch_id"] = operation.branchID
	}
	details := map[string]any{"method": "auto", "intent": operation.intent, "notice_version": operation.noticeVersion,
		"target": accepted}
	if attempt.BaseURL != "" {
		details["cloud_url"] = attempt.BaseURL
	}
	if err != nil {
		fault := cloudFault(err)
		details["code"] = fault.Code
		apiError := client.AsAPIError(err)
		if apiError != nil {
			details["cloud_code"] = apiError.Code
		}
		auditLocalSave(details, err)
		if attempt.CloudPlace != nil && attempt.CloudClosed != nil {
			// Revisión R-1: la nube vinculó a otro destino que el aceptado; no se adoptó y se intentó cerrar en la nube.
			cloudTarget := map[string]string{"account_name": attempt.CloudPlace.AccountName,
				"branch_name": attempt.CloudPlace.BranchName}
			if attempt.CloudPlace.BranchID != "" {
				cloudTarget["branch_id"] = attempt.CloudPlace.BranchID
			}
			details["cloud_target"] = cloudTarget
			details["link_id"] = attempt.CloudLinkID
			details["cloud_closed"] = *attempt.CloudClosed
		}
		if apiError != nil && apiError.Code == client.CodeReplacementPendingApproval {
			// La nube guardó la solicitud de reemplazo: el propietario la ve en su panel con el server_id.
			details["server_id"] = attempt.ServerID
			service.auditCloud(ctx, operation.principal, "cloud.replacement_requested", "cloud.replacement_requested", details, nil)
		} else {
			service.auditCloud(ctx, operation.principal, "cloud.linked", "cloud.link_failed", details, fault)
		}
		return nil, fault
	}
	details["link_id"] = result.Response.Link.LinkID
	if result.BranchID != "" {
		details["branch_id"] = result.BranchID
	}
	details["branch_name"] = result.Response.Link.BranchName
	details["account_name"] = result.Response.Link.AccountName
	details["replaced_installation"] = result.Target.ReplacesInstallation
	details["cloud_active"] = result.Response.Cloud.Active
	details["new_epoch"] = result.NewEpoch
	service.auditCloud(ctx, operation.principal, "cloud.linked", "cloud.link_failed", details, nil)
	return service.cloudStatusAfter(ctx)
}

// completeCloudUnlinkElsewhere cierra en la nube la vinculación de este par en otra sucursal (N3-D13) y lo audita
// aparte como cloud.unlinked o cloud.unlink_failed, con elsewhere y los nombres. Responde como cloud/unlink.
func (service *Service) completeCloudUnlinkElsewhere(ctx context.Context, operation *cloudOperation) (any, error) {
	result, err := service.Cloud.UnlinkElsewhere(ctx, operation.address)
	details := map[string]any{"elsewhere": true}
	var fault *Fault
	if err != nil {
		fault = cloudFault(err)
		details["code"] = fault.Code
		if apiError := client.AsAPIError(err); apiError != nil {
			details["cloud_code"] = apiError.Code
		}
	} else {
		details["cloud_url"] = result.BaseURL
		details["cloud_unlinked"] = result.CloudUnlinked
		details["already_unlinked"] = result.AlreadyUnlinked
		if result.Elsewhere != nil {
			details["account_name"] = result.Elsewhere.AccountName
			details["branch_name"] = result.Elsewhere.BranchName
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

// auditLocalSave agrega a la auditoría de un intento fallido la vinculación que la nube sí hizo cuando lo que falló fue
// guardarla aquí (CLOUD_LOCAL_SAVE_FAILED; etapa N3, revisión R-8): su link_id y los nombres que respondió la nube. El
// trabajo de envío la completa después con el archivo de la vinculación.
func auditLocalSave(details map[string]any, err error) {
	var local *cloudsync.LocalSaveError
	if errors.As(err, &local) {
		details["local_saved"] = false
		details["link_id"] = local.Link.LinkID
		details["account_name"] = local.Link.AccountName
		details["branch_name"] = local.Link.BranchName
	}
}

// fillAutoProblem arma «error» y «message» de una consulta «failed» con los códigos de las rutas (cloudFault): sin
// respuesta, CLOUD_UNREACHABLE; otro entorno, CLOUD_OTHER_ENVIRONMENT; un error que respondió la nube, CLOUD_BUSY,
// CLOUD_UNAVAILABLE o CLOUD_REJECTED con su cloud_code y, si lo trae, los segundos de espera.
func fillAutoProblem(view *cloudsync.AutoCheckView) {
	if view.Problem == nil {
		return
	}
	fault := cloudFault(view.Problem)
	problem := &cloudsync.AutoErrorView{Code: fault.Code, Message: fault.Message}
	if details, ok := fault.Details.(map[string]any); ok {
		if code, ok := details["cloud_code"].(string); ok {
			problem.CloudCode = &code
		}
		if seconds, ok := details["retry_after_seconds"].(int); ok {
			problem.RetryAfterSeconds = &seconds
		}
	}
	view.Error, view.Message = problem, fault.Message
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
	var changed *cloudsync.AutoTargetChangedError
	var busy *cloudsync.HostBusyError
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
	case errors.As(err, &busy):
		// Etapa N3 (revisiones R-3 y R-12): la nube pidió esperar a este host y la espera sigue; no se le llamó. Siempre
		// CLOUD_BUSY con lo que falta, venga de un rate_limited o de un Retry-After de otro código (cloud_code lo dice).
		message := busy.Cloud.Message
		if message == "" {
			message = "Se hicieron demasiados intentos. Espera un momento."
		}
		return &Fault{Status: 429, Code: "CLOUD_BUSY", Message: message, Details: map[string]any{
			"cloud_code": busy.Cloud.Code, "retry_after_seconds": int(busy.RetryAfter / time.Second)}}
	case errors.As(err, &changed):
		// Etapa N3 (N3-D5): lo que se pide no coincide con la última consulta; la pantalla vuelve a consultar. Etapa N3.1:
		// también con el 409 branch_mismatch de la nube (la sucursal de la licencia ya no es la que se mostró), con su texto
		// y su código; la pantalla vuelve a consultar y pide aceptar el destino nuevo.
		if changed.Cloud != nil {
			message := changed.Cloud.Message
			if message == "" {
				message = "La sucursal cambió desde que revisaste. Vuelve a revisar antes de conectar."
			}
			return &Fault{Status: 409, Code: "CLOUD_AUTO_TARGET_CHANGED", Message: message,
				Details: map[string]string{"reason": changed.Reason, "cloud_code": changed.Cloud.Code}}
		}
		return &Fault{Status: 409, Code: "CLOUD_AUTO_TARGET_CHANGED", Message: "Lo que dice ADEL POS Cloud cambió. Revisa otra vez antes de conectar.",
			Details: map[string]string{"reason": changed.Reason}}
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
