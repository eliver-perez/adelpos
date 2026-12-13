package cloudsync

// Un ciclo del trabajo de envío (especificación §7; guía 2, 7 y 8):
//
//  1. el turno local y el candado 7820148312 (de sesión, sin esperar: ocupado, este ciclo no envía);
//  2. sin vinculación: recuperarla con el archivo de fuera de la base (después de restaurar un respaldo anterior a ella) o
//     vaciar la tabla de salida (sugerencia 2);
//  3. si dejó de enviar (la nube cerró la vinculación o hay una época más reciente), la firma se niega o hay una espera
//     vigente, no envía;
//  4. la época (Engine.CheckEpoch, al arrancar y antes de armar lotes); la primera vez, GET /status (la revisión de la
//     licencia que tiene la nube);
//  5. la licencia vigente, si la nube no la tiene (PUT /license);
//  6. **live primero**: arma lo nuevo (una vez por ciclo, salvo a media recorrida de una diferencia grande: entonces
//     cada parte en cuanto salió la anterior) y envía sus lotes de uno en uno; cuando live está al día, el siguiente
//     lote de la carga inicial (history), con la lista de lotes completos de la nube consultada en esa época, y otra vez
//     live. Sigue sin esperar mientras haya lotes y quede tiempo en el ciclo; un lote sale de la cola solo con su 200.

import (
	"context"
	"encoding/json"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// Cycle hace un ciclo y devuelve la espera hasta el siguiente: cero si quedó trabajo pendiente, la espera vigente si el
// envío está en pausa, y el intervalo normal si no hay nada. Nunca devuelve un error: lo que falla queda en la bitácora y
// en el estado, y se reintenta en otro ciclo.
func (service *Service) Cycle(ctx context.Context) time.Duration {
	interval := service.options.Interval
	if !service.Enabled() {
		return interval
	}
	release, err := service.acquireTurn(ctx)
	if err != nil {
		return interval
	}
	defer release()
	unlock, acquired, err := service.locker.TryLock(ctx)
	if err != nil {
		service.logger.Warn("cloud_sync_lock_failed", "reason", err.Error())
		return interval
	}
	if !acquired {
		// Otro servidor con la misma base está enviando: este ciclo no envía (N1-D1).
		service.logger.Info("cloud_sync_lock_busy")
		return interval
	}
	defer unlock()
	return service.runCycle(ctx)
}

// cycleRun es lo que un ciclo lleva consigo.
type cycleRun struct {
	state  syncState
	engine EngineState
	api    *client.Client
	// dirty: hay que guardar el estado al terminar.
	dirty bool
	// liveBacklog: el último armado live de este ciclo fue una parte de una diferencia grande y quedan más (el motor
	// la recorre por partes, decisión N1-GF1-D1).
	liveBacklog bool
}

func (service *Service) runCycle(ctx context.Context) time.Duration {
	interval := service.options.Interval
	engineState, err := service.engine.State(ctx)
	if err != nil {
		service.logger.Warn("cloud_sync_state_failed", "reason", err.Error())
		return interval
	}
	if !engineState.Linked {
		recovered := service.recoverLink(ctx)
		if !recovered {
			if err := service.engine.PurgeUnlinked(ctx); err != nil {
				service.logger.Warn("cloud_sync_purge_failed", "reason", err.Error())
			}
			// Etapa N3: sin vinculación, la consulta de fondo de la conexión automática (solo tras aceptar una licencia
			// nueva en este proceso; nunca vincula).
			service.backgroundAutoCheck(ctx)
			return interval
		}
		if engineState, err = service.engine.State(ctx); err != nil || !engineState.Linked {
			return interval
		}
	}
	state, err := service.store.Load(ctx)
	if err != nil {
		service.logger.Warn("cloud_sync_state_failed", "reason", err.Error())
		return interval
	}
	run := &cycleRun{state: state, engine: engineState}
	defer func() {
		if run.dirty {
			if err := service.store.Save(ctx, run.state); err != nil {
				service.logger.Warn("cloud_sync_state_not_saved", "reason", err.Error())
			}
		}
	}()
	service.clearStreamStopsOfOtherEpoch(run)
	if run.state.StoppedCode != "" {
		// Dejó de enviar: hace falta vincular otra vez, desconectar o la indicación de soporte. Si la nube cerró la
		// vinculación, cuenta como sin vincular para la consulta de fondo de la conexión automática (etapa N3).
		if closedByCloud(run.state.StoppedCode) {
			service.backgroundAutoCheck(ctx)
		}
		return interval
	}
	service.keepLinkFile(engineState)
	if _, stopped := service.programStopOf(scopeAll); stopped {
		return interval
	}
	// La firma se niega (instalación copiada, sin huella o sin identidad): no se envía nada y el estado lo dice. Es el
	// mismo estado que ya impide usar la licencia.
	if problem := service.license.SigningProblem(); problem != nil {
		if service.identityProblem == nil {
			service.logger.Warn("cloud_sync_signature_refused", "reason", problem.Error())
		}
		service.identityProblem = problem
		return interval
	}
	service.identityProblem = nil
	run.api = service.clientFor(engineState.CloudURL)
	now := service.now()
	if run.state.PausedUntil != nil && now.Before(*run.state.PausedUntil) {
		// Con la función inactiva o la cuenta suspendida, la licencia nueva se entrega en cuanto llega (contrato 15.4).
		if !hourlyReason(run.state.PauseReason) {
			return capWait(run.state.PausedUntil.Sub(now), interval)
		}
		if wait, stop := service.deliverLicense(ctx, run); stop {
			return wait
		}
		if run.state.PausedUntil != nil && service.now().Before(*run.state.PausedUntil) {
			return capWait(run.state.PausedUntil.Sub(service.now()), interval)
		}
	}
	changed, err := service.engine.CheckEpoch(ctx)
	if err != nil {
		service.logger.Warn("cloud_sync_epoch_failed", "reason", err.Error())
		return interval
	}
	if changed {
		service.logger.Info("cloud_sync_epoch_changed")
		service.resetForNewEpoch(run)
	}
	if !service.statusChecked {
		// La época de la lista de lotes completos: la del principio del ciclo, salvo que CheckEpoch haya empezado otra.
		epoch := run.engine.Epoch
		if changed {
			epoch = ""
		}
		if wait, stop := service.checkCloudStatus(ctx, run, epoch); stop {
			return wait
		}
	}
	if wait, stop := service.deliverLicense(ctx, run); stop {
		return wait
	}
	return service.sendPending(ctx, run)
}

// capWait no deja esperar más que el intervalo normal (así cada intervalo se revisa la época y lo demás).
func capWait(wait, interval time.Duration) time.Duration {
	if wait > interval {
		return interval
	}
	if wait < 0 {
		return 0
	}
	return wait
}

// hourlyReason: las pausas de una hora (cloud_inactive y account_suspended) no impiden entregar la licencia.
func hourlyReason(reason string) bool {
	return reason == client.CodeCloudInactive || reason == client.CodeAccountSuspended
}

// resetForNewEpoch: con una época nueva las secuencias empiezan otra vez, así que los flujos detenidos se liberan.
func (service *Service) resetForNewEpoch(run *cycleRun) {
	service.clearProgramStops()
	if run.state.LiveStoppedCode != "" || run.state.HistoryStoppedCode != "" {
		run.state.LiveStoppedCode = ""
		run.state.HistoryStoppedCode = ""
		run.state.StoppedEpoch = ""
		run.dirty = true
	}
}

// checkCloudStatus es GET /status, una vez después de arrancar y antes de la carga inicial de cada época nueva: si la
// nube tiene una revisión menor de la licencia (o ninguna), se vuelve a entregar (guía 10); y
// data.legacy_batches_complete para la carga inicial (guía 5), que queda como la de epoch (vacía: la época no se sabe).
func (service *Service) checkCloudStatus(ctx context.Context, run *cycleRun, epoch string) (time.Duration, bool) {
	response, err := run.api.Status(ctx)
	if err != nil {
		out := service.react(ctx, run, err, nil)
		return out.wait, true
	}
	service.statusChecked = true
	service.noteContact(run, response.Cloud, response.Clock, &response.Data)
	if err := service.engine.SetLegacyComplete(ctx, response.Data.LegacyBatchesComplete); err != nil {
		service.logger.Warn("cloud_sync_legacy_complete_failed", "reason", err.Error())
	} else if epoch != "" {
		service.legacyEpoch = epoch
	}
	if license, ok := service.license.CloudLicense(); ok {
		revision := response.Cloud.LicenseRevision
		if revision == nil || response.Cloud.LicenseID != license.LicenseID || *revision < license.Revision {
			if run.state.LicenseDeliveredSHA256 != "" {
				service.logger.Info("cloud_license_behind", "license_revision", license.Revision)
			}
			run.state.LicenseDeliveredSHA256 = ""
			run.dirty = true
		}
	}
	return 0, false
}

// deliverLicense entrega la licencia vigente del gestor si la nube no la tiene (PUT /license; guía 10). Con
// license_rejected se conserva la licencia y se registra; esa misma no se vuelve a intentar.
func (service *Service) deliverLicense(ctx context.Context, run *cycleRun) (time.Duration, bool) {
	license, ok := service.license.CloudLicense()
	if !ok || license.SHA256 == run.state.LicenseDeliveredSHA256 || license.SHA256 == run.state.LicenseRejectedSHA256 {
		return 0, false
	}
	response, err := run.api.DeliverLicense(ctx, license.JWS)
	if err != nil {
		if apiError := client.AsAPIError(err); apiError != nil && apiError.Code == client.CodeLicenseRejected {
			reason, _ := apiError.DetailString("reason")
			service.logger.Warn("cloud_license_rejected", "license_id", license.LicenseID, "revision", license.Revision,
				"reason", reason)
			run.state.LicenseRejectedSHA256 = license.SHA256
			run.state.LicenseRejectedReason = reason
			service.noteError(run, apiError.Code, apiError.Message)
			return 0, false
		}
		out := service.react(ctx, run, err, nil)
		return out.wait, true
	}
	service.logger.Info("cloud_license_delivered", "license_id", license.LicenseID, "revision", license.Revision,
		"changed", response.License.Changed, "cloud_active", response.Cloud.Active)
	run.state.LicenseDeliveredSHA256 = license.SHA256
	run.state.LicenseRejectedSHA256 = ""
	run.state.LicenseRejectedReason = ""
	service.noteContact(run, response.Cloud, response.Clock, nil)
	// Con la función activa otra vez se quita la pausa de una hora: los lotes salen en este mismo ciclo.
	if response.Cloud.Active && run.state.PauseReason == client.CodeCloudInactive {
		run.state.PausedUntil = nil
		run.state.PauseReason = ""
	}
	return 0, false
}

// sendPending envía lo pendiente: live primero y la carga inicial entre envíos, de uno en uno.
func (service *Service) sendPending(ctx context.Context, run *cycleRun) time.Duration {
	interval := service.options.Interval
	deadline := service.now().Add(cycleBudget)
	builtLive := false
	for {
		if ctx.Err() != nil {
			return interval
		}
		if !service.now().Before(deadline) {
			// Queda trabajo: el siguiente ciclo empieza enseguida, con el candado y el turno tomados otra vez.
			return 0
		}
		sent, out := service.sendNextLive(ctx, run, &builtLive)
		if out != nil {
			return out.wait
		}
		if sent {
			continue
		}
		sent, out = service.sendNextHistory(ctx, run, &builtLive)
		if out != nil {
			return out.wait
		}
		if sent {
			continue
		}
		return interval
	}
}

// sendNextLive envía el lote live pendiente más antiguo (armando antes lo nuevo una vez por ciclo). sent: se envió uno
// con 200 (o se dividió, o empezó una época nueva) y conviene seguir; out no nulo: el ciclo termina con esa espera.
func (service *Service) sendNextLive(ctx context.Context, run *cycleRun, builtLive *bool) (bool, *outcome) {
	if service.streamStopped(run, contract.StreamLive) {
		return false, nil
	}
	batch, err := service.engine.Pending(ctx, contract.StreamLive)
	if err != nil {
		service.logger.Warn("cloud_sync_pending_failed", "stream", contract.StreamLive, "reason", err.Error())
		return false, &outcome{wait: service.options.Interval}
	}
	if batch == nil && *builtLive && run.liveBacklog {
		// A media recorrida de una diferencia grande (después de una pausa larga): la parte siguiente se arma en cuanto
		// salió la anterior, sin esperar otro ciclo.
		*builtLive = false
	}
	if batch == nil && !*builtLive {
		*builtLive = true
		run.liveBacklog = false
		count, err := service.engine.BuildLive(ctx, service.license.ServerID(), service.startupCheckpoint)
		if err != nil {
			service.logger.Warn("cloud_sync_build_failed", "stream", contract.StreamLive, "reason", err.Error())
			return false, nil
		}
		service.startupCheckpoint = false
		if count == 0 {
			// Sin lotes (nada nuevo, o una parte sin ningún registro que enviar): la siguiente, en otro ciclo.
			return false, nil
		}
		if state, err := service.engine.State(ctx); err != nil {
			service.logger.Warn("cloud_sync_state_failed", "reason", err.Error())
		} else {
			run.liveBacklog = state.LiveBacklog
		}
		if batch, err = service.engine.Pending(ctx, contract.StreamLive); err != nil {
			service.logger.Warn("cloud_sync_pending_failed", "stream", contract.StreamLive, "reason", err.Error())
			return false, &outcome{wait: service.options.Interval}
		}
	}
	if batch == nil {
		return false, nil
	}
	return service.sendBatch(ctx, run, batch, builtLive)
}

// sendNextHistory envía el siguiente lote de la carga inicial (armándolo si hace falta).
func (service *Service) sendNextHistory(ctx context.Context, run *cycleRun, builtLive *bool) (bool, *outcome) {
	if service.streamStopped(run, contract.StreamHistory) {
		return false, nil
	}
	batch, err := service.engine.Pending(ctx, contract.StreamHistory)
	if err != nil {
		service.logger.Warn("cloud_sync_pending_failed", "stream", contract.StreamHistory, "reason", err.Error())
		return false, &outcome{wait: service.options.Interval}
	}
	if batch == nil {
		if wait, stop := service.ensureLegacyList(ctx, run); stop {
			return false, &outcome{wait: wait}
		}
		built, err := service.engine.BuildHistory(ctx)
		if err != nil {
			service.logger.Warn("cloud_sync_build_failed", "stream", contract.StreamHistory, "reason", err.Error())
			return false, nil
		}
		if !built {
			return false, nil
		}
		if batch, err = service.engine.Pending(ctx, contract.StreamHistory); err != nil {
			service.logger.Warn("cloud_sync_pending_failed", "stream", contract.StreamHistory, "reason", err.Error())
			return false, &outcome{wait: service.options.Interval}
		}
	}
	if batch == nil {
		return false, nil
	}
	return service.sendBatch(ctx, run, batch, builtLive)
}

// ensureLegacyList: la carga inicial de una época usa data.legacy_batches_complete consultada en esa misma época (guía
// 5: «antes de armar la carga inicial, consultar el estado»). Si la última lista guardada es de otra (una época nueva
// dentro del mismo proceso: sequence_gap, la importación del historial, soporte), se consulta GET /status antes de armar.
// Devuelve stop si el ciclo termina (GET /status falló).
func (service *Service) ensureLegacyList(ctx context.Context, run *cycleRun) (time.Duration, bool) {
	state, err := service.engine.State(ctx)
	if err != nil {
		service.logger.Warn("cloud_sync_state_failed", "reason", err.Error())
		return service.options.Interval, true
	}
	if !state.Linked || state.HistoryComplete || state.Epoch == service.legacyEpoch {
		return 0, false
	}
	return service.checkCloudStatus(ctx, run, state.Epoch)
}

// streamStopped: el flujo está detenido (sequence_conflict o batch_id_conflict, guardado) o por un error del programa
// en este proceso.
func (service *Service) streamStopped(run *cycleRun, stream string) bool {
	code := run.state.LiveStoppedCode
	if stream == contract.StreamHistory {
		code = run.state.HistoryStoppedCode
	}
	if code != "" {
		return true
	}
	_, stopped := service.programStopOf(stream)
	return stopped
}

// sendBatch envía un lote (con su firma y su gzip en este intento) y aplica la respuesta.
func (service *Service) sendBatch(ctx context.Context, run *cycleRun, batch *Batch, builtLive *bool) (bool, *outcome) {
	response, err := run.api.SendBatch(ctx, batch.Body)
	if err != nil {
		out := service.react(ctx, run, err, batch)
		if out.resume {
			// Se dividió el lote o empezó una época nueva: se sigue enviando, y live se vuelve a armar.
			*builtLive = false
			return true, nil
		}
		return false, &out
	}
	// El resultado de los cortes del lote se anota y, si cambió, se guarda enseguida, antes de sacar el lote de la cola
	// (revisión N2, R-2): una vez fuera, la nube no vuelve a mandar ese resultado, así que un fallo del guardado del final
	// del ciclo o una caída no deben perder un mismatch. Si Accepted falla, el lote se reenvía y la nube responde lo que
	// ya comparó (contrato 12.4), que no cambia nada.
	service.noteCheckpoints(ctx, run, batch, response.Checkpoints)
	// Engine.Accepted también anota la «Última sincronización» (last_accepted_at, en la misma transacción que saca el
	// lote de la cola).
	if err := service.engine.Accepted(ctx, batch); err != nil {
		// La nube ya lo tiene; sin poder anotarlo, el lote se reenvía después y la nube responde duplicate.
		service.logger.Warn("cloud_sync_accept_failed", "stream", batch.Stream, "sequence", batch.Sequence, "reason", err.Error())
		return false, &outcome{wait: service.options.Interval}
	}
	run.state.RetryAttempts = 0
	run.state.PausedUntil = nil
	run.state.PauseReason = ""
	run.state.LastErrorCode = ""
	run.state.LastErrorMessage = ""
	run.state.LastErrorAt = nil
	service.noteContact(run, response.Cloud, response.Clock, &response.Data)
	// La lista de lotes completos se guarda tal como viene, también vacía (un lote que dejó de estar completo, por
	// ejemplo, porque se reemplazó); solo si la respuesta no la trae se conserva la anterior.
	if response.Data.LegacyBatchesComplete != nil {
		if err := service.engine.SetLegacyComplete(ctx, response.Data.LegacyBatchesComplete); err != nil {
			service.logger.Warn("cloud_sync_legacy_complete_failed", "reason", err.Error())
		} else {
			service.legacyEpoch = batch.Epoch
		}
	}
	service.logBatchResult(batch, response)
	if batch.Complete {
		// La carga inicial se cerró: el corte posterior a ella sale por live (Engine.Accepted lo dejó pendiente), así que
		// live se vuelve a armar en este mismo ciclo.
		*builtLive = false
	}
	return true, nil
}

// logBatchResult deja en la bitácora lo que la nube dijo del lote: con un mismatch se sigue enviando (soporte ve la
// alerta en la nube); cuarentena o columnas descartadas son un error del programa. La línea cloud_batch_accepted lleva
// siempre quarantined y excluded_columns_dropped, también en cero (etapa N2: la prueba contra la nube real los revisa
// en cada lote).
func (service *Service) logBatchResult(batch *Batch, response *client.BatchResponse) {
	service.logger.Info("cloud_batch_accepted", "stream", batch.Stream, "sequence", batch.Sequence,
		"records", batch.RecordCount, "duplicate", response.Duplicate, "applied", response.Records.Applied,
		"quarantined", response.Records.Quarantined, "excluded_columns_dropped", response.Records.ExcludedColumnsDropped)
	if response.Records.Quarantined > 0 || response.Records.ExcludedColumnsDropped > 0 {
		service.logger.Error("cloud_batch_records_rejected", "stream", batch.Stream, "sequence", batch.Sequence,
			"quarantined", response.Records.Quarantined, "excluded_columns_dropped", response.Records.ExcludedColumnsDropped)
	}
	for _, checkpoint := range response.Checkpoints {
		if checkpoint.Result == "mismatch" {
			service.logger.Error("cloud_checkpoint_mismatch", "checkpoint_id", checkpoint.ID, "stream", batch.Stream,
				"sequence", batch.Sequence)
		}
	}
}

// Resultados de un corte de control (contrato 12.4) que se guardan en el estado: los que dicen si cuadró.
const (
	CheckpointMatch    = "match"
	CheckpointMismatch = "mismatch"
)

// noteCheckpoints guarda en el estado el último corte de control comparado de la respuesta 200 de un lote (etapa N2,
// N2-D3; contrato 8.7 y 12.4), con la época del lote. Recorre la lista «checkpoints» en su orden:
//
//   - «not_compared» no cambia nada;
//   - «mismatch» reemplaza siempre al resultado guardado;
//   - «match» reemplaza a un «match» o a nada, pero no a un «mismatch» de la misma época (revisión N2, R-1, decisión del
//     coordinador): los cortes no cubren las mismas tablas (el del historial anterior, el posterior a la carga, el
//     diario), y dentro de una época lo perdido no se vuelve a enviar, así que un «mismatch» no se corrige solo. Lo quita
//     el primer resultado de una época posterior (la época nueva que pide soporte, una restauración), o vincular o
//     desconectar, que vacían el estado.
//
// El mismo corte con el mismo resultado en la misma época (un lote repetido: la nube responde lo que ya había comparado)
// conserva su hora. Un id que no es un UUID en minúsculas, un resultado desconocido o un lote sin época válida no se
// guardan (la nube o el lote no cumplirían el contrato): queda en la bitácora. Si el corte cambió, el estado del ciclo se
// guarda enseguida (R-2), en la transacción corta de store.Save, con lock_timeout y sin candado consultivo; si ese
// guardado falla, queda en la bitácora y el del final del ciclo lo vuelve a intentar.
func (service *Service) noteCheckpoints(ctx context.Context, run *cycleRun, batch *Batch, checkpoints []client.Checkpoint) {
	changed := false
	for _, checkpoint := range checkpoints {
		switch checkpoint.Result {
		case CheckpointMatch, CheckpointMismatch:
		case "not_compared":
			continue
		default:
			service.logger.Warn("cloud_checkpoint_result_unknown", "checkpoint_id", checkpoint.ID, "result", checkpoint.Result,
				"stream", batch.Stream, "sequence", batch.Sequence)
			continue
		}
		if !contract.IsUUID(checkpoint.ID) {
			service.logger.Warn("cloud_checkpoint_id_invalid", "result", checkpoint.Result, "stream", batch.Stream,
				"sequence", batch.Sequence)
			continue
		}
		if !contract.ValidDataEpoch(batch.Epoch) {
			service.logger.Error("cloud_checkpoint_epoch_invalid", "checkpoint_id", checkpoint.ID, "stream", batch.Stream,
				"sequence", batch.Sequence)
			continue
		}
		stored := run.state
		sameEpoch := stored.CheckpointResult != "" && stored.CheckpointEpoch == batch.Epoch
		if sameEpoch && stored.CheckpointID == checkpoint.ID && stored.CheckpointResult == checkpoint.Result &&
			stored.CheckpointAt != nil {
			continue
		}
		if sameEpoch && stored.CheckpointResult == CheckpointMismatch && checkpoint.Result == CheckpointMatch {
			service.logger.Info("cloud_checkpoint_mismatch_kept", "checkpoint_id", checkpoint.ID,
				"mismatch_checkpoint_id", stored.CheckpointID, "stream", batch.Stream, "sequence", batch.Sequence)
			continue
		}
		now := service.now()
		run.state.CheckpointID = checkpoint.ID
		run.state.CheckpointResult = checkpoint.Result
		run.state.CheckpointAt = &now
		run.state.CheckpointEpoch = batch.Epoch
		changed = true
	}
	if !changed {
		return
	}
	run.dirty = true
	if err := service.store.Save(ctx, run.state); err != nil {
		service.logger.Warn("cloud_sync_state_not_saved", "reason", err.Error(), "after", "checkpoint")
	}
}

// noteContact guarda lo que dijo la nube en una respuesta 200: el objeto «cloud», el aviso de hora y, si viene,
// data.quarantined_records.
func (service *Service) noteContact(run *cycleRun, cloud client.Cloud, clock contract.Clock, data *client.Data) {
	now := service.now()
	run.state.LastContactAt = &now
	if raw, err := json.Marshal(cloud); err == nil {
		run.state.Cloud = raw
	}
	if clock.Warning && !run.state.ClockWarning {
		service.logger.Warn("cloud_clock_warning", "skew_seconds", clock.SkewSeconds)
	}
	run.state.ClockWarning = clock.Warning
	if data != nil {
		if data.QuarantinedRecords > 0 && data.QuarantinedRecords != run.state.QuarantinedRecords {
			service.logger.Error("cloud_quarantined_records", "count", data.QuarantinedRecords)
		}
		run.state.QuarantinedRecords = data.QuarantinedRecords
	}
	run.dirty = true
}

// noteError anota el último error para el estado.
func (service *Service) noteError(run *cycleRun, code, message string) {
	now := service.now()
	run.state.LastErrorCode = code
	run.state.LastErrorMessage = message
	run.state.LastErrorAt = &now
	run.dirty = true
}

// keepLinkFile mantiene el archivo de la vinculación de fuera de la base igual a la de la base.
func (service *Service) keepLinkFile(state EngineState) {
	path := service.options.LinkFile
	if path == "" || !state.Linked {
		return
	}
	expected := linkRecord{CloudURL: state.CloudURL, LinkID: state.Link.LinkID, ServerID: service.license.ServerID()}
	if current, found := readLinkFile(path); found && current == expected {
		return
	}
	if err := writeLinkFile(path, expected); err != nil {
		service.logger.Warn("cloud_link_file_not_saved", "reason", err.Error())
	}
}
