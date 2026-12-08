package engine

// La carga inicial por partes, el flujo history (guía 5; especificación §4.2; regla de la respuesta a la candidata 2,
// sugerencia 1).
//
//   - S0 lo fija startEpoch y lo guarda como la instantánea anterior de live: lo confirmado antes de S0 lo trae la
//     carga; lo de después, live. Lo confirmado entre S0 y la lectura de su página llega dos veces, y la nube lo
//     resuelve con la versión (1 en la carga, la posición más 1 en live).
//   - Cada lote se arma en su propia transacción REPEATABLE READ READ ONLY corta, justo antes de enviarse, y en la base
//     nunca hay más de un lote history: el siguiente se arma cuando el anterior recibió su 200.
//   - Las 27 tablas de tipos que cambian se leen siempre por su llave primaria (las compuestas como fila), nunca por
//     ctid: un renglón que existía en S0 se lee exactamente una vez aunque cambie de página física. Las que solo se
//     agregan, también por su llave (los dos libros por sequence): sus renglones nunca cambian (decisión N1-C-D3).
//   - Versión 1 en todo; complete: true solo en el último lote, que nunca queda vacío (termina con payment_settings,
//     cuya fila crea la migración 0006).
//   - Las filas de los once tipos legacy_* de un lote que esté en legacy_batches_complete se omiten; los renglones de
//     legacy_import_batches se mandan siempre.
//   - El corte del historial anterior (LegacyCheckpoint) va al final del último lote.
//   - Se anota qué tipos se leyeron en más de una transacción: su conteo va en el corte posterior a la carga.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/epoch"
)

// Grupos del contrato que usa la carga.
const (
	groupLegacy = "legacy"
	// legacyBatchesType es el único tipo del grupo legacy que cambia: viaja siempre.
	legacyBatchesType = "legacy_import_batches"
	// largeTableEstimate es el número de renglones (según las estadísticas) desde el que el total de la carga usa la
	// estimación en lugar de contar.
	largeTableEstimate = 200000
	// historyReserveBytes es lo que un lote history deja libre para el corte del historial anterior, que va al final
	// del último sin saber de antemano cuál es.
	historyReserveBytes = 16 << 10
)

// tailTypes son los tipos de una sola fila, que van al final de la carga: payment_settings y inventory_settings tienen
// siempre su fila (la crean las migraciones 0006 y 0010), así que el último lote nunca queda vacío.
var tailTypes = []string{"establishment", "inventory_settings", "payment_settings"}

// source es una fuente de la carga: un tipo que copia una tabla o unit_cancellation.
type source struct {
	name   string
	rt     *contract.RecordType
	order  contract.PageOrder
	legacy bool
}

// historySources son las fuentes de la carga en su orden: los tipos que copian una tabla en el orden del contrato
// (sin los de una sola fila ni los once legacy_* que solo se agregan), unit_cancellation, los once legacy_* y al final
// los de una sola fila.
func historySources() []source {
	var head, legacy, tail []source
	for _, rt := range contract.TableRecordTypes() {
		item := source{name: rt.Name, rt: rt, order: contract.OrderPrimaryKey}
		if rt.SupportsOrder(contract.OrderSequence) {
			item.order = contract.OrderSequence
		}
		switch {
		case slices.Contains(tailTypes, rt.Name):
		case rt.Group == groupLegacy && rt.Name != legacyBatchesType:
			item.legacy = true
			legacy = append(legacy, item)
		default:
			head = append(head, item)
		}
	}
	for _, name := range tailTypes {
		rt := contract.LookupRecordType(name)
		tail = append(tail, source{name: name, rt: rt, order: contract.OrderPrimaryKey})
	}
	sources := append(head, source{name: contract.TypeUnitCancellation})
	sources = append(sources, legacy...)
	return append(sources, tail...)
}

// historyPlan es lo que armó una transacción de la carga, para guardarse en otra.
type historyPlan struct {
	epochChanged bool
	// Lo leído del estado (para comprobar que no cambió al guardar).
	epoch      string
	sequence   int64
	startedAt  time.Time
	fromSource *string
	fromAfter  []byte
	// La posición nueva (nextSource nil al terminar), lo enviado, el total y los tipos leídos en varias páginas.
	nextSource *string
	nextAfter  []byte
	sent       int64
	total      int64
	multiPage  []string
	// batch es el lote armado (nil si la transacción solo avanzó la posición: filas del historial anterior omitidas).
	batch    *builtBatch
	complete bool
}

// BuildHistory, si la carga no terminó y no hay lote history pendiente, arma el siguiente lote: una o más páginas
// leídas en una transacción corta, hasta maxRecords y maxBytes. Devuelve si guardó un lote.
func (e *Engine) BuildHistory(ctx context.Context) (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	// Si las filas que se omiten del historial anterior llenan transacciones enteras, cada una guarda la posición y
	// la siguiente sigue desde ahí.
	for {
		total, err := e.historyTotal(ctx)
		if err != nil {
			return false, err
		}
		var plan *historyPlan
		err = e.readTx(ctx, func(tx pgx.Tx) error {
			var err error
			plan, err = e.readHistory(ctx, tx, total)
			return err
		})
		if err != nil || plan == nil {
			return false, err
		}
		if plan.epochChanged {
			_, _, err := e.startEpoch(ctx, epochStart{reason: ReasonRestore, onlyIfChanged: true})
			return false, err
		}
		if plan.batch == nil && text(plan.nextSource) == text(plan.fromSource) && sameJSON(plan.nextAfter, plan.fromAfter) {
			return false, errors.New("la carga inicial no avanzó")
		}
		saved, err := e.saveHistory(ctx, plan)
		if err != nil || !saved {
			return false, err
		}
		if plan.batch != nil {
			if plan.complete {
				e.logger.Info("envío a la nube: último lote de la carga inicial armado", "sent", plan.sent)
			}
			return true, nil
		}
	}
}

// historyTotal calcula, una vez por carga y en su propia transacción, el total aproximado de registros. Devuelve -1 si
// ya está guardado o no hay carga en curso.
func (e *Engine) historyTotal(ctx context.Context) (int64, error) {
	total := int64(-1)
	err := e.readTx(ctx, func(tx pgx.Tx) error {
		row, err := loadState(ctx, tx, false)
		if err != nil {
			return err
		}
		if !row.linked() || row.historyStartedAt == nil || row.historyLastPageAt != nil || row.historyTotal != nil {
			return nil
		}
		needed, err := neededLegacyBatches(ctx, tx, row.legacyComplete)
		if err != nil {
			return err
		}
		total = 0
		for _, src := range historySources() {
			count, err := e.countSource(ctx, tx, src, needed)
			if err != nil {
				return err
			}
			total += count
		}
		return nil
	})
	return total, err
}

// countSource cuenta (o estima, en una tabla grande) los registros de una fuente.
func (e *Engine) countSource(ctx context.Context, tx pgx.Tx, src source, needed []string) (int64, error) {
	if src.rt == nil {
		return e.records.CountUnitCancellations(ctx, tx)
	}
	relation := `app."` + src.rt.Table + `"`
	filter := ""
	var args []any
	switch {
	case src.legacy && len(needed) == 0:
		return 0, nil
	case src.legacy:
		filter, args = " WHERE batch_id = ANY($1::uuid[])", []any{needed}
	case src.name == "users":
		filter = " WHERE NOT support"
	case src.name == "roles":
		filter = " WHERE NOT reserved"
	}
	if filter == "" {
		var estimate int64
		if err := tx.QueryRow(ctx, "SELECT greatest(reltuples, 0)::bigint FROM pg_class WHERE oid = $1::regclass",
			relation).Scan(&estimate); err != nil {
			return 0, err
		}
		if estimate >= largeTableEstimate {
			return estimate, nil
		}
	}
	var count int64
	err := tx.QueryRow(ctx, "SELECT count(*) FROM "+relation+filter, args...).Scan(&count)
	return count, err
}

// neededLegacyBatches son los lotes de importación cuyas filas legacy_* hay que mandar: los que existen y no están en
// la lista de completos de la nube.
func neededLegacyBatches(ctx context.Context, tx pgx.Tx, complete []string) ([]string, error) {
	rows, err := tx.Query(ctx, "SELECT id::text FROM app.legacy_import_batches WHERE NOT (id::text = ANY($1)) ORDER BY id",
		complete)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// readHistory arma el siguiente lote de la carga en la transacción REPEATABLE READ READ ONLY tx. total es el total
// recién calculado (-1 si ya estaba guardado). Devuelve nil si no toca armar nada.
func (e *Engine) readHistory(ctx context.Context, tx pgx.Tx, total int64) (*historyPlan, error) {
	row, err := loadState(ctx, tx, false)
	if err != nil {
		return nil, err
	}
	if !row.linked() || row.epoch == nil || row.historyStartedAt == nil || row.historyLastPageAt != nil ||
		row.historyCompletedAt != nil {
		return nil, nil
	}
	var pending bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT FROM app.cloud_batches WHERE stream = 'history' AND epoch = $1)",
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
		return &historyPlan{epochChanged: true}, nil
	}
	plan := &historyPlan{epoch: *row.epoch, sequence: row.historyNextSequence, startedAt: *row.historyStartedAt,
		fromSource: row.historyTable, fromAfter: row.historyAfter, sent: row.historySent}
	switch {
	case total >= 0:
		plan.total = total
	case row.historyTotal != nil:
		plan.total = *row.historyTotal
	}
	cursor, err := row.historyCursor()
	if err != nil {
		return nil, err
	}
	sources := historySources()
	index := 0
	if row.historyTable != nil {
		index = slices.IndexFunc(sources, func(item source) bool { return item.name == *row.historyTable })
		if index < 0 {
			// Una fuente que ya no existe (otra versión del contrato): la carga vuelve a empezar; lo repetido no estorba.
			e.logger.Warn("envío a la nube: la carga inicial no reconoce su posición; empieza otra vez", "source", *row.historyTable)
			index, cursor = 0, nil
		}
	}
	multi := map[string]bool{}
	for _, name := range row.historyMultiPage {
		multi[name] = true
	}
	complete := map[string]bool{}
	for _, id := range row.legacyComplete {
		complete[id] = true
	}
	needed, err := neededLegacyBatches(ctx, tx, row.legacyComplete)
	if err != nil {
		return nil, err
	}

	var records []contract.Record
	size := envelopeReserve
	full := false
	// wasted son las páginas que no dieron ningún registro sin terminar su fuente (filas omitidas del historial
	// anterior): acotan lo que dura la transacción.
	for wasted := 0; index < len(sources) && !full && wasted < e.limits.pagesPerTransaction; {
		src := sources[index]
		if src.legacy && len(needed) == 0 {
			index, cursor = index+1, nil
			continue
		}
		page, err := e.readSourcePage(ctx, tx, src, cursor, e.limits.historyRecords-len(records),
			e.limits.maxBytes-historyReserveBytes-size, len(records) == 0, complete)
		if err != nil {
			return nil, err
		}
		for position := range page.records {
			size += recordSize(&page.records[position])
		}
		records = append(records, page.records...)
		if page.done {
			index, cursor = index+1, nil
		} else {
			cursor = page.next
			if len(page.records) == 0 {
				wasted++
			}
		}
		full = page.full || len(records) >= e.limits.historyRecords
	}
	if index < len(sources) && len(records) > 0 {
		// El lote se llenó: si lo que falta está vacío, este es el último (así el siguiente nunca queda vacío).
		remaining, err := e.remains(ctx, tx, sources, index, cursor, needed, complete)
		if err != nil {
			return nil, err
		}
		if !remaining {
			index, cursor = len(sources), nil
		}
	}
	finished := index >= len(sources)
	if !finished {
		// La fuente en curso sigue en otra transacción: se leyó en más de una.
		if cursor != nil {
			multi[sources[index].name] = true
		}
		name := sources[index].name
		plan.nextSource = &name
		if cursor != nil {
			plan.nextAfter, err = json.Marshal(cursor)
			if err != nil {
				return nil, err
			}
		}
	}
	plan.multiPage = []string{}
	for name := range multi {
		plan.multiPage = append(plan.multiPage, name)
	}
	slices.Sort(plan.multiPage)
	plan.sent += int64(len(records))
	plan.complete = finished
	now := e.clock()
	if finished {
		if len(records) == 0 {
			// La transacción anterior llenó su lote justo con el último renglón (sin saber que era el último): el
			// último lote vuelve a llevar la fila de payment_settings, que siempre existe. Repetida en history con la
			// versión 1 y el mismo contenido, la nube no cambia nada.
			last := sources[len(sources)-1]
			page, err := e.fetch(ctx, tx, last, nil, 1, complete)
			if err != nil {
				return nil, err
			}
			if len(page.records) == 0 {
				return nil, errors.New("la carga inicial terminó sin registros para su último lote")
			}
			records = page.records
			plan.sent += int64(len(records))
		}
		checkpoint, ok, err := e.records.LegacyCheckpoint(ctx, tx, now)
		if err != nil {
			return nil, fmt.Errorf("corte del historial anterior: %w", err)
		}
		if ok {
			checkpoint.Version = 1
			checkpoint.Deleted = false
			records = append(records, checkpoint)
		}
		plan.total = plan.sent
	} else {
		plan.total = max(plan.total, plan.sent)
	}
	if len(records) == 0 {
		return plan, nil
	}
	history := &contract.History{TotalRecords: plan.total, SentRecords: plan.sent, Complete: finished}
	batch := builtBatch{sequence: plan.sequence, count: len(records), complete: finished}
	batch.batchID, batch.body, err = e.encodeBatch(contract.StreamHistory, plan.sequence, plan.epoch, now, history, records)
	if err != nil {
		return nil, err
	}
	plan.batch = &batch
	return plan, nil
}

// remains dice si queda algún registro desde la fuente index (después de cursor) hasta el final, leyendo de a uno en la
// misma instantánea. Casi siempre basta una lectura: la fuente en curso todavía tiene renglones. Con filas omitidas
// del historial anterior se rinde pronto y responde que sí (el lote siguiente lo resuelve).
func (e *Engine) remains(ctx context.Context, tx pgx.Tx, sources []source, index int, cursor []string, needed []string,
	complete map[string]bool) (bool, error) {
	for wasted := 0; index < len(sources); {
		if wasted >= e.limits.pagesPerTransaction {
			return true, nil
		}
		src := sources[index]
		if src.legacy && len(needed) == 0 {
			index, cursor = index+1, nil
			continue
		}
		page, err := e.fetch(ctx, tx, src, cursor, 1, complete)
		if err != nil {
			return false, err
		}
		if len(page.records) > 0 {
			return true, nil
		}
		if page.done {
			index, cursor = index+1, nil
		} else {
			cursor = page.next
			wasted++
		}
	}
	return false, nil
}

// sourcePage es lo leído de una fuente en una transacción.
type sourcePage struct {
	records []contract.Record
	// next es la posición después del último registro leído; done, que la fuente ya no tiene más; full, que el lote
	// ya no tiene lugar (por tamaño).
	next []string
	done bool
	full bool
}

// readSourcePage lee de una fuente hasta limit registros que quepan en bytes (si first, el primero cabe siempre). Pide
// cuantos caben según el tamaño medio de la fuente; si aun así no caben, vuelve a leer menos en la misma instantánea
// (el mismo orden por una llave única da los mismos primeros renglones). En los legacy_* omite las filas de los lotes
// completos.
func (e *Engine) readSourcePage(ctx context.Context, tx pgx.Tx, src source, after []string, limit int, bytes int,
	first bool, complete map[string]bool) (sourcePage, error) {
	if limit <= 0 {
		return sourcePage{next: after, full: true}, nil
	}
	request := limit
	if average := e.rowSize[src.name]; average > 0 && !first {
		request = max(1, min(limit, bytes/average))
	}
	page, err := e.fetch(ctx, tx, src, after, request, complete)
	if err != nil {
		return sourcePage{}, err
	}
	// Cuántos de los registros leídos caben.
	used, fits, all := 0, 0, 0
	for position := range page.records {
		recordBytes := recordSize(&page.records[position])
		all += recordBytes
		if fits == position && (used+recordBytes <= bytes || (first && position == 0)) {
			used += recordBytes
			fits++
		}
	}
	if len(page.records) > 0 {
		e.rowSize[src.name] = max(1, all/len(page.records))
	}
	if fits == len(page.records) {
		// Todos caben. Si se pidieron menos que limit, la transacción sigue leyendo esta fuente con lo que quede.
		return page.sourcePage, nil
	}
	if fits == 0 {
		return sourcePage{next: after, full: true}, nil
	}
	// No cupieron todos: se vuelve a leer hasta el último que cabe, en la misma instantánea (en renglones leídos, que
	// con filas omitidas del historial anterior pueden ser más que los registros).
	retry, err := e.fetch(ctx, tx, src, after, page.rawIndex[fits-1]+1, complete)
	if err != nil {
		return sourcePage{}, err
	}
	if len(retry.records) != fits {
		return sourcePage{}, fmt.Errorf("%s: la segunda lectura de la página trajo %d registros y no %d", src.name,
			len(retry.records), fits)
	}
	retry.done = false
	retry.full = true
	return retry.sourcePage, nil
}

// fetchedPage es una página leída, con la posición de cada registro entre los renglones leídos (con filas omitidas,
// el registro k puede ser el renglón leído rawIndex[k]).
type fetchedPage struct {
	sourcePage
	rawIndex []int
}

// fetch lee una página de una fuente: hasta limit renglones después de after, como registros con versión 1.
func (e *Engine) fetch(ctx context.Context, tx pgx.Tx, src source, after []string, limit int,
	complete map[string]bool) (fetchedPage, error) {
	if src.rt == nil {
		last := ""
		if len(after) > 0 {
			last = after[0]
		}
		records, next, err := e.records.UnitCancellationPage(ctx, tx, last, limit)
		if err != nil {
			return fetchedPage{}, fmt.Errorf("unit_cancellation: %w", err)
		}
		page := fetchedPage{sourcePage: sourcePage{next: after, done: len(records) < limit}}
		if next != "" {
			page.next = []string{next}
		}
		for position := range records {
			records[position].Version = 1
			records[position].Deleted = false
			page.rawIndex = append(page.rawIndex, position)
		}
		page.records = records
		return page, nil
	}
	read, err := src.rt.ReadPage(ctx, tx, src.order, after, limit)
	if err != nil {
		return fetchedPage{}, err
	}
	page := fetchedPage{sourcePage: sourcePage{next: read.Next, done: read.Done}}
	for position, row := range read.Rows {
		if src.legacy && len(complete) > 0 {
			var key struct {
				BatchID string `json:"batch_id"`
			}
			if err := json.Unmarshal(row.Data, &key); err != nil {
				return fetchedPage{}, err
			}
			if complete[key.BatchID] {
				continue
			}
		}
		page.records = append(page.records, row.Record(1))
		page.rawIndex = append(page.rawIndex, position)
	}
	return page, nil
}

// saveHistory guarda el lote y la posición nueva de la carga, si el estado sigue como se leyó. Devuelve false (sin
// error) si cambió: lo armado se descarta.
func (e *Engine) saveHistory(ctx context.Context, plan *historyPlan) (bool, error) {
	saved := false
	err := e.writeTx(ctx, func(tx pgx.Tx) error {
		row, err := loadState(ctx, tx, true)
		if err != nil {
			return err
		}
		if !row.linked() || text(row.epoch) != plan.epoch || row.historyNextSequence != plan.sequence ||
			row.historyStartedAt == nil || !row.historyStartedAt.Equal(plan.startedAt) || row.historyLastPageAt != nil ||
			text(row.historyTable) != text(plan.fromSource) || !sameJSON(row.historyAfter, plan.fromAfter) {
			e.logger.Info("envío a la nube: el estado cambió mientras se armaba la carga inicial; se vuelve a leer")
			return nil
		}
		if err := dropStaleBatches(ctx, tx, plan.epoch); err != nil {
			return err
		}
		next := plan.sequence
		if plan.batch != nil {
			if err := insertBatch(ctx, tx, contract.StreamHistory, plan.epoch, *plan.batch); err != nil {
				return err
			}
			next++
		}
		var lastPage *time.Time
		if plan.complete {
			now := e.clock()
			lastPage = &now
		}
		var after *string
		if plan.nextAfter != nil {
			value := string(plan.nextAfter)
			after = &value
		}
		if _, err := tx.Exec(ctx, `UPDATE app.cloud_state SET history_table = $1, history_after = $2::jsonb,
                history_sent_records = $3, history_total_records = $4, history_multi_page = $5,
                history_next_sequence = $6, history_last_page_at = $7, updated_at = now()`,
			plan.nextSource, after, plan.sent, plan.total, plan.multiPage, next, lastPage); err != nil {
			return err
		}
		saved = true
		return nil
	})
	return saved && err == nil, err
}

// sameJSON compara dos posiciones guardadas (jsonb leído como texto, o el que se escribió).
func sameJSON(a, b []byte) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	var left, right []string
	if json.Unmarshal(a, &left) != nil || json.Unmarshal(b, &right) != nil {
		return false
	}
	return slices.Equal(left, right)
}
