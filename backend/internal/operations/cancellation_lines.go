package operations

import (
	"local/ad-el-pos/server/internal/tableunions"
)

// La historia de las cancelaciones (etapa N1, §5 de la especificación; guía de la nube 12.1, sugerencia 6 y corrección
// 1). Las tres escrituras que cancelan unidades (item.cancelled, item.modified con unidades retiradas y
// account.cancelled) guardan, en su misma transacción (que ya tiene 7820148305 exclusivo; ningún candado nuevo), una
// fila de app.cancellation_lines por versión cancelada con lo que después cambia: el evento que canceló, las unidades
// activas de esa versión en la cuenta antes del cambio (quantity_before, por versión), las unidades canceladas y la
// mesa y la unión de la cuenta con sus nombres de ese momento. De ahí arma el envío cada unit_cancellation, y
// «Modificaciones de cantidades» lee la mesa (reports/cancellations.go), así que el punto de venta y la nube dicen lo
// mismo aunque después la cuenta cambie de mesa o la unión se deshaga.

// cancelledVersion es lo que una cancelación retiró de una versión de partida.
type cancelledVersion struct {
	VersionID      string   `json:"version_id"`
	ItemID         string   `json:"item_id"`
	QuantityBefore int      `json:"quantity_before"`
	UnitIDs        []string `json:"unit_ids"`
}

// recordCancellationLines guarda la historia de la cancelación eventID de la cuenta accountID, una fila por versión, en
// una sola sentencia. La mesa y la unión se leen aquí, en la transacción de la cancelación: antes de que
// tableunions.SettleEmpty (al final de Handle) deshaga una unión que se queda sin cuentas, como account_cancellations.
// Una cuenta para llevar o sin mesa queda con la mesa y la unión en NULL.
func (handler *service) recordCancellationLines(eventID, accountID string, versions []cancelledVersion) error {
	if len(versions) == 0 {
		return nil
	}
	_, err := handler.tx.Exec(handler.ctx, `INSERT INTO app.cancellation_lines(event_id,version_id,item_id,account_id,
            quantity_before,unit_ids,table_id,table_name,table_union_id,table_union_name)
        SELECT $1,(line->>'version_id')::uuid,(line->>'item_id')::uuid,a.id,(line->>'quantity_before')::integer,
            ARRAY(SELECT unit.id::uuid FROM jsonb_array_elements_text(line->'unit_ids') WITH ORDINALITY unit(id,position)
                ORDER BY unit.position),a.table_id,place.name,
            `+tableunions.UnionIDSQL("a.table_id")+`,`+tableunions.UnionNameSQL("a.table_id")+`
        FROM app.restaurant_accounts a
        LEFT JOIN app.restaurant_tables place ON place.id=a.table_id
        CROSS JOIN jsonb_array_elements($3::jsonb) line
        WHERE a.id=$2`, eventID, accountID, jsonValue(versions))
	return err
}
