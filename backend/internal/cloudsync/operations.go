package cloudsync

// Lo que usan las rutas cloud/* (administration/cloud.go; especificación §8.2; guía 1.2 y 1.3): vincular, desconectar,
// el estado y la época nueva por indicación de soporte, y la recuperación de la vinculación después de restaurar un
// respaldo anterior a ella. Las rutas llaman aquí después de confirmar su transacción (completeDeferred): la red nunca
// retiene una conexión de la base de la petición.

import (
	"context"
	"errors"
	"fmt"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/licensing"
)

// Errores de Link, Unlink y NewEpoch que no vienen de la nube.
var (
	// ErrLinkCodeInvalid: la clave no tiene la forma CLD-XXXX-XXXX-XXXX (se dice sin llamar a la nube).
	ErrLinkCodeInvalid = errors.New("la clave de conexión no es válida")
	// ErrLicenseRequired: sin una licencia vigente no hay nada que presentar al vincular.
	ErrLicenseRequired = errors.New("hace falta una licencia vigente para vincular")
	// ErrAlreadyLinked: ya hay una vinculación activa; primero se desconecta.
	ErrAlreadyLinked = errors.New("esta sucursal ya está conectada")
	// ErrNotLinked: no hay vinculación que desconectar (o en la que empezar una época nueva).
	ErrNotLinked = errors.New("esta sucursal no está conectada")
)

// OtherEnvironmentError: GET /api/health dijo otro entorno que el de la licencia. No se presenta la clave ni se gasta un
// intento de vinculación (contrato 3.2, cambio C10).
type OtherEnvironmentError struct {
	Cloud   string
	License string
}

// Error implementa la interfaz error.
func (problem *OtherEnvironmentError) Error() string {
	return "esta dirección es de otro entorno (" + problem.Cloud + ", la licencia es " + problem.License + ")"
}

// LocalSaveError: la nube ya vinculó, pero no se pudo guardar aquí. La dirección quedó en el archivo de fuera de la
// base, así que el trabajo de envío la recupera solo con GET /status (sin otra clave). Link es la vinculación que
// respondió la nube (etapa N3, revisión R-8: la auditoría la lleva).
type LocalSaveError struct {
	Err  error
	Link client.Link
}

// Error implementa la interfaz error.
func (problem *LocalSaveError) Error() string {
	return "la vinculación no se pudo guardar en esta computadora: " + problem.Err.Error()
}

// Unwrap da el error del motor.
func (problem *LocalSaveError) Unwrap() error {
	return problem.Err
}

// CheckLinkInput revisa lo que se puede revisar sin la red ni la base: la dirección (o la de la compilación; con
// test_mode, la de ADEL_TEST_CLOUD_ADDRESS si se dio, N3-D14), la clave, la licencia vigente y que se pueda firmar.
// Devuelve la dirección base normalizada.
func (service *Service) CheckLinkInput(address, linkCode string) (string, error) {
	if !service.Enabled() {
		return "", ErrDisabled
	}
	baseURL, err := service.normalizeAddress(address)
	if err != nil {
		return "", err
	}
	if _, ok := contract.NormalizeLinkCode(linkCode); !ok {
		return "", ErrLinkCodeInvalid
	}
	if problem := service.license.SigningProblem(); problem != nil {
		return "", &client.SignatureError{Err: problem}
	}
	if _, ok := service.license.CloudLicense(); !ok {
		return "", ErrLicenseRequired
	}
	return baseURL, nil
}

// LinkResult es lo que devuelve Link.
type LinkResult struct {
	BaseURL  string
	Response *client.LinkResponse
	// NewEpoch: la nube ya tenía datos de esta misma época (el mismo par vuelve a su sucursal): se empezó una época nueva,
	// la salida segura del contrato 5.7.
	NewEpoch bool
}

// Link vincula (guía 1.2): consulta GET /api/health y, si es el entorno de la licencia, pide el desafío, firma y envía
// POST /links con la licencia vigente del gestor; con el 200, guarda la dirección fuera de la base y la vinculación en
// el motor (S0, salida vacía, secuencias en 1 y la carga inicial desde cero). Si la nube ya tenía esta misma época,
// empieza una época nueva (contrato 5.7: la salida segura). La parte local va con el turno: nunca a la mitad de un ciclo.
func (service *Service) Link(ctx context.Context, address, linkCode string) (*LinkResult, error) {
	baseURL, err := service.CheckLinkInput(address, linkCode)
	if err != nil {
		return nil, err
	}
	// Etapa N3 (revisión R-7): una sola vinculación a la vez; la segunda ve la vinculación de la primera.
	release, err := service.acquireLinking(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	state, err := service.engine.State(ctx)
	if err != nil {
		return nil, err
	}
	if state.Linked {
		stored, err := service.store.Load(ctx)
		if err != nil {
			return nil, err
		}
		// Se puede vincular otra vez solo si la nube ya cerró la anterior (installation_unlinked o not_linked).
		if stored.StoppedCode != client.CodeInstallationUnlinked && stored.StoppedCode != client.CodeInstallationNotLinked {
			return nil, ErrAlreadyLinked
		}
	}
	license, ok := service.license.CloudLicense()
	if !ok {
		return nil, ErrLicenseRequired
	}
	api := service.clientFor(baseURL)
	health, err := api.Health(ctx)
	if err != nil {
		return nil, err
	}
	if health.Environment != api.Environment() {
		return nil, &OtherEnvironmentError{Cloud: health.Environment, License: api.Environment()}
	}
	response, err := api.Link(ctx, linkCode, license.JWS)
	if err != nil {
		if client.AsAPIError(err) != nil {
			// Etapa N3: con una respuesta de la nube, la consulta de la conexión automática guardada ya no aplica.
			service.forgetAutoCheck()
		}
		return nil, err
	}
	service.forgetAutoCheck()
	return service.completeLink(ctx, baseURL, license, response)
}

// completeLink es lo que sigue a un 200 de vincular, con clave (Link) o sin ella (AutoLink, etapa N3): primero el
// archivo de la vinculación fuera de la base y, con el turno, adoptLink (la época y la carga inicial).
func (service *Service) completeLink(ctx context.Context, baseURL string, license licensing.CloudLicense,
	response *client.LinkResponse) (*LinkResult, error) {
	service.logger.Info("cloud_linked", "link_id", response.Link.LinkID, "cloud_active", response.Cloud.Active)
	// Primero el archivo de fuera de la base: si la parte local falla, el trabajo recupera la vinculación con él.
	record := linkRecord{CloudURL: baseURL, LinkID: response.Link.LinkID, ServerID: service.license.ServerID()}
	if err := writeLinkFile(service.options.LinkFile, record); err != nil {
		service.logger.Warn("cloud_link_file_not_saved", "reason", err.Error())
	}
	// La nube ya vinculó (con clave, la clave se gastó): la parte local se completa aunque la petición se haya
	// cancelado, con su propio plazo.
	local, cancel := context.WithTimeout(context.WithoutCancel(ctx), localTimeout)
	defer cancel()
	release, err := service.acquireTurn(local)
	if err != nil {
		return nil, &LocalSaveError{Err: err, Link: response.Link}
	}
	defer release()
	result, err := service.adoptLink(local, baseURL, response.Link, response.Data, response.Cloud, response.Clock,
		license.SHA256)
	if err != nil {
		return nil, &LocalSaveError{Err: err, Link: response.Link}
	}
	result.Response = response
	service.Wake()
	return result, nil
}

// adoptLink guarda localmente una vinculación que la nube confirmó (al vincular o al recuperarla con GET /status):
// Engine.Link, una época nueva si la nube ya tenía la de la base, y el estado propio limpio. deliveredSHA es la licencia
// que la nube ya tiene (la presentada al vincular; vacía al recuperar: se vuelve a entregar).
func (service *Service) adoptLink(ctx context.Context, baseURL string, link client.Link, data client.Data,
	cloud client.Cloud, clock contract.Clock, deliveredSHA string) (*LinkResult, error) {
	linkedAt, ok := contract.ParseInstant(link.LinkedAt)
	if !ok {
		linkedAt = service.now()
	}
	info := LinkInfo{LinkID: link.LinkID, BranchName: link.BranchName, AccountName: link.AccountName, LinkedAt: linkedAt}
	legacy := data.LegacyBatchesComplete
	if legacy == nil {
		legacy = []string{}
	}
	// Si la nube conserva la época y las secuencias de este mismo par en esta sucursal (contrato 5.5: data.epoch es la
	// época de la base), la salida segura es otra época y la carga inicial otra vez (contrato 5.7). El motor lo decide
	// en la misma transacción en que empieza la época de la vinculación: si algo falla o el programa se detiene, no
	// queda la base con la época de la nube y las secuencias en 1 (hallazgo R1 del revisor 1).
	cloudEpoch := ""
	if data.Epoch != nil {
		cloudEpoch = *data.Epoch
	}
	newEpoch, err := service.engine.Link(ctx, baseURL, info, legacy, cloudEpoch)
	if err != nil {
		return nil, err
	}
	// Otra vinculación (y otra época): lo guardado de GET /status para la pantalla ya no aplica.
	service.forgetRemoteStatus()
	result := &LinkResult{BaseURL: baseURL, NewEpoch: newEpoch}
	if newEpoch {
		service.logger.Info("cloud_link_new_epoch")
	}
	service.clearProgramStops()
	service.startupCheckpoint = true
	service.statusChecked = true
	// La respuesta de vincular (o de GET /status, al recuperarla) trae la lista de lotes completos de la época que
	// empieza; si no se puede leer la época, se vuelve a consultar antes de la carga inicial.
	service.legacyEpoch = ""
	if after, err := service.engine.State(ctx); err == nil {
		service.legacyEpoch = after.Epoch
	}
	run := &cycleRun{state: syncState{LicenseDeliveredSHA256: deliveredSHA}}
	service.noteContact(run, cloud, clock, &data)
	if err := service.store.Save(ctx, run.state); err != nil {
		return nil, err
	}
	// Etapa N3: ya vinculada, el aviso de la pantalla principal de la conexión automática no aplica.
	service.clearAutoReady(ctx)
	return result, nil
}

// recoverLink: sin vinculación en la base, pero con el archivo de fuera de ella (un respaldo anterior a la vinculación
// se restauró), GET /status en esa dirección. Con 200 se adopta la vinculación (época nueva y carga inicial completa,
// como en cualquier restauración), **solo si es la misma del archivo** (su link_id): el archivo solo se escribe con una
// vinculación que alguien aceptó. Si la nube tiene a este par en otra vinculación (etapa N3.1, revisión R-1: por
// ejemplo, la de un destino que nadie aceptó y que no se pudo cerrar en la nube), no se adopta y el archivo se borra; la
// consulta de la conexión automática dirá already_linked con su destino, y recuperarla pide aceptar el aviso. Si la
// nube dice que el par ya no está vinculado, el archivo también se borra. Cualquier otra falla se reintenta en otro
// ciclo.
func (service *Service) recoverLink(ctx context.Context) bool {
	record, found := readLinkFile(service.options.LinkFile)
	if !found {
		return false
	}
	if record.ServerID != service.license.ServerID() {
		// Es de otra identidad de esta computadora (una identidad nueva): ya no sirve.
		service.logger.Info("cloud_link_file_other_identity")
		_ = removeLinkFile(service.options.LinkFile)
		return false
	}
	if service.license.SigningProblem() != nil {
		return false
	}
	response, err := service.clientFor(record.CloudURL).Status(ctx)
	if err != nil {
		if apiError := client.AsAPIError(err); apiError != nil && (apiError.Code == client.CodeInstallationNotLinked ||
			apiError.Code == client.CodeInstallationUnlinked) {
			service.logger.Info("cloud_link_not_recovered", "code", apiError.Code)
			_ = removeLinkFile(service.options.LinkFile)
			return false
		}
		service.logger.Warn("cloud_link_recovery_failed", "reason", err.Error())
		return false
	}
	if response.Link.LinkID != record.LinkID {
		service.logger.Warn("cloud_link_not_recovered", "reason", "other_link")
		_ = removeLinkFile(service.options.LinkFile)
		return false
	}
	if _, err := service.adoptLink(ctx, record.CloudURL, response.Link, response.Data, response.Cloud, response.Clock, ""); err != nil {
		service.logger.Error("cloud_link_recovery_not_saved", "reason", err.Error())
		return false
	}
	service.logger.Info("cloud_link_recovered", "link_id", response.Link.LinkID)
	return true
}

// UnlinkResult es lo que devuelve Unlink.
type UnlinkResult struct {
	// CloudUnlinked: la nube cerró la vinculación (POST /unlink con 200) o ya la había cerrado.
	CloudUnlinked bool
	// AlreadyUnlinked: la nube ya la había cerrado antes (installation_unlinked o not_linked).
	AlreadyUnlinked bool
	// CloudError es el error de la nube cuando se desconectó solo aquí (force).
	CloudError error
}

// Unlink desconecta (guía 1.3, «Desconectar»): POST /unlink y, con el 200 (o si la nube ya la había cerrado), la
// vinculación local se borra con sus lotes pendientes y la salida se vacía. La nube conserva los datos. Si la nube no
// responde o la firma se niega, no se desconecta, salvo con force: entonces se desconecta solo aquí. Va con el turno.
func (service *Service) Unlink(ctx context.Context, force bool) (*UnlinkResult, error) {
	if !service.Enabled() {
		return nil, ErrDisabled
	}
	// Etapa N3 (revisión R-7): no a la mitad de una vinculación (siempre antes del turno).
	releaseLinking, err := service.acquireLinking(ctx)
	if err != nil {
		return nil, err
	}
	defer releaseLinking()
	release, err := service.acquireTurn(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	state, err := service.engine.State(ctx)
	if err != nil {
		return nil, err
	}
	if !state.Linked {
		return nil, ErrNotLinked
	}
	stored, err := service.store.Load(ctx)
	if err != nil {
		return nil, err
	}
	result := &UnlinkResult{}
	if stored.StoppedCode == client.CodeInstallationUnlinked || stored.StoppedCode == client.CodeInstallationNotLinked {
		result.CloudUnlinked, result.AlreadyUnlinked = true, true
	} else {
		_, err := service.clientFor(state.CloudURL).Unlink(ctx)
		apiError := client.AsAPIError(err)
		switch {
		case err == nil:
			result.CloudUnlinked = true
		case apiError != nil && (apiError.Code == client.CodeInstallationUnlinked || apiError.Code == client.CodeInstallationNotLinked):
			result.CloudUnlinked, result.AlreadyUnlinked = true, true
		case force:
			result.CloudError = err
			service.logger.Warn("cloud_unlinked_locally_only", "reason", err.Error())
		default:
			return nil, err
		}
	}
	local, cancel := context.WithTimeout(context.WithoutCancel(ctx), localTimeout)
	defer cancel()
	if err := service.engine.Unlink(local); err != nil {
		return nil, err
	}
	service.forgetRemoteStatus()
	service.forgetAutoCheck()
	if err := removeLinkFile(service.options.LinkFile); err != nil {
		service.logger.Warn("cloud_link_file_not_removed", "reason", err.Error())
	}
	service.clearProgramStops()
	if err := service.store.Save(local, syncState{}); err != nil {
		service.logger.Warn("cloud_sync_state_not_saved", "reason", err.Error())
	}
	service.logger.Info("cloud_unlinked", "cloud_unlinked", result.CloudUnlinked, "already", result.AlreadyUnlinked)
	service.Wake()
	return result, nil
}

// EpochReasonSupport es el motivo de la época nueva que pide soporte (POST cloud/new-epoch; State.EpochReason).
const EpochReasonSupport = "support_request"

// ReleasedStop es una parada que quitó la época nueva: un flujo («live», «history») o todo el envío («all»), con su
// código.
type ReleasedStop struct {
	Scope string `json:"scope"`
	Code  string `json:"code"`
}

// NewEpochResult es lo que devuelve NewEpoch.
type NewEpochResult struct {
	// PreviousEpoch y Epoch son la época anterior y la nueva (textos opacos que viajan en cada lote, contrato 11.2).
	PreviousEpoch string
	Epoch         string
	// Released son las paradas que la época nueva quitó (vacía si no había ninguna).
	Released []ReleasedStop
}

// NewEpoch empieza una época nueva por indicación de soporte (especificación §4.3; contrato 8.4 y 11.2; guía 6): la
// salida de sequence_conflict (o batch_id_conflict) cuando soporte confirma que se restauró la carpeta de datos
// completa, que regresa las secuencias sin cambiar la época. El motor pone una semilla nueva y hace lo mismo que con una
// restauración: descarta los lotes pendientes, secuencias en 1, S0 y la carga inicial completa. Aquí se quitan las
// paradas que dejó la época anterior: los flujos detenidos por el conflicto (streams_stopped_epoch), los errores del
// programa de este proceso y epoch_superseded (la época nueva es una que la vinculación no vio: con su primer lote
// aceptado pasa a ser la vigente, contrato 11.3). La nube crea la alerta data_restored, como con una restauración.
//
// No llama a la red: despierta al trabajo, que envía en su ciclo. Sin vinculación, o si la nube ya la cerró
// (installation_not_linked o installation_unlinked: hace falta otra clave), responde ErrNotLinked sin cambiar nada. Va
// con el turno (nunca a la mitad de un ciclo) y no toma ningún candado consultivo: el motor y el estado propio escriben
// app.cloud_state en sus transacciones cortas del pool propio.
func (service *Service) NewEpoch(ctx context.Context) (*NewEpochResult, error) {
	if !service.Enabled() {
		return nil, ErrDisabled
	}
	release, err := service.acquireTurn(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	before, err := service.engine.State(ctx)
	if err != nil {
		return nil, err
	}
	if !before.Linked {
		return nil, ErrNotLinked
	}
	stored, err := service.store.Load(ctx)
	if err != nil {
		return nil, err
	}
	if stored.StoppedCode == client.CodeInstallationUnlinked || stored.StoppedCode == client.CodeInstallationNotLinked {
		return nil, ErrNotLinked
	}
	// Desde aquí la época cambia: lo local se completa aunque la petición se cancele, con su propio plazo.
	local, cancel := context.WithTimeout(context.WithoutCancel(ctx), localTimeout)
	defer cancel()
	if err := service.engine.NewEpoch(local, EpochReasonSupport); err != nil {
		return nil, err
	}
	service.forgetRemoteStatus()
	after, err := service.engine.State(local)
	if err != nil {
		return nil, err
	}
	result := &NewEpochResult{PreviousEpoch: before.Epoch, Epoch: after.Epoch, Released: []ReleasedStop{}}
	if stored.StoppedCode == client.CodeEpochSuperseded {
		result.Released = append(result.Released, ReleasedStop{Scope: scopeAll, Code: stored.StoppedCode})
	}
	for _, stream := range []string{contract.StreamLive, contract.StreamHistory} {
		code := stored.LiveStoppedCode
		if stream == contract.StreamHistory {
			code = stored.HistoryStoppedCode
		}
		if code != "" {
			result.Released = append(result.Released, ReleasedStop{Scope: stream, Code: code})
		}
	}
	for _, scope := range []string{scopeAll, contract.StreamLive, contract.StreamHistory} {
		if stop, found := service.programStopOf(scope); found {
			result.Released = append(result.Released, ReleasedStop{Scope: scope, Code: stop.Code})
		}
	}
	run := &cycleRun{state: stored, engine: after}
	if run.state.StoppedCode == client.CodeEpochSuperseded {
		run.state.StoppedCode = ""
	}
	service.resetForNewEpoch(run)
	service.logger.Info("cloud_new_epoch_by_support", "released", len(result.Released))
	// Los flujos detenidos ya no aplican con otra época (streams_stopped_epoch); se guarda igual para que el estado lo
	// diga enseguida y para quitar epoch_superseded.
	if err := service.store.Save(local, run.state); err != nil {
		return nil, fmt.Errorf("la época nueva empezó, pero el estado del envío no se pudo guardar: %w", err)
	}
	service.Wake()
	return result, nil
}

const (
	// remoteTimeout limita la consulta de GET /status desde la pantalla (remotestatus.go): si la nube tarda, se muestra
	// lo local.
	remoteTimeout = 20 * time.Second
	// localTimeout limita la parte local de vincular y desconectar (el turno y el motor) una vez que la nube respondió.
	localTimeout = 3 * time.Minute
)
