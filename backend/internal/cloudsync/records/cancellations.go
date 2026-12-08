package records

// unit_cancellation (contrato §10.1 con las dos correcciones de la 1.0.0; guía 12.1): un registro por cada unidad
// cancelada, para «Productos cancelados» y «Modificaciones de cantidades». Solo se agrega (versión 1); su «id» es el de
// la unidad. De dónde sale cada campo:
//
//   - la unidad, su cuenta y su folio, sus importes, cancelled_at y released_to_kitchen (kitchen_unit_releases), de las
//     tablas: una unidad cancelada ya no cambia;
//   - product_id de restaurant_items; product_name, variant_id y category_id de la quote_line de la versión de la
//     unidad; product_code, variant_name y category_name del pricing_snapshot del pedido de esa versión. Es la receta
//     del libro de ventas (payments/recognition.go, recognitionUnitsQuery): el snapshot se lee una vez por pedido y
//     producto, no por unidad, porque trae el catálogo completo;
//   - event_kind, reason, author_id, authorized_by y device_id del evento de restaurant_events que la canceló;
//   - event_id, quantity_before (por versión) y la mesa y la unión de ese momento, de la fila de la historia de las
//     cancelaciones (app.cancellation_lines, que escriben los tres caminos en su transacción desde esta etapa), con
//     item_id y version_id de la unidad.
//
// Las cancelaciones anteriores a la etapa no tienen fila: usan la receta de «Modificaciones de cantidades»
// (reports/cancellations.go, quantityChanges; RESPUESTA RC2 §3 y sugerencia 6): el último evento de la cuenta que nombra
// la unidad en after.unit_ids o after.cancelled_unit_ids; quantity_before de before.units (item.modified), del renglón
// de before.lines de su versión (account.cancelled) o de restaurant_operations.response más las retiradas
// (item.cancelled); la mesa actual de la cuenta y la unión en la hora del evento (tableunions.UnionNameAtSQL y
// UnionIDAtSQL). Es lo mismo que muestra hoy el reporte, así que los dos coinciden. Lo que de verdad no existe (una
// respuesta sin partidas, una cuenta sin mesa) va en null, nunca inventado.
//
// Cada cancelación queda así con un renglón por par (event_id, version_id): sus unidades son las que traen ese par y
// la cantidad nueva es quantity_before menos ese número (contrato §10.1).
//
// Una unidad cancelada sin evento que la nombre no debería existir (solo los tres caminos cancelan y ningún código
// borra eventos; RC2 §3): si existiera, viaja igual, con los campos del evento en null. La nube la pondría en
// cuarentena (missing_column), que es la señal de ese defecto, y el conteo del corte sigue siendo el de las unidades
// canceladas (decisión N1-D-D3).

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/tableunions"
)

// unitCancellationType es el tipo del contrato, que siempre existe (record-types.json va embebido en contract).
var unitCancellationType = mustRecordType(contract.TypeUnitCancellation)

// mustRecordType busca un tipo propio del contrato. Si faltara, el binario está mal armado.
func mustRecordType(name string) *contract.RecordType {
	recordType := contract.LookupRecordType(name)
	if recordType == nil {
		panic("records: el contrato no tiene el tipo " + name)
	}
	return recordType
}

// cancelledUnitColumns son las columnas de una unidad cancelada que lee unitCancellationQuery. «position» ordena el
// resultado de UnitCancellations en el orden pedido.
const cancelledUnitColumns = `u.id,u.item_id,u.version_id,u.account_id,u.subtotal,u.discount,u.total,u.cancelled_at`

// unitCancellationQuery arma un unit_cancellation por cada unidad de «selected» (un CTE con cancelledUnitColumns y
// position). Los fragmentos de la unión son los de tableunions.
const unitCancellationQuery = `WITH selected AS (%s),
    unit_rows AS (
        SELECT u.id,u.item_id,u.version_id,u.account_id,u.subtotal,u.discount,u.total,u.cancelled_at,u.position,
            v.order_id,i.product_id,coalesce(v.quote_line->>'name','') AS product_name,
            nullif(v.quote_line->>'variant_id','') AS variant_id,nullif(v.quote_line->>'category_id','') AS category_id
        FROM selected u
        JOIN app.restaurant_item_versions v ON v.id=u.version_id
        JOIN app.restaurant_items i ON i.id=u.item_id
    ),
    snapshots AS (
        SELECT p.order_id,p.product_id,p.variant_id,p.category_id,
            o.pricing_snapshot->'Products'->(p.product_id::text) AS product,
            o.pricing_snapshot->'Categories'->(p.category_id) AS category
        FROM (SELECT DISTINCT order_id,product_id,variant_id,category_id FROM unit_rows) p
        JOIN app.restaurant_orders o ON o.id=p.order_id
    )
    SELECT r.id::text,r.account_id::text,a.folio,r.product_id::text,r.product_name,s.product->>'code',r.variant_id,
        (SELECT variant->>'name' FROM jsonb_array_elements(coalesce(s.product->'variants','[]'::jsonb)) variant
            WHERE variant->>'id'=r.variant_id LIMIT 1),
        r.category_id,s.category->>'name',r.subtotal::text,r.discount::text,r.total::text,r.cancelled_at,
        e.kind,e.payload->'after'->>'reason',e.author_id::text,nullif(e.payload->'after'->>'authorized_by',''),
        e.device_id::text,EXISTS(SELECT FROM app.kitchen_unit_releases k WHERE k.unit_id=r.id),
        e.id::text,r.item_id::text,r.version_id::text,
        CASE WHEN h.event_id IS NOT NULL THEN h.quantity_before
            WHEN e.kind='item.modified' THEN jsonb_array_length(coalesce(e.payload->'before'->'units','[]'::jsonb))
            WHEN e.kind='account.cancelled' THEN (
                SELECT jsonb_array_length(coalesce(line.value->'units','[]'::jsonb))
                FROM jsonb_array_elements(coalesce(e.payload->'before'->'lines','[]'::jsonb)) line
                WHERE line.value->>'version_id'=r.version_id::text LIMIT 1)
            WHEN e.kind='item.cancelled' THEN (
                SELECT CASE WHEN jsonb_typeof(o.response->'lines')='array' THEN
                    coalesce((SELECT sum((line.value->>'quantity')::integer) FROM jsonb_array_elements(o.response->'lines') line
                        WHERE line.value->>'version_id'=r.version_id::text AND line.value->>'state'='active'),0)
                    + jsonb_array_length(coalesce(e.payload->'after'->'unit_ids','[]'::jsonb)) END
                FROM app.restaurant_operations o WHERE o.id=e.operation_id)
            END,
        CASE WHEN h.event_id IS NOT NULL THEN h.table_id ELSE a.table_id END::text,
        CASE WHEN h.event_id IS NOT NULL THEN h.table_name ELSE place.name END,
        CASE WHEN h.event_id IS NOT NULL THEN h.table_union_id ELSE %s END::text,
        CASE WHEN h.event_id IS NOT NULL THEN h.table_union_name ELSE %s END
    FROM unit_rows r
    JOIN app.restaurant_accounts a ON a.id=r.account_id
    LEFT JOIN snapshots s ON s.order_id=r.order_id AND s.product_id=r.product_id
        AND s.variant_id IS NOT DISTINCT FROM r.variant_id AND s.category_id IS NOT DISTINCT FROM r.category_id
    LEFT JOIN LATERAL (
        SELECT l.event_id,l.quantity_before,l.table_id,l.table_name,l.table_union_id,l.table_union_name
        FROM app.cancellation_lines l WHERE l.version_id=r.version_id AND r.id=ANY(l.unit_ids) LIMIT 1
    ) h ON true
    LEFT JOIN LATERAL (
        SELECT ev.id,ev.kind,ev.payload,ev.author_id,ev.device_id,ev.created_at,ev.operation_id
        FROM app.restaurant_events ev WHERE ev.id=h.event_id
        UNION ALL
        (SELECT ev.id,ev.kind,ev.payload,ev.author_id,ev.device_id,ev.created_at,ev.operation_id
            FROM app.restaurant_events ev
            WHERE h.event_id IS NULL AND ev.account_id=r.account_id
                AND ev.kind IN ('item.cancelled','item.modified','account.cancelled')
                AND (coalesce(ev.payload->'after'->'unit_ids','[]'::jsonb) ? r.id::text
                    OR coalesce(ev.payload->'after'->'cancelled_unit_ids','[]'::jsonb) ? r.id::text)
            ORDER BY ev.sequence DESC LIMIT 1)
    ) e ON true
    LEFT JOIN app.restaurant_tables place ON place.id=a.table_id
    ORDER BY %s`

// cancellationStatement arma la consulta completa con la selección de unidades y el orden del resultado.
func cancellationStatement(selection string, order string) string {
	return fmt.Sprintf(unitCancellationQuery, selection, tableunions.UnionIDAtSQL("a.table_id", "e.created_at"),
		tableunions.UnionNameAtSQL("a.table_id", "e.created_at"), order)
}

// UnitCancellations arma un unit_cancellation (versión 1) por cada unidad cancelada de la lista, en el orden pedido
// (las repetidas una vez). Una unidad que no existe o no está cancelada no produce registro (no es un error). Un «id»
// que no es un UUID en minúsculas es un error (contract.ErrInvalidRecordID): los de la tabla de salida siempre lo son.
func UnitCancellations(ctx context.Context, tx pgx.Tx, unitIDs []string) ([]contract.Record, error) {
	unique := make([]string, 0, len(unitIDs))
	seen := make(map[string]bool, len(unitIDs))
	for _, id := range unitIDs {
		if !contract.IsUUID(id) {
			return nil, fmt.Errorf("%w: %s %q", contract.ErrInvalidRecordID, contract.TypeUnitCancellation, id)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return nil, nil
	}
	selection := `SELECT ` + cancelledUnitColumns + `,list.position
        FROM unnest($1::uuid[]) WITH ORDINALITY list(id,position)
        JOIN app.restaurant_item_units u ON u.id=list.id
        WHERE u.state='cancelled'`
	return readUnitCancellations(ctx, tx, cancellationStatement(selection, "r.position"), unique)
}

// UnitCancellationPage lee las unidades canceladas por su llave (id > after, en orden de id), hasta limit, para la
// carga inicial. Devuelve sus registros y la última llave leída ("" si no hubo ninguna). Cada unidad leída produce un
// registro, así que una página con menos de limit es la última. after vacío empieza desde el principio.
func UnitCancellationPage(ctx context.Context, tx pgx.Tx, after string, limit int) ([]contract.Record, string, error) {
	if limit < 1 {
		return nil, "", errors.New("records: el límite de una página debe ser positivo")
	}
	if after != "" && !contract.IsUUID(after) {
		return nil, "", fmt.Errorf("%w: cursor de %s %q", contract.ErrInvalidRecordID, contract.TypeUnitCancellation, after)
	}
	// Dos consultas en lugar de «$1 IS NULL OR …», para que el plan siga la llave primaria desde el cursor.
	var statement string
	var arguments []any
	if after == "" {
		statement = cancellationStatement(`SELECT `+cancelledUnitColumns+`,0::bigint AS position
            FROM app.restaurant_item_units u WHERE u.state='cancelled' ORDER BY u.id LIMIT $1`, "r.id")
		arguments = []any{limit}
	} else {
		statement = cancellationStatement(`SELECT `+cancelledUnitColumns+`,0::bigint AS position
            FROM app.restaurant_item_units u WHERE u.state='cancelled' AND u.id>$1::uuid ORDER BY u.id LIMIT $2`, "r.id")
		arguments = []any{after, limit}
	}
	records, err := readUnitCancellations(ctx, tx, statement, arguments...)
	if err != nil {
		return nil, "", err
	}
	last := ""
	if len(records) > 0 {
		last = records[len(records)-1].ID
	}
	return records, last, nil
}

// CountUnitCancellations cuenta las unidades canceladas en la instantánea de tx: cada una produce exactamente un
// unit_cancellation. Sirve para total_records de la carga inicial y para el conteo de comprobación del corte.
func CountUnitCancellations(ctx context.Context, tx pgx.Tx) (int64, error) {
	var count int64
	err := tx.QueryRow(ctx, `SELECT count(*) FROM app.restaurant_item_units WHERE state='cancelled'`).Scan(&count)
	return count, err
}

// cancelledUnit es un renglón de unitCancellationQuery, con los nombres de las columnas del contrato.
type cancelledUnit struct {
	UnitID         string
	AccountID      string
	AccountFolio   int64
	ProductID      string
	ProductName    string
	ProductCode    *string
	VariantID      *string
	VariantName    *string
	CategoryID     *string
	CategoryName   *string
	Subtotal       string
	Discount       string
	Total          string
	CancelledAt    time.Time
	EventKind      *string
	Reason         *string
	AuthorID       *string
	AuthorizedBy   *string
	DeviceID       *string
	Released       bool
	EventID        *string
	ItemID         string
	VersionID      string
	QuantityBefore *int32
	TableID        *string
	TableName      *string
	UnionID        *string
	UnionName      *string
}

// readUnitCancellations corre la consulta y arma un registro por renglón, en el orden de la consulta.
func readUnitCancellations(ctx context.Context, tx pgx.Tx, statement string, arguments ...any) ([]contract.Record, error) {
	rows, err := tx.Query(ctx, statement, arguments...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", contract.TypeUnitCancellation, err)
	}
	defer rows.Close()
	var records []contract.Record
	for rows.Next() {
		var unit cancelledUnit
		if err := rows.Scan(&unit.UnitID, &unit.AccountID, &unit.AccountFolio, &unit.ProductID, &unit.ProductName,
			&unit.ProductCode, &unit.VariantID, &unit.VariantName, &unit.CategoryID, &unit.CategoryName, &unit.Subtotal,
			&unit.Discount, &unit.Total, &unit.CancelledAt, &unit.EventKind, &unit.Reason, &unit.AuthorID, &unit.AuthorizedBy,
			&unit.DeviceID, &unit.Released, &unit.EventID, &unit.ItemID, &unit.VersionID, &unit.QuantityBefore, &unit.TableID,
			&unit.TableName, &unit.UnionID, &unit.UnionName); err != nil {
			return nil, fmt.Errorf("%s: %w", contract.TypeUnitCancellation, err)
		}
		record, err := unit.record()
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", contract.TypeUnitCancellation, err)
	}
	return records, nil
}

// record arma el registro con la lista blanca del contrato. quantity_before viaja como entero (integer).
func (unit *cancelledUnit) record() (contract.Record, error) {
	var quantityBefore any
	if unit.QuantityBefore != nil {
		quantityBefore = *unit.QuantityBefore
	}
	values := map[string]any{
		"unit_id":             unit.UnitID,
		"account_id":          unit.AccountID,
		"account_folio":       unit.AccountFolio,
		"product_id":          unit.ProductID,
		"product_name":        unit.ProductName,
		"product_code":        unit.ProductCode,
		"variant_id":          unit.VariantID,
		"variant_name":        unit.VariantName,
		"category_id":         unit.CategoryID,
		"category_name":       unit.CategoryName,
		"subtotal":            unit.Subtotal,
		"discount":            unit.Discount,
		"total":               unit.Total,
		"cancelled_at":        unit.CancelledAt,
		"event_kind":          unit.EventKind,
		"reason":              unit.Reason,
		"author_id":           unit.AuthorID,
		"authorized_by":       unit.AuthorizedBy,
		"device_id":           unit.DeviceID,
		"released_to_kitchen": unit.Released,
		"event_id":            unit.EventID,
		"item_id":             unit.ItemID,
		"version_id":          unit.VersionID,
		"quantity_before":     quantityBefore,
		"table_id":            unit.TableID,
		"table_name":          unit.TableName,
		"table_union_id":      unit.UnionID,
		"table_union_name":    unit.UnionName,
	}
	data, err := unitCancellationType.EncodeData(values)
	if err != nil {
		return contract.Record{}, err
	}
	id, err := unitCancellationType.RecordID(values)
	if err != nil {
		return contract.Record{}, err
	}
	return contract.Record{Type: contract.TypeUnitCancellation, ID: id, Version: 1, Data: data}, nil
}
