package records

// open_accounts (contrato §10.2, guía 12.2): la foto de las cuentas abiertas, para «Mesas abiertas ahora». Es el
// reporte «En curso» (sales.in_progress, reports/sales_progress.go) en un solo registro, con «id» "current": cada foto
// reemplaza a la anterior, así que su versión la pone el motor (un contador que crece con cada foto).
//
//   - Los datos de la cuenta, de restaurant_accounts con state = 'open'; la mesa y su área, de sus tablas; la unión,
//     con tableunions.UnionIDSQL y UnionNameSQL (la unión abierta, como «En curso»).
//   - total, paid y balance con payments.AccountStandingSQL, la fórmula única de «En curso» y de lo que ve el cajero;
//     no se recalculan de otra forma. units, las unidades activas de esa misma fórmula.
//   - reopened y paid_not_delivered con las reglas de «En curso» (decisión N1-D-D4: se copian, porque el envío no
//     importa el paquete de reportes; la prueba de integración las compara con los filtros «Reabiertas» y «Pagadas sin
//     entregar» del reporte):
//   - «Reabierta»: la cuenta ya se cerró alguna vez (su cierre quedó en la auditoría, o ya tiene venta reconocida, o
//     una de sus unidades activas ya se reconoció en otra cuenta);
//   - «Pagada sin entregar»: para llevar, con unidades activas, saldo cero o a favor y sin entrega.
//
// La huella es el SHA-256 de «data» con taken_at fijo en el instante cero: no depende de la hora de la foto, así que el
// motor manda una foto nueva solo si algo de ella cambió.

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/payments"
	"local/ad-el-pos/server/internal/tableunions"
)

// openAccountsType es el tipo del contrato.
var openAccountsType = mustRecordType(contract.TypeOpenAccounts)

// openAccountsQuery lee las cuentas abiertas en el orden de «En curso» (por apertura), con el id para desempatar.
var openAccountsQuery = `SELECT a.id::text,a.folio,a.mode,a.origin,a.name,a.customer_name,a.phone,
        a.table_id::text,t.name,` + tableunions.UnionIDSQL("a.table_id") + `::text,` + tableunions.UnionNameSQL("a.table_id") + `,
        t.area_id::text,area.name,a.assigned_user_id::text,a.created_at,
        (EXISTS(SELECT FROM app.audit_events e WHERE e.action='payments.account_closed' AND e.entity_id=a.id)
            OR EXISTS(SELECT FROM app.sales_recognitions r WHERE r.account_id=a.id)
            OR EXISTS(SELECT FROM app.restaurant_item_units unit JOIN app.sales_recognitions r ON r.unit_id=unit.id
                WHERE unit.account_id=a.id AND unit.state='active')) AS reopened,
        (f.units > 0 AND f.balance <= 0 AND a.mode='takeaway'
            AND NOT EXISTS(SELECT FROM app.takeaway_deliveries d WHERE d.account_id=a.id)) AS paid_not_delivered,
        f.units,f.total::text,f.paid::text,f.balance::text
    FROM app.restaurant_accounts a
    CROSS JOIN LATERAL (` + payments.AccountStandingSQL("a.id") + `) f
    LEFT JOIN app.restaurant_tables t ON t.id=a.table_id
    LEFT JOIN app.restaurant_areas area ON area.id=t.area_id
    WHERE a.state='open'
    ORDER BY a.created_at,a.id`

// OpenAccounts arma la foto de las cuentas abiertas en la instantánea de tx. Devuelve el registro sin versión (la pone
// el motor) y una huella de su contenido que no depende de takenAt, para saber si cambió desde la foto anterior. Sin
// cuentas abiertas, «accounts» va vacía.
func OpenAccounts(ctx context.Context, tx pgx.Tx, takenAt time.Time) (contract.Record, string, error) {
	rows, err := tx.Query(ctx, openAccountsQuery)
	if err != nil {
		return contract.Record{}, "", err
	}
	defer rows.Close()
	accounts := []map[string]any{}
	for rows.Next() {
		var accountID, mode, origin, name, customerName, phone, assignedUserID, total, paid, balance string
		var folio int64
		var units int32
		var tableID, tableName, unionID, unionName, areaID, areaName *string
		var openedAt time.Time
		var reopened, paidNotDelivered bool
		if err := rows.Scan(&accountID, &folio, &mode, &origin, &name, &customerName, &phone, &tableID, &tableName,
			&unionID, &unionName, &areaID, &areaName, &assignedUserID, &openedAt, &reopened, &paidNotDelivered, &units,
			&total, &paid, &balance); err != nil {
			return contract.Record{}, "", err
		}
		accounts = append(accounts, map[string]any{
			"account_id":         accountID,
			"folio":              folio,
			"mode":               mode,
			"origin":             origin,
			"name":               name,
			"customer_name":      customerName,
			"phone":              phone,
			"table_id":           tableID,
			"table_name":         tableName,
			"table_union_id":     unionID,
			"table_union_name":   unionName,
			"area_id":            areaID,
			"area_name":          areaName,
			"assigned_user_id":   assignedUserID,
			"opened_at":          openedAt,
			"reopened":           reopened,
			"paid_not_delivered": paidNotDelivered,
			"units":              units,
			"total":              total,
			"paid":               paid,
			"balance":            balance,
		})
	}
	if err := rows.Err(); err != nil {
		return contract.Record{}, "", err
	}
	data, err := openAccountsType.EncodeData(map[string]any{"taken_at": takenAt, "accounts": accounts})
	if err != nil {
		return contract.Record{}, "", err
	}
	// La huella: los mismos datos con la hora de la foto fija.
	fixed, err := openAccountsType.EncodeData(map[string]any{"taken_at": time.Unix(0, 0), "accounts": accounts})
	if err != nil {
		return contract.Record{}, "", err
	}
	record := contract.Record{Type: contract.TypeOpenAccounts, ID: contract.OpenAccountsID, Data: data}
	return record, contract.SHA256Hex(fixed), nil
}
