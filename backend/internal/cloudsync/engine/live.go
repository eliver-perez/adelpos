package engine

// El flujo live: la lectura de la tabla de salida por diferencia de instantáneas (guía 4.2 y 4.3; especificación §4.1).
//
//  1. Una transacción REPEATABLE READ READ ONLY toma su instantánea S (pg_current_snapshot()) y lee los renglones de
//     salida visibles en S que no lo eran en la instantánea anterior. Cada transacción confirmada se vuelve visible
//     en exactamente una de las instantáneas sucesivas, así que sus renglones salen exactamente una vez; una
//     deshecha nunca es visible.
//  2. En esa misma transacción se arma cada registro con el serializador de lista blanca (los que ya no existen,
//     deleted: true sin data), la foto de las cuentas abiertas si cambió y el corte que toque, al final.
//  3. En otra transacción se guardan juntos los lotes y S como la nueva instantánea anterior. Si el programa se
//     detiene antes, el siguiente ciclo vuelve a leer desde la misma instantánea anterior.
//  4. Con el 200 de un lote se borran sus renglones de salida (Accepted), no «hasta su posición».

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/epoch"
)

// diffSQL son los renglones de salida visibles en la instantánea de la transacción y no en la anterior ($1).
const diffSQL = `SELECT position, record_type, record_id
    FROM app.cloud_outbox
    WHERE xid >= pg_snapshot_xmin($1::pg_snapshot)
      AND NOT pg_visible_in_snapshot(xid, $1::pg_snapshot)
    ORDER BY position`

// moneyTypes son las cuatro tablas que todo corte trae con sus sumas (contrato 12.3): no se piden como conteo.
var moneyTypes = map[string]bool{"sales_recognitions": true, "payments": true, "payment_refunds": true, "cash_movements": true}

// Tipos de corte (para el registro del motor).
const (
	checkpointAfterHistory = "after_history"
	checkpointStartup      = "startup"
	checkpointDaily        = "daily"
)

// changed es un registro con uno o más renglones de salida en una lectura.
type changed struct {
	recordType  string
	id          string
	maxPosition int64
	positions   []int64
}

// builtBatch es un lote ya armado, listo para guardarse.
type builtBatch struct {
	sequence  int64
	batchID   string
	body      []byte
	positions []int64
	count     int
	complete  bool
}

// livePlan es lo que armó una lectura live, para guardarse en otra transacción.
type livePlan struct {
	epochChanged bool
	// Lo leído del estado (para comprobar que no cambió al guardar).
	epoch        string
	previous     string
	nextSequence int64
	// snapshot es S, la nueva instantánea anterior.
	snapshot string
	batches  []builtBatch
	// orphans son posiciones leídas que no produjeron registro y no quedaron en ningún lote: se borran al guardar.
	orphans []int64
	// photo es la versión y la huella de la foto de las cuentas abiertas incluida (nil si no se incluyó).
	photoVersion int64
	photoHash    *string
	// checkpointAt es el taken_at del corte incluido (cero si no hubo); afterHistory, si fue el posterior a la carga.
	checkpointAt   time.Time
	checkpointKind string
	// evaluated dice que se evaluó el corte (para consumir el de arranque al guardar).
	evaluated bool
}

// BuildLive, si no hay lotes live pendientes, lee la diferencia de instantáneas, arma los registros en esa misma
// instantánea (con open_accounts y el corte que toque) y guarda los lotes y la instantánea nueva en otra transacción.
// startup=true en el primer ciclo después de arrancar: pide el corte de arranque, que se evalúa en el primer armado que
// se guarda. Devuelve cuántos lotes guardó.
func (e *Engine) BuildLive(ctx context.Context, serverID string, startup bool) (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if startup {
		e.startup = true
	}
	var plan *livePlan
	err := e.readTx(ctx, func(tx pgx.Tx) error {
		var err error
		plan, err = e.readLive(ctx, tx, serverID)
		return err
	})
	if err != nil || plan == nil {
		return 0, err
	}
	if plan.epochChanged {
		_, err := e.startEpoch(ctx, epochStart{reason: ReasonRestore, onlyIfChanged: true})
		return 0, err
	}
	saved, err := e.saveLive(ctx, plan)
	if err != nil || !saved {
		return 0, err
	}
	if plan.evaluated {
		e.startup = false
	}
	if plan.checkpointKind != "" {
		e.logger.Info("envío a la nube: corte de control armado", "kind", plan.checkpointKind)
	}
	return len(plan.batches), nil
}

// readLive es el paso 1 y 2, en la transacción REPEATABLE READ READ ONLY del envío. Devuelve nil si no hay nada que
// hacer (sin vinculación, con lotes live pendientes o sin cambios).
func (e *Engine) readLive(ctx context.Context, tx pgx.Tx, serverID string) (*livePlan, error) {
	row, err := loadState(ctx, tx, false)
	if err != nil {
		return nil, err
	}
	if !row.linked() || row.previousSnapshot == nil || row.epoch == nil {
		return nil, nil
	}
	var pending bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT FROM app.cloud_batches WHERE stream = 'live' AND epoch = $1)",
		*row.epoch).Scan(&pending); err != nil {
		return nil, err
	}
	if pending {
		return nil, nil
	}
	current, err := epoch.Compute(ctx, tx)
	if err != nil {
		return nil, err
	}
	if current != *row.epoch {
		return &livePlan{epochChanged: true}, nil
	}
	plan := &livePlan{epoch: *row.epoch, previous: *row.previousSnapshot, nextSequence: row.liveNextSequence}
	if err := tx.QueryRow(ctx, "SELECT pg_current_snapshot()::text").Scan(&plan.snapshot); err != nil {
		return nil, err
	}
	changes, err := readChanges(ctx, tx, plan.previous)
	if err != nil {
		return nil, err
	}
	records, used, err := e.changedRecords(ctx, tx, changes)
	if err != nil {
		return nil, err
	}
	now := e.clock()

	// La foto de las cuentas abiertas, si cambió desde la anterior (guía 12.2). Su versión crece con cada foto.
	photo, hash, err := e.records.OpenAccounts(ctx, tx, now)
	if err != nil {
		return nil, fmt.Errorf("open_accounts: %w", err)
	}
	if row.openAccountsHash == nil || hash != *row.openAccountsHash {
		photo.Version = row.openAccountsVersion + 1
		photo.Deleted = false
		plan.photoVersion = photo.Version
		plan.photoHash = &hash
		records = append(records, photo)
	}

	// El corte que toque, al final del último lote (contrato 12.3). Mientras la carga inicial no termina, ninguno.
	plan.evaluated = true
	if row.historyCompletedAt != nil {
		var countTypes []string
		lastAt := instant(row.lastCheckpointAt)
		switch {
		case row.checkpointAfterHistory:
			plan.checkpointKind = checkpointAfterHistory
			for _, name := range row.historyMultiPage {
				if !moneyTypes[name] {
					countTypes = append(countTypes, name)
				}
			}
		case e.startup && e.records.StartupCheckpointDue(lastAt, now):
			plan.checkpointKind = checkpointStartup
		default:
			due, err := e.records.DailyCheckpointDue(ctx, tx, serverID, lastAt, now)
			if err != nil {
				return nil, fmt.Errorf("corte diario: %w", err)
			}
			if due {
				plan.checkpointKind = checkpointDaily
			}
		}
		if plan.checkpointKind != "" {
			checkpoint, err := e.records.Checkpoint(ctx, tx, now, countTypes)
			if err != nil {
				return nil, fmt.Errorf("ledger_checkpoint: %w", err)
			}
			checkpoint.Version = 1
			checkpoint.Deleted = false
			plan.checkpointAt = now
			records = append(records, checkpoint)
		}
	}

	if len(changes) == 0 && len(records) == 0 {
		// Nada nuevo: la instantánea anterior sirve igual.
		return nil, nil
	}
	plan.batches, plan.orphans, err = e.liveBatches(records, used, changes, plan.epoch, plan.nextSequence, now)
	if err != nil {
		return nil, err
	}
	return plan, nil
}

// readChanges lee la diferencia de instantáneas y junta los renglones por registro, en el orden de su posición mayor.
func readChanges(ctx context.Context, tx pgx.Tx, previous string) ([]*changed, error) {
	rows, err := tx.Query(ctx, diffSQL, previous)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byKey := map[string]*changed{}
	var order []*changed
	for rows.Next() {
		var position int64
		var recordType, id string
		if err := rows.Scan(&position, &recordType, &id); err != nil {
			return nil, err
		}
		key := recordType + "\x00" + id
		entry := byKey[key]
		if entry == nil {
			entry = &changed{recordType: recordType, id: id}
			byKey[key] = entry
			order = append(order, entry)
		}
		entry.positions = append(entry.positions, position)
		entry.maxPosition = max(entry.maxPosition, position)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	slices.SortStableFunc(order, func(a, b *changed) int {
		switch {
		case a.maxPosition < b.maxPosition:
			return -1
		case a.maxPosition > b.maxPosition:
			return 1
		}
		return 0
	})
	return order, nil
}

// changedRecords arma, en la instantánea de tx, el registro de cada cambio (guía 4.3):
//
//   - un tipo que copia una tabla, con el serializador; versión = la posición mayor de sus renglones más 1 si el tipo
//     cambia, 1 si solo se agrega; si ya no existe y el tipo cambia, deleted: true sin data con esa misma versión;
//   - unit_cancellation con Records.UnitCancellations (versión 1);
//   - la identidad reservada de soporte, un tipo desconocido o un id que no cumple la regla de su tipo no producen
//     registro (sus renglones se borran igual con el lote).
//
// Devuelve los registros en el orden de los cambios y, por cada registro, la clave de su cambio.
func (e *Engine) changedRecords(ctx context.Context, tx pgx.Tx, changes []*changed) ([]contract.Record, map[string]bool, error) {
	byType := map[string][]string{}
	for _, change := range changes {
		byType[change.recordType] = append(byType[change.recordType], change.id)
	}
	found := map[string]contract.Record{}
	missing := map[string]bool{}
	for recordType, ids := range byType {
		if recordType == contract.TypeUnitCancellation {
			for start := 0; start < len(ids); start += e.limits.lookupChunk {
				chunk := ids[start:min(start+e.limits.lookupChunk, len(ids))]
				records, err := e.records.UnitCancellations(ctx, tx, chunk)
				if err != nil {
					return nil, nil, fmt.Errorf("unit_cancellation: %w", err)
				}
				for _, record := range records {
					found[recordType+"\x00"+record.ID] = record
				}
			}
			continue
		}
		rt := contract.LookupRecordType(recordType)
		if rt == nil || !rt.CopiesTable() {
			e.logger.Warn("envío a la nube: renglón de salida de un tipo que no se envía", "type", recordType, "rows", len(ids))
			continue
		}
		for start := 0; start < len(ids); start += e.limits.lookupChunk {
			chunk := ids[start:min(start+e.limits.lookupChunk, len(ids))]
			lookup, err := e.readByID(ctx, tx, rt, chunk)
			if err != nil {
				return nil, nil, err
			}
			for _, row := range lookup.Rows {
				found[recordType+"\x00"+row.ID] = row.Record(1)
			}
			for _, id := range lookup.Missing {
				missing[recordType+"\x00"+id] = true
			}
		}
	}
	var records []contract.Record
	used := map[string]bool{}
	for _, change := range changes {
		key := change.recordType + "\x00" + change.id
		rt := contract.LookupRecordType(change.recordType)
		record, ok := found[key]
		switch {
		case ok:
			if rt != nil && rt.Mutable {
				record.Version = change.maxPosition + 1
			} else {
				record.Version = 1
			}
		case missing[key] && rt != nil && rt.Mutable:
			record = contract.Record{Type: change.recordType, ID: change.id, Version: change.maxPosition + 1, Deleted: true}
		case missing[key]:
			// Un tipo que solo se agrega nunca se borra; si pasara, no se puede mandar como borrado (iría a cuarentena).
			e.logger.Warn("envío a la nube: un registro que solo se agrega ya no existe", "type", change.recordType)
			continue
		default:
			// La identidad de soporte, un tipo que no se envía o una unidad que no está cancelada.
			continue
		}
		if record.Version > contract.MaxSafeInteger {
			return nil, nil, fmt.Errorf("la versión de %s %s pasa de 2^53-1", record.Type, record.ID)
		}
		records = append(records, record)
		used[key] = true
	}
	return records, used, nil
}

// readByID lee una lista de «id» de un tipo. Si alguno no cumple la regla del tipo (un renglón de salida que no
// debería existir), lee uno por uno y omite los inválidos.
func (e *Engine) readByID(ctx context.Context, tx pgx.Tx, rt *contract.RecordType, ids []string) (contract.Lookup, error) {
	lookup, err := rt.ReadByID(ctx, tx, ids)
	if !errors.Is(err, contract.ErrInvalidRecordID) {
		return lookup, err
	}
	var merged contract.Lookup
	for _, id := range ids {
		one, err := rt.ReadByID(ctx, tx, []string{id})
		if errors.Is(err, contract.ErrInvalidRecordID) {
			e.logger.Warn("envío a la nube: renglón de salida con un id inválido", "type", rt.Name)
			continue
		}
		if err != nil {
			return contract.Lookup{}, err
		}
		merged.Rows = append(merged.Rows, one.Rows...)
		merged.Missing = append(merged.Missing, one.Missing...)
		merged.Withheld = append(merged.Withheld, one.Withheld...)
	}
	return merged, nil
}

// liveBatches parte los registros en lotes (hasta maxRecords y maxBytes; el corte, si hay, queda al final del último)
// y los codifica con secuencias consecutivas desde next. Cada lote lleva las posiciones de los renglones de sus
// registros; las de los cambios sin registro van en el último, o se devuelven aparte si no hubo ningún lote.
func (e *Engine) liveBatches(records []contract.Record, used map[string]bool, changes []*changed, epochValue string,
	next int64, now time.Time) ([]builtBatch, []int64, error) {
	positionsOf := map[string][]int64{}
	var leftovers []int64
	for _, change := range changes {
		key := change.recordType + "\x00" + change.id
		if used[key] {
			positionsOf[key] = change.positions
		} else {
			leftovers = append(leftovers, change.positions...)
		}
	}
	chunks := e.partition(records)
	if len(chunks) == 0 {
		return nil, leftovers, nil
	}
	batches := make([]builtBatch, 0, len(chunks))
	for index, chunk := range chunks {
		batch := builtBatch{sequence: next + int64(index), count: len(chunk)}
		for position := range chunk {
			batch.positions = append(batch.positions, positionsOf[chunk[position].Type+"\x00"+chunk[position].ID]...)
		}
		if index == len(chunks)-1 {
			batch.positions = append(batch.positions, leftovers...)
		}
		slices.Sort(batch.positions)
		var err error
		batch.batchID, batch.body, err = e.encodeBatch(contract.StreamLive, batch.sequence, epochValue, now, nil, chunk)
		if err != nil {
			return nil, nil, err
		}
		batches = append(batches, batch)
	}
	return batches, nil, nil
}

// partition parte los registros, en orden, en trozos de 1 a maxRecords registros y hasta maxBytes (un registro solo
// puede pasar del tamaño: va solo en su lote).
func (e *Engine) partition(records []contract.Record) [][]contract.Record {
	var chunks [][]contract.Record
	start, size := 0, envelopeReserve
	for index := range records {
		recordBytes := recordSize(&records[index])
		if index > start && (index-start >= e.limits.maxRecords || size+recordBytes > e.limits.maxBytes) {
			chunks = append(chunks, records[start:index])
			start, size = index, envelopeReserve
		}
		size += recordBytes
	}
	if start < len(records) {
		chunks = append(chunks, records[start:])
	}
	return chunks
}

// saveLive es el paso 3: guarda juntos los lotes y la instantánea nueva, si el estado sigue como se leyó. Devuelve
// false (sin error) si cambió: lo armado se descarta y el ciclo siguiente vuelve a leer.
func (e *Engine) saveLive(ctx context.Context, plan *livePlan) (bool, error) {
	saved := false
	err := e.writeTx(ctx, func(tx pgx.Tx) error {
		row, err := loadState(ctx, tx, true)
		if err != nil {
			return err
		}
		if !row.linked() || text(row.epoch) != plan.epoch || text(row.previousSnapshot) != plan.previous ||
			row.liveNextSequence != plan.nextSequence {
			e.logger.Info("envío a la nube: el estado cambió mientras se armaba live; se vuelve a leer")
			return nil
		}
		if err := dropStaleBatches(ctx, tx, plan.epoch); err != nil {
			return err
		}
		for _, batch := range plan.batches {
			if err := insertBatch(ctx, tx, contract.StreamLive, plan.epoch, batch); err != nil {
				return err
			}
		}
		if len(plan.orphans) > 0 {
			if _, err := tx.Exec(ctx, "DELETE FROM app.cloud_outbox WHERE position = ANY($1)", plan.orphans); err != nil {
				return err
			}
		}
		var checkpointAt *time.Time
		if !plan.checkpointAt.IsZero() {
			checkpointAt = &plan.checkpointAt
		}
		if _, err := tx.Exec(ctx, `UPDATE app.cloud_state SET previous_snapshot = $1::pg_snapshot,
                live_next_sequence = live_next_sequence + $2,
                open_accounts_version = CASE WHEN $3::text IS NULL THEN open_accounts_version ELSE $4 END,
                open_accounts_hash = coalesce($3, open_accounts_hash),
                last_checkpoint_at = coalesce($5, last_checkpoint_at),
                checkpoint_after_history = checkpoint_after_history AND NOT $6,
                updated_at = now()`,
			plan.snapshot, len(plan.batches), plan.photoHash, plan.photoVersion, checkpointAt,
			plan.checkpointKind == checkpointAfterHistory); err != nil {
			return err
		}
		saved = true
		return nil
	})
	return saved && err == nil, err
}

// dropStaleBatches borra los lotes de otra época que hubieran quedado (startEpoch los descarta todos; esto solo cubre un
// lote guardado por otro proceso justo al cambiar la época), para que sus secuencias no choquen con las de la vigente.
func dropStaleBatches(ctx context.Context, tx pgx.Tx, epochValue string) error {
	_, err := tx.Exec(ctx, "DELETE FROM app.cloud_batches WHERE epoch <> $1", epochValue)
	return err
}

// insertBatch guarda un lote armado en la cola.
func insertBatch(ctx context.Context, tx pgx.Tx, stream string, epochValue string, batch builtBatch) error {
	positions := batch.positions
	if positions == nil {
		positions = []int64{}
	}
	_, err := tx.Exec(ctx, `INSERT INTO app.cloud_batches (stream, sequence, batch_id, epoch, body, outbox_positions,
            record_count, complete)
        VALUES ($1, $2, $3::uuid, $4, $5, $6, $7, $8)`,
		stream, batch.sequence, batch.batchID, epochValue, batch.body, positions, batch.count, batch.complete)
	return err
}
