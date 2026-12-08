package engine

// El estado del envío (app.cloud_state), la vinculación y la época (guía 4.7 y 6; contrato 11).

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/epoch"
)

// Motivos con que empieza una época (State.EpochReason). NewEpoch guarda el que le dan.
const (
	// ReasonLink: la primera época de una vinculación.
	ReasonLink = "link"
	// ReasonRestore: la época calculada ya no es la guardada (se restauró un respaldo, se reinstaló PostgreSQL o la
	// importación del historial cambió la semilla).
	ReasonRestore = "epoch_changed"
)

// State es lo que necesitan el trabajo de envío y las rutas (guía 1.3; especificación §7).
type State struct {
	// Linked dice si hay una vinculación vigente.
	Linked bool
	// CloudURL es la dirección guardada (termina en /api/v1), vacía si no hay.
	CloudURL string
	// Link es la vinculación vigente (cero si no hay).
	Link LinkInfo
	// Epoch es la época guardada (la última calculada); vacía antes del primer cálculo.
	Epoch string
	// EpochStartedAt y EpochReason dicen cuándo y por qué empezó la época vigente de la vinculación.
	EpochStartedAt time.Time
	EpochReason    string
	// LiveNextSequence y HistoryNextSequence son la secuencia del siguiente lote de cada flujo.
	LiveNextSequence    int64
	HistoryNextSequence int64
	// History es el avance de la carga inicial de la época.
	History HistoryProgress
	// PendingLive y PendingHistory son los lotes en la cola de la época vigente, por flujo.
	PendingLive    int
	PendingHistory int
	// OutboxRows son los renglones de la tabla de salida (los pendientes de leer y los de lotes sin 200).
	OutboxRows int64
	// LastAcceptedAt es la hora del último 200 («Última sincronización»); cero si no hubo.
	LastAcceptedAt time.Time
	// LastCheckpointAt es la hora del último corte armado; cero si no hubo.
	LastCheckpointAt time.Time
	// CheckpointAfterHistory dice si el corte posterior a la carga inicial está pendiente de armarse.
	CheckpointAfterHistory bool
	// OpenAccountsVersion es la versión de la última foto de las cuentas abiertas.
	OpenAccountsVersion int64
	// LegacyBatchesComplete es data.legacy_batches_complete de la última respuesta guardada.
	LegacyBatchesComplete []string
	// LiveBacklog dice que se está recorriendo por partes una diferencia grande (después de una pausa larga): quedan
	// cambios por armar aunque no haya lotes live pendientes, así que conviene volver a armar en cuanto salgan.
	LiveBacklog bool
	// Transactions son las transacciones abiertas de la base (aviso de transacción larga, guía 4.2).
	Transactions OpenTransactions
}

// HistoryProgress es el avance de la carga inicial (contrato 8.2).
type HistoryProgress struct {
	// StartedAt es cuándo empezó (cero si no hay carga en esta época).
	StartedAt time.Time
	// Source es el tipo que se está leyendo (vacío al empezar y al terminar).
	Source string
	// SentRecords son los registros armados hasta ahora; TotalRecords, el total aproximado (0 si no se ha calculado).
	SentRecords  int64
	TotalRecords int64
	// LastPageAt es cuándo se armó el lote con complete: true; CompletedAt, cuándo recibió su 200.
	LastPageAt  time.Time
	CompletedAt time.Time
	// Complete dice si la carga ya terminó (el 200 del lote con complete: true).
	Complete bool
	// MultiPage son los tipos que se leyeron en más de una transacción.
	MultiPage []string
}

// OpenTransactions son las transacciones abiertas más viejas de la base, sin contar la del motor (pg_stat_activity,
// que muestra las sesiones del mismo usuario sin permisos especiales). Una transacción abierta mucho tiempo solo
// retrasa sus propios renglones de salida: los demás siguen saliendo.
type OpenTransactions struct {
	// OldestStartedAt es el inicio de la transacción abierta más vieja (cero si no hay).
	OldestStartedAt time.Time
	// OldestWriterStartedAt es el inicio de la más vieja que ya escribió algo (tiene xid): solo una así puede tener
	// renglones de salida sin confirmar. Cero si no hay.
	OldestWriterStartedAt time.Time
}

// stateRow es la fila del estado tal como la lee el motor.
type stateRow struct {
	cloudURL               *string
	linkID                 *string
	branchName             *string
	accountName            *string
	linkedAt               *time.Time
	epoch                  *string
	previousSnapshot       *string
	historyStartedAt       *time.Time
	historyTable           *string
	historyAfter           []byte
	historySent            int64
	historyCompletedAt     *time.Time
	liveNextSequence       int64
	historyNextSequence    int64
	legacyComplete         []string
	epochStartedAt         *time.Time
	epochReason            *string
	historyTotal           *int64
	historyMultiPage       []string
	historyLastPageAt      *time.Time
	checkpointAfterHistory bool
	lastCheckpointAt       *time.Time
	openAccountsVersion    int64
	openAccountsHash       *string
	lastAcceptedAt         *time.Time
	// liveTarget y liveTargetAfter son el recorrido por partes de una diferencia grande (sección «Fase G» de la 0033):
	// la instantánea objetivo y la última posición ya armada; nil fuera de un recorrido.
	liveTarget      *string
	liveTargetAfter *int64
}

const stateColumns = `cloud_url, link_id::text, branch_name, account_name, linked_at, epoch, previous_snapshot::text,
    history_started_at, history_table, history_after::text, history_sent_records, history_completed_at,
    live_next_sequence, history_next_sequence, legacy_batches_complete, epoch_started_at, epoch_reason,
    history_total_records, history_multi_page, history_last_page_at, checkpoint_after_history, last_checkpoint_at,
    open_accounts_version, open_accounts_hash, last_accepted_at, live_target_snapshot::text, live_target_after`

// loadState lee la fila del estado (FOR UPDATE si lock).
func loadState(ctx context.Context, tx pgx.Tx, lock bool) (*stateRow, error) {
	sql := "SELECT " + stateColumns + " FROM app.cloud_state"
	if lock {
		sql += " FOR UPDATE"
	}
	var row stateRow
	var after *string
	err := tx.QueryRow(ctx, sql).Scan(&row.cloudURL, &row.linkID, &row.branchName, &row.accountName, &row.linkedAt,
		&row.epoch, &row.previousSnapshot, &row.historyStartedAt, &row.historyTable, &after, &row.historySent,
		&row.historyCompletedAt, &row.liveNextSequence, &row.historyNextSequence, &row.legacyComplete,
		&row.epochStartedAt, &row.epochReason, &row.historyTotal, &row.historyMultiPage, &row.historyLastPageAt,
		&row.checkpointAfterHistory, &row.lastCheckpointAt, &row.openAccountsVersion, &row.openAccountsHash,
		&row.lastAcceptedAt, &row.liveTarget, &row.liveTargetAfter)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("falta la fila del estado del envío a la nube (app.cloud_state)")
	}
	if err != nil {
		return nil, err
	}
	if after != nil {
		row.historyAfter = []byte(*after)
	}
	return &row, nil
}

func (row *stateRow) linked() bool {
	return row.linkID != nil
}

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func instant(value *time.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.UTC()
}

// historyCursor es la posición guardada de la carga (history_after): las partes de la llave como texto.
func (row *stateRow) historyCursor() ([]string, error) {
	if row.historyAfter == nil {
		return nil, nil
	}
	var cursor []string
	if err := json.Unmarshal(row.historyAfter, &cursor); err != nil {
		return nil, err
	}
	return cursor, nil
}

// State lee el estado en una transacción de solo lectura.
func (e *Engine) State(ctx context.Context) (State, error) {
	var state State
	err := e.readTx(ctx, func(tx pgx.Tx) error {
		row, err := loadState(ctx, tx, false)
		if err != nil {
			return err
		}
		state = State{
			Linked:              row.linked(),
			CloudURL:            text(row.cloudURL),
			Epoch:               text(row.epoch),
			EpochStartedAt:      instant(row.epochStartedAt),
			EpochReason:         text(row.epochReason),
			LiveNextSequence:    row.liveNextSequence,
			HistoryNextSequence: row.historyNextSequence,
			History: HistoryProgress{
				StartedAt:   instant(row.historyStartedAt),
				Source:      text(row.historyTable),
				SentRecords: row.historySent,
				LastPageAt:  instant(row.historyLastPageAt),
				CompletedAt: instant(row.historyCompletedAt),
				Complete:    row.historyCompletedAt != nil,
				MultiPage:   row.historyMultiPage,
			},
			LastAcceptedAt:         instant(row.lastAcceptedAt),
			LastCheckpointAt:       instant(row.lastCheckpointAt),
			CheckpointAfterHistory: row.checkpointAfterHistory,
			OpenAccountsVersion:    row.openAccountsVersion,
			LegacyBatchesComplete:  row.legacyComplete,
			LiveBacklog:            row.liveTarget != nil,
		}
		if row.historyTotal != nil {
			state.History.TotalRecords = *row.historyTotal
		}
		if row.linked() {
			state.Link = LinkInfo{LinkID: text(row.linkID), BranchName: text(row.branchName),
				AccountName: text(row.accountName), LinkedAt: instant(row.linkedAt)}
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE stream = 'live')::int,
                count(*) FILTER (WHERE stream = 'history')::int
            FROM app.cloud_batches WHERE epoch = $1`, state.Epoch).Scan(&state.PendingLive, &state.PendingHistory); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM app.cloud_outbox").Scan(&state.OutboxRows); err != nil {
			return err
		}
		var oldest, oldestWriter *time.Time
		if err := tx.QueryRow(ctx, `SELECT min(xact_start), min(xact_start) FILTER (WHERE backend_xid IS NOT NULL)
            FROM pg_stat_activity
            WHERE datname = current_database() AND backend_type = 'client backend' AND pid <> pg_backend_pid()
              AND xact_start IS NOT NULL`).Scan(&oldest, &oldestWriter); err != nil {
			return err
		}
		state.Transactions = OpenTransactions{OldestStartedAt: instant(oldest), OldestWriterStartedAt: instant(oldestWriter)}
		return nil
	})
	return state, err
}

// epochStart dice cómo empieza una época (startEpoch).
type epochStart struct {
	// reason se guarda en epoch_reason.
	reason string
	// renewSeed pone una semilla nueva antes de calcular la época (época nueva a propósito).
	renewSeed bool
	// onlyIfChanged empieza la época solo si la calculada no es la guardada (CheckEpoch).
	onlyIfChanged bool
	// link, si no es nil, guarda una vinculación nueva (Link).
	link *linkChange
	// avoid es una época que no debe resultar (la que la nube ya tiene de este mismo par, data.epoch al vincular): si
	// la calculada es esa, se pone una semilla nueva en la misma transacción y la época empieza con avoidReason.
	avoid       string
	avoidReason string
}

// linkChange es lo que guarda Link.
type linkChange struct {
	baseURL        string
	info           LinkInfo
	legacyComplete []string
}

// startEpoch empieza una época (guía 6, sugerencia 4): en una sola transacción REPEATABLE READ fija S0 (su
// instantánea), calcula la época en ella, descarta los lotes pendientes, borra lo que S0 ve de la tabla de salida (lo
// cubre la carga inicial; después de una restauración, esos renglones traen un xid de la base anterior), guarda S0
// como la instantánea anterior de live, regresa las dos secuencias a 1, deja cualquier recorrido por partes y empieza la
// carga inicial desde cero. Los renglones de las transacciones que todavía no confirman no se ven, no se borran y salen
// después por live. Si la instalación no está vinculada (y no se está vinculando), solo guarda la época calculada.
//
// Devuelve si empezó una época de la vinculación y si la empezó con una semilla nueva porque la calculada era
// start.avoid.
func (e *Engine) startEpoch(ctx context.Context, start epochStart) (bool, bool, error) {
	for attempt := 0; ; attempt++ {
		started, avoided, err := e.startEpochOnce(ctx, start)
		if err != nil && isSerializationFailure(err) && attempt < serializationRetries {
			continue
		}
		return started, avoided, err
	}
}

func (e *Engine) startEpochOnce(ctx context.Context, start epochStart) (bool, bool, error) {
	tx, err := e.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return false, false, err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '"+lockTimeout+"'"); err != nil {
		return false, false, err
	}
	// La primera consulta fija la instantánea de la transacción: S0.
	var s0 string
	if err := tx.QueryRow(ctx, "SELECT pg_current_snapshot()::text").Scan(&s0); err != nil {
		return false, false, err
	}
	row, err := loadState(ctx, tx, false)
	if err != nil {
		return false, false, err
	}
	if start.renewSeed {
		if err := epoch.RenewSeed(ctx, tx); err != nil {
			return false, false, err
		}
	}
	current, err := epoch.Compute(ctx, tx)
	if err != nil {
		return false, false, err
	}
	if start.onlyIfChanged && current == text(row.epoch) {
		return false, false, tx.Commit(ctx)
	}
	now := e.clock()
	if start.link == nil && !row.linked() {
		// Sin vinculación no hay nada que enviar: solo se guarda la época calculada. Al vincular empieza la primera.
		if _, err := tx.Exec(ctx, "UPDATE app.cloud_state SET epoch = $1, updated_at = now()", current); err != nil {
			return false, false, err
		}
		return false, false, tx.Commit(ctx)
	}
	// La nube ya tiene esta época de este mismo par (contrato 5.5 y 5.7): empezar en ella con las secuencias en 1 haría
	// que sus lotes chocaran con los que ya aceptó (sequence_conflict). La salida segura es otra época, y se decide aquí,
	// en la misma transacción que empieza la de la vinculación: no queda ningún momento en que la base tenga la época de
	// la nube con las secuencias en 1 (hallazgo R1 del revisor 1).
	reason, avoided := start.reason, false
	if start.avoid != "" && current == start.avoid {
		if err := epoch.RenewSeed(ctx, tx); err != nil {
			return false, false, err
		}
		if current, err = epoch.Compute(ctx, tx); err != nil {
			return false, false, err
		}
		if current == start.avoid {
			return false, false, errors.New("la semilla nueva dio la misma época")
		}
		reason, avoided = start.avoidReason, true
	}
	if start.link != nil {
		complete := normalizeIDs(start.link.legacyComplete)
		if _, err := tx.Exec(ctx, `UPDATE app.cloud_state SET cloud_url = $1, link_id = $2::uuid, branch_name = $3,
                account_name = $4, linked_at = $5, legacy_batches_complete = $6, last_accepted_at = NULL`,
			start.link.baseURL, start.link.info.LinkID, start.link.info.BranchName, start.link.info.AccountName,
			start.link.info.LinkedAt.UTC(), complete); err != nil {
			return false, false, err
		}
	}
	if _, err := tx.Exec(ctx, "DELETE FROM app.cloud_batches"); err != nil {
		return false, false, err
	}
	// En REPEATABLE READ este DELETE ve exactamente lo que ve S0.
	if _, err := tx.Exec(ctx, "DELETE FROM app.cloud_outbox"); err != nil {
		return false, false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE app.cloud_state SET epoch = $1, epoch_started_at = $2, epoch_reason = $3,
            previous_snapshot = $4::pg_snapshot, live_target_snapshot = NULL, live_target_after = NULL,
            live_next_sequence = 1, history_next_sequence = 1,
            history_started_at = $2, history_table = NULL, history_after = NULL, history_sent_records = 0,
            history_total_records = NULL, history_multi_page = '{}', history_last_page_at = NULL,
            history_completed_at = NULL, checkpoint_after_history = false, open_accounts_hash = NULL,
            updated_at = now()`, current, now, reason, s0); err != nil {
		return false, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, false, err
	}
	e.rowSize = map[string]int{}
	e.logger.Info("envío a la nube: época nueva", "epoch", current, "reason", reason, "previous", text(row.epoch))
	return true, avoided, nil
}

// normalizeIDs ordena y quita repetidos y vacíos de una lista de identificadores.
func normalizeIDs(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != "" {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// ReasonRelinkSameEpoch: al vincular, la nube ya tenía la época calculada de este mismo par (contrato 5.5): la época
// de la vinculación empezó con una semilla nueva (contrato 5.7).
const ReasonRelinkSameEpoch = "relink_same_epoch"

// Link guarda la vinculación y la dirección, y empieza la primera época de esa vinculación: S0, vaciar la salida,
// secuencias en 1 y la carga inicial desde cero. legacyComplete es data.legacy_batches_complete de la respuesta y
// cloudEpoch, data.epoch (vacío si no viene): si la época calculada es esa (el mismo par vuelve a su sucursal y la
// nube conserva sus secuencias), en la misma transacción se pone una semilla nueva y la época empieza con el motivo
// ReasonRelinkSameEpoch (contrato 5.7). Devuelve si fue así.
func (e *Engine) Link(ctx context.Context, baseURL string, link LinkInfo, legacyComplete []string, cloudEpoch string) (bool, error) {
	if !contract.IsUUID(link.LinkID) {
		return false, errors.New("la vinculación no trae un link_id válido")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	_, renewed, err := e.startEpoch(ctx, epochStart{reason: ReasonLink,
		link:  &linkChange{baseURL: baseURL, info: link, legacyComplete: legacyComplete},
		avoid: cloudEpoch, avoidReason: ReasonRelinkSameEpoch})
	return renewed, err
}

// Unlink borra la vinculación, descarta los lotes pendientes y vacía la salida. Conserva la dirección y la época
// calculada.
func (e *Engine) Unlink(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.writeTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT 1 FROM app.cloud_state FOR UPDATE"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM app.cloud_batches"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM app.cloud_outbox"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE app.cloud_state SET link_id = NULL, branch_name = NULL, account_name = NULL,
                linked_at = NULL, legacy_batches_complete = '{}', epoch_started_at = NULL, epoch_reason = NULL,
                previous_snapshot = NULL, live_target_snapshot = NULL, live_target_after = NULL, live_next_sequence = 1, history_next_sequence = 1, history_started_at = NULL,
                history_table = NULL, history_after = NULL, history_sent_records = 0, history_total_records = NULL,
                history_multi_page = '{}', history_last_page_at = NULL, history_completed_at = NULL,
                checkpoint_after_history = false, open_accounts_hash = NULL, updated_at = now()`)
		return err
	})
}

// SetLegacyComplete guarda data.legacy_batches_complete de la última respuesta (para el paso 6 de la carga inicial).
func (e *Engine) SetLegacyComplete(ctx context.Context, ids []string) error {
	return e.writeTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app.cloud_state SET legacy_batches_complete = $1, updated_at = now()
            WHERE legacy_batches_complete IS DISTINCT FROM $1`, normalizeIDs(ids))
		return err
	})
}

// CheckEpoch calcula la época y, si no es la guardada, empieza la nueva (descarta pendientes, secuencias en 1, S0,
// vaciar lo que S0 ve y la carga inicial completa). Se llama al arrancar y antes de armar lotes; BuildLive y
// BuildHistory además la comprueban en la instantánea del armado. Sin vinculación solo guarda la calculada.
func (e *Engine) CheckEpoch(ctx context.Context) (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	changed, _, err := e.startEpoch(ctx, epochStart{reason: ReasonRestore, onlyIfChanged: true})
	return changed, err
}

// NewEpoch empieza una época nueva a propósito: una semilla nueva y lo mismo que CheckEpoch (sequence_gap sin los
// lotes que faltan, o sequence_conflict por indicación de soporte). reason se guarda en el estado.
func (e *Engine) NewEpoch(ctx context.Context, reason string) error {
	if reason == "" {
		reason = "new_epoch"
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	_, _, err := e.startEpoch(ctx, epochStart{reason: reason, renewSeed: true})
	return err
}

// PurgeUnlinked vacía la tabla de salida mientras no hay vinculación (sugerencia 2). Borra los renglones confirmados
// (un DELETE, nunca TRUNCATE: no detiene a los disparadores de las ventas); los de transacciones abiertas quedan para
// el ciclo siguiente. Con vinculación no hace nada.
func (e *Engine) PurgeUnlinked(ctx context.Context) error {
	return e.writeTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM app.cloud_outbox
            WHERE NOT EXISTS (SELECT FROM app.cloud_state WHERE link_id IS NOT NULL)`)
		if err == nil && tag.RowsAffected() > 0 {
			e.logger.Debug("envío a la nube: tabla de salida vaciada sin vinculación", "rows", tag.RowsAffected())
		}
		return err
	})
}
