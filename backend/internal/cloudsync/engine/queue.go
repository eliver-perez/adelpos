package engine

// La cola de lotes (guía 4.7, 8 y 9): un lote sale de la cola solo con su 200, y entonces se borran sus renglones de
// salida (C14); payload_too_large lo divide.

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// Pending devuelve el lote pendiente más antiguo de ese flujo en la época vigente (nil si no hay).
func (e *Engine) Pending(ctx context.Context, stream string) (*Batch, error) {
	if stream != contract.StreamLive && stream != contract.StreamHistory {
		return nil, fmt.Errorf("flujo desconocido: %q", stream)
	}
	var batch Batch
	err := e.pool.QueryRow(ctx, `SELECT b.id, b.stream, b.sequence, b.batch_id::text, b.epoch, b.body, b.record_count,
            b.complete
        FROM app.cloud_batches b
        JOIN app.cloud_state s ON s.epoch = b.epoch AND s.link_id IS NOT NULL
        WHERE b.stream = $1
        ORDER BY b.sequence
        LIMIT 1`, stream).Scan(&batch.ID, &batch.Stream, &batch.Sequence, &batch.BatchID, &batch.Epoch, &batch.Body,
		&batch.RecordCount, &batch.Complete)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &batch, nil
}

// Accepted, con el 200 de un lote, borra el lote y sus renglones de salida (solo los suyos: puede haber posiciones
// menores todavía pendientes). Si era el último de la carga inicial (complete: true), la cierra y deja pendiente el
// corte posterior a la carga, que sale en el siguiente armado live. Si el lote ya no está (una época nueva lo
// descartó, o ya se confirmó), no hace nada.
func (e *Engine) Accepted(ctx context.Context, batch *Batch) error {
	if batch == nil {
		return errors.New("falta el lote")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.writeTx(ctx, func(tx pgx.Tx) error {
		var stream, epochValue string
		var positions []int64
		var complete bool
		err := tx.QueryRow(ctx, `DELETE FROM app.cloud_batches WHERE id = $1 AND batch_id = $2::uuid
            RETURNING stream, epoch, outbox_positions, complete`, batch.ID, batch.BatchID).Scan(
			&stream, &epochValue, &positions, &complete)
		if errors.Is(err, pgx.ErrNoRows) {
			e.logger.Info("envío a la nube: el lote confirmado ya no está en la cola", "stream", batch.Stream,
				"sequence", batch.Sequence)
			return nil
		}
		if err != nil {
			return err
		}
		if len(positions) > 0 {
			if _, err := tx.Exec(ctx, "DELETE FROM app.cloud_outbox WHERE position = ANY($1)", positions); err != nil {
				return err
			}
		}
		now := e.clock()
		closes := complete && stream == contract.StreamHistory
		_, err = tx.Exec(ctx, `UPDATE app.cloud_state SET last_accepted_at = $1,
                history_completed_at = CASE WHEN $2 AND epoch = $3 AND history_completed_at IS NULL THEN $1
                    ELSE history_completed_at END,
                checkpoint_after_history = checkpoint_after_history OR ($2 AND epoch = $3 AND history_completed_at IS NULL),
                updated_at = now()`, now, closes, epochValue)
		if err == nil && closes {
			e.logger.Info("envío a la nube: carga inicial completa", "epoch", epochValue)
		}
		return err
	})
}

// Split divide un lote rechazado con payload_too_large (guía 9) en dos lotes nuevos, cada uno con su batch_id, con
// la secuencia del lote y la siguiente, y recorre en uno las secuencias de los pendientes de ese flujo. Ese lote nunca
// se aceptó, así que su secuencia sigue libre; los pendientes posteriores nunca se enviaron (los lotes de un flujo
// salen de uno en uno), así que se pueden volver a codificar con su secuencia nueva. Los registros conservan su orden:
// el corte, si lo había, sigue al final del segundo. El segundo se queda con complete y con las posiciones de los
// renglones de salida, que se borran cuando los dos se aceptaron.
//
// Lo que vuelve a codificar está acotado: un flujo nunca tiene más pendientes que los de un armado (live arma solo sin
// lotes live pendientes y con su tope, decisión N1-GF1-D1; history, de uno en uno), y los posteriores se leen y se
// vuelven a codificar de uno en uno, así que la memoria es la de unos pocos lotes.
func (e *Engine) Split(ctx context.Context, batch *Batch) error {
	if batch == nil {
		return errors.New("falta el lote")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.writeTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT 1 FROM app.cloud_state FOR UPDATE"); err != nil {
			return err
		}
		var stream, epochValue string
		var sequence int64
		var body []byte
		var positions []int64
		var complete bool
		err := tx.QueryRow(ctx, `SELECT stream, sequence, epoch, body, outbox_positions, complete
            FROM app.cloud_batches WHERE id = $1 AND batch_id = $2::uuid FOR UPDATE`, batch.ID, batch.BatchID).Scan(
			&stream, &sequence, &epochValue, &body, &positions, &complete)
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("el lote que se iba a dividir ya no está en la cola")
		}
		if err != nil {
			return err
		}
		parsed, problem := contract.ParseBatch(body)
		if problem != nil {
			return problem
		}
		if len(parsed.Records) < 2 {
			return errors.New("un lote de un solo registro no se puede dividir")
		}
		// Los pendientes posteriores, del último al primero: cada uno pasa a la secuencia siguiente. Se leen sus id y
		// después cada cuerpo por separado.
		rows, err := tx.Query(ctx, `SELECT id FROM app.cloud_batches WHERE stream = $1 AND sequence > $2
            ORDER BY sequence DESC`, stream, sequence)
		if err != nil {
			return err
		}
		laters, err := pgx.CollectRows(rows, pgx.RowTo[int64])
		if err != nil {
			return err
		}
		for _, id := range laters {
			var laterBody []byte
			if err := tx.QueryRow(ctx, "SELECT body FROM app.cloud_batches WHERE id = $1", id).Scan(&laterBody); err != nil {
				return err
			}
			moved, problem := contract.ParseBatch(laterBody)
			if problem != nil {
				return problem
			}
			moved.Sequence++
			movedBody, err := contract.EncodeBatch(*moved)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "UPDATE app.cloud_batches SET sequence = $2, body = $3 WHERE id = $1",
				id, moved.Sequence, movedBody); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, "DELETE FROM app.cloud_batches WHERE id = $1", batch.ID); err != nil {
			return err
		}
		half := len(parsed.Records) / 2
		parts := [][]contract.Record{parsed.Records[:half], parsed.Records[half:]}
		for index, records := range parts {
			part := builtBatch{sequence: sequence + int64(index), count: len(records)}
			var history *contract.History
			if parsed.History != nil {
				history = &contract.History{TotalRecords: parsed.History.TotalRecords, SentRecords: parsed.History.SentRecords}
				if index == 0 {
					history.SentRecords -= int64(len(parts[1]))
					history.SentRecords = max(history.SentRecords, 0)
				} else {
					history.Complete = parsed.History.Complete
				}
			}
			if index == 1 {
				part.positions = positions
				part.complete = complete
			}
			part.batchID, part.body, err = e.encodeBatch(stream, part.sequence, epochValue, parsed.CreatedAt, history, records)
			if err != nil {
				return err
			}
			if err := insertBatch(ctx, tx, stream, epochValue, part); err != nil {
				return err
			}
		}
		column := "live_next_sequence"
		if stream == contract.StreamHistory {
			column = "history_next_sequence"
		}
		if _, err := tx.Exec(ctx, "UPDATE app.cloud_state SET "+column+" = "+column+" + 1, updated_at = now()"); err != nil {
			return err
		}
		e.logger.Info("envío a la nube: lote dividido por tamaño", "stream", stream, "sequence", sequence,
			"records", len(parsed.Records))
		return nil
	})
}
