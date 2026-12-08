//go:build integration

package operations_test

import (
	"fmt"
	"slices"
	"testing"

	"local/ad-el-pos/server/internal/operations"
)

// Etapa N1 (Fase B, §5 de la especificación) contra PostgreSQL con la API real: la historia de las cancelaciones. Las
// tres escrituras que cancelan unidades guardan en su misma transacción una fila de app.cancellation_lines por versión,
// con el evento, quantity_before por versión (corrección 1 del contrato), las unidades canceladas y la mesa y la unión
// con sus nombres de ese momento, que no cambian aunque después la cuenta cambie de mesa o la unión se deshaga:
//   - item.cancelled en una mesa unida y en una cuenta para llevar (sin mesa);
//   - item.modified que reduce la cantidad (la versión anterior), y uno que solo cambia observaciones (sin fila);
//   - account.cancelled con la misma partida en dos versiones activas (dividir, editar en una, volver a juntar): dos
//     filas, cada una con su cantidad, antes de que SettleEmpty deshaga la unión.
//
// Además: cada unidad cancelada deja un solo renglón unit_cancellation en la tabla de salida, cada renglón de un tipo
// que solo se agrega deja exactamente uno, y «Modificaciones de cantidades» lee la mesa de la fila nueva (una
// cancelación sin fila, como las anteriores a la etapa, conserva la receta de siempre). Usa el fixture de la M1.
func TestStageN1CancellationHistory(t *testing.T) {
	fixture := newStageM1Fixture(t)
	reasons := decodeResponse[[]operations.CancelReason](t, fixture.adminCall(t, "GET", "restaurant/cancel-reasons", nil, 200))

	// 1. item.cancelled: tres refrescos en la Mesa 1, unida con la 2; se cancela uno y después la cuenta se va a la 12.
	cancelled := fixture.sent(t, "Mesa 1", draftLine(fixture.coca, 3))
	union := fixture.joinNow(t, "Mesa 1", "Mesa 2")
	bill := fixture.refresh(t, cancelled.Account.ID)
	line := bill.Lines[0]
	fixture.mutate(t, "POST", "restaurant/accounts/"+bill.Account.ID+"/cancel", map[string]any{
		"revision": bill.Account.Revision, "version_id": line.VersionID, "quantity": 1, "reason": "Refresco servido de más",
	}, 200)
	fixture.move(t, cancelled.Account.ID, "Mesa 12")
	if fixture.union(t, "Mesa 1") != nil {
		t.Fatal("la unión debía deshacerse al irse su única cuenta")
	}
	rows := fixture.history(t, cancelled.Account.ID)
	expectHistory(t, "item.cancelled", rows, []historyRow{{
		EventID: fixture.lastEvent(t, cancelled.Account.ID, "item.cancelled"), VersionID: line.VersionID, ItemID: line.ItemID,
		QuantityBefore: 3, Units: fixture.cancelledUnits(t, cancelled.Account.ID, line.VersionID),
		TableID: someText(fixture.id("Mesa 1")), TableName: someText("Mesa 1"), UnionID: someText(union.ID), UnionName: someText("Mesa 1 + 2"),
	}})

	// 2. item.modified: cuatro refrescos en la Mesa 4 se reducen a uno; las tres retiradas conservan la versión anterior.
	// Después, la cuenta se va a la Mesa 6.
	modified := fixture.sent(t, "Mesa 4", draftLine(fixture.coca, 4))
	bill = fixture.refresh(t, modified.Account.ID)
	previous := bill.Lines[0]
	request := previous.Request
	request.Quantity = 1
	fixture.edit(t, modified.Account.ID, previous.VersionID, request)
	fixture.move(t, modified.Account.ID, "Mesa 6")
	expectHistory(t, "item.modified", fixture.history(t, modified.Account.ID), []historyRow{{
		EventID: fixture.lastEvent(t, modified.Account.ID, "item.modified"), VersionID: previous.VersionID, ItemID: previous.ItemID,
		QuantityBefore: 4, Units: fixture.cancelledUnits(t, modified.Account.ID, previous.VersionID),
		TableID: someText(fixture.id("Mesa 4")), TableName: someText("Mesa 4"),
	}})
	if units := len(fixture.history(t, modified.Account.ID)[0].Units); units != 3 {
		t.Fatalf("la modificación retiró %d unidades, se esperaban 3", units)
	}

	// 3. account.cancelled con la misma partida en dos versiones activas: cinco hamburguesas en la Mesa 7; dos se dividen
	// a otra cuenta, ahí se editan sus observaciones (pasan a una versión nueva, sin fila: no se canceló nada) y se
	// vuelven a juntar. La Mesa 7 se une con la 8 y la cuenta se cancela completa.
	whole := fixture.sent(t, "Mesa 7", draftLine(fixture.hamburguesa, 5))
	bill = fixture.refresh(t, whole.Account.ID)
	original := bill.Lines[0]
	pair := decodeResponse[struct {
		Source operations.Bill `json:"source"`
		Target operations.Bill `json:"target"`
	}](t, fixture.mutate(t, "POST", "restaurant/accounts/"+whole.Account.ID+"/split", operations.TransferInput{
		Mutation:   operations.Mutation{Revision: bill.Account.Revision},
		NewAccount: &operations.AccountInput{Name: "Dividida N1"},
		Selections: []operations.Selection{{VersionID: original.VersionID, Quantity: 2}},
	}, 200))
	split := pair.Target.Account.ID
	splitLine := fixture.refresh(t, split).Lines[0]
	notes := splitLine.Request
	notes.Quantity = splitLine.Quantity
	notes.Customization.Notes = "Sin cebolla"
	fixture.edit(t, split, splitLine.VersionID, notes)
	if rows := fixture.history(t, split); len(rows) != 0 {
		t.Fatalf("una modificación sin unidades retiradas no tiene historia: %+v", rows)
	}
	source, target := fixture.refresh(t, split), fixture.refresh(t, whole.Account.ID)
	fixture.mutate(t, "POST", "restaurant/accounts/"+split+"/merge", map[string]any{
		"revision": source.Account.Revision, "target_account_id": target.Account.ID, "target_revision": target.Account.Revision,
	}, 200)
	bill = fixture.refresh(t, whole.Account.ID)
	quantities := map[string]int{}
	for _, active := range bill.Lines {
		if active.State == "active" && active.ItemID == original.ItemID {
			quantities[active.VersionID] = active.Quantity
		}
	}
	if len(quantities) != 2 || quantities[original.VersionID] != 3 || splitLine.Quantity != 2 {
		t.Fatalf("la cuenta debía tener la misma partida en dos versiones activas (3 y 2): %v", quantities)
	}
	edited := ""
	for version := range quantities {
		if version != original.VersionID {
			edited = version
		}
	}
	if quantities[edited] != 2 {
		t.Fatalf("la versión editada debía conservar sus dos unidades: %v", quantities)
	}
	wholeUnion := fixture.joinNow(t, "Mesa 7", "Mesa 8")
	fixture.mutate(t, "POST", "restaurant/accounts/"+whole.Account.ID+"/cancel-account", map[string]any{
		"revision": fixture.refresh(t, whole.Account.ID).Account.Revision, "reason_id": reasons[0].ID, "description": "Prueba N1",
	}, 200)
	if fixture.union(t, "Mesa 7") != nil {
		t.Fatal("la unión debía deshacerse al cancelarse su única cuenta")
	}
	event := fixture.lastEvent(t, whole.Account.ID, "account.cancelled")
	expectHistory(t, "account.cancelled", fixture.history(t, whole.Account.ID), []historyRow{
		{EventID: event, VersionID: original.VersionID, ItemID: original.ItemID, QuantityBefore: 3,
			Units: fixture.cancelledUnits(t, whole.Account.ID, original.VersionID), TableID: someText(fixture.id("Mesa 7")),
			TableName: someText("Mesa 7"), UnionID: someText(wholeUnion.ID), UnionName: someText("Mesa 7 + 8")},
		{EventID: event, VersionID: edited, ItemID: original.ItemID, QuantityBefore: 2,
			Units: fixture.cancelledUnits(t, whole.Account.ID, edited), TableID: someText(fixture.id("Mesa 7")),
			TableName: someText("Mesa 7"), UnionID: someText(wholeUnion.ID), UnionName: someText("Mesa 7 + 8")},
	})
	var savedUnion string
	if err := fixture.pool.QueryRow(fixture.ctx, "SELECT table_union_name FROM app.account_cancellations WHERE account_id=$1",
		whole.Account.ID).Scan(&savedUnion); err != nil || savedUnion != "Mesa 7 + 8" {
		t.Fatalf("account_cancellations y la historia guardan la misma unión: %q %v", savedUnion, err)
	}

	// 4. item.cancelled en una cuenta para llevar: sin mesa ni unión.
	takeaway := fixture.takeaway(t, "Para llevar N1", draftLine(fixture.coca, 2))
	bill = fixture.refresh(t, takeaway)
	fixture.mutate(t, "POST", "restaurant/accounts/"+takeaway+"/cancel", map[string]any{
		"revision": bill.Account.Revision, "version_id": bill.Lines[0].VersionID, "quantity": 2, "reason": "Cliente ya no lo quiso",
	}, 200)
	expectHistory(t, "item.cancelled para llevar", fixture.history(t, takeaway), []historyRow{{
		EventID: fixture.lastEvent(t, takeaway, "item.cancelled"), VersionID: bill.Lines[0].VersionID,
		ItemID: bill.Lines[0].ItemID, QuantityBefore: 2, Units: fixture.cancelledUnits(t, takeaway, bill.Lines[0].VersionID),
	}})

	// Las dos cuentas que siguen abiertas se cobran: la tabla de salida recibe también la venta.
	fixture.pay(t, cancelled.Account.ID)
	fixture.pay(t, modified.Account.ID)
	t.Run("cada unidad cancelada deja un renglón unit_cancellation y los que solo se agregan, uno por renglón", func(t *testing.T) {
		expectStageN1Outbox(t, fixture)
	})
	t.Run("«Modificaciones de cantidades» lee la mesa de la fila nueva", func(t *testing.T) {
		expectStageN1Report(t, fixture, cancelled.Account.Folio, modified.Account.Folio, whole.Account.Folio, modified.Account.ID)
	})
}

// historyRow es una fila de app.cancellation_lines.
type historyRow struct {
	EventID, VersionID, ItemID string
	QuantityBefore             int
	Units                      []string
	TableID, TableName         *string
	UnionID, UnionName         *string
}

func someText(value string) *string { return &value }

func (fixture *stageM1Fixture) history(t *testing.T, accountID string) []historyRow {
	t.Helper()
	rows, err := fixture.pool.Query(fixture.ctx, `SELECT event_id::text,version_id::text,item_id::text,quantity_before,
            ARRAY(SELECT unit::text FROM unnest(unit_ids) unit ORDER BY 1),table_id::text,table_name,table_union_id::text,
            table_union_name
        FROM app.cancellation_lines WHERE account_id=$1 ORDER BY quantity_before DESC,version_id`, accountID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	result := []historyRow{}
	for rows.Next() {
		var row historyRow
		if err := rows.Scan(&row.EventID, &row.VersionID, &row.ItemID, &row.QuantityBefore, &row.Units, &row.TableID,
			&row.TableName, &row.UnionID, &row.UnionName); err != nil {
			t.Fatal(err)
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return result
}

// cancelledUnits son las unidades canceladas de esa versión en la cuenta, en orden.
func (fixture *stageM1Fixture) cancelledUnits(t *testing.T, accountID, versionID string) []string {
	t.Helper()
	var units []string
	if err := fixture.pool.QueryRow(fixture.ctx, `SELECT coalesce(array_agg(id::text ORDER BY id::text),'{}') FROM app.restaurant_item_units
        WHERE account_id=$1 AND version_id=$2 AND state='cancelled'`, accountID, versionID).Scan(&units); err != nil {
		t.Fatal(err)
	}
	return units
}

// lastEvent es el último evento de ese tipo de la cuenta.
func (fixture *stageM1Fixture) lastEvent(t *testing.T, accountID, kind string) string {
	t.Helper()
	var id string
	if err := fixture.pool.QueryRow(fixture.ctx, `SELECT id::text FROM app.restaurant_events WHERE account_id=$1 AND kind=$2
        ORDER BY sequence DESC LIMIT 1`, accountID, kind).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// move cambia la cuenta de mesa.
func (fixture *stageM1Fixture) move(t *testing.T, accountID, table string) {
	t.Helper()
	fixture.mutate(t, "POST", "restaurant/accounts/"+accountID+"/move", map[string]any{
		"revision": fixture.refresh(t, accountID).Account.Revision, "table_id": fixture.id(table),
	}, 200)
}

// edit modifica una partida enviada con «Modificar» (previsualizar y confirmar con la huella).
func (fixture *stageM1Fixture) edit(t *testing.T, accountID, versionID string, request any) {
	t.Helper()
	body := map[string]any{"revision": fixture.refresh(t, accountID).Account.Revision, "version_id": versionID, "line": request,
		"reason": "El cliente pidió menos"}
	path := "restaurant/accounts/" + accountID
	body["expected_fingerprint"] = decodeResponse[operations.QuoteResult](t, fixture.adminCall(t, "POST", path+"/edit-preview", body, 200)).Fingerprint
	fixture.mutate(t, "POST", path+"/edit", body, 200)
}

func expectHistory(t *testing.T, name string, got, want []historyRow) {
	t.Helper()
	show := func(rows []historyRow) string {
		result := ""
		for _, row := range rows {
			value := func(pointer *string) string {
				if pointer == nil {
					return "NULL"
				}
				return *pointer
			}
			result += fmt.Sprintf("\n  {%s %s %s antes=%d unidades=%v mesa=%s %s unión=%s %s}", row.EventID, row.VersionID, row.ItemID,
				row.QuantityBefore, row.Units, value(row.TableID), value(row.TableName), value(row.UnionID), value(row.UnionName))
		}
		return result
	}
	if show(got) != show(want) {
		t.Fatalf("%s: historia de la cancelación:\nreal%s\nesperada%s", name, show(got), show(want))
	}
	for _, row := range got {
		if len(row.Units) == 0 {
			t.Fatalf("%s: una fila sin unidades", name)
		}
	}
}

// expectStageN1Outbox: cada unidad cancelada tiene exactamente un renglón unit_cancellation (su id), cada renglón de las
// tablas de tipos que solo se agregan tocadas por la prueba tiene exactamente uno (ninguno borrado) y cada cuenta, turno
// y versión de partida está en la tabla de salida con su id.
func expectStageN1Outbox(t *testing.T, fixture *stageM1Fixture) {
	t.Helper()
	compare := func(name, table, outbox string) {
		t.Helper()
		var missing, extra int
		if err := fixture.pool.QueryRow(fixture.ctx, `WITH real AS (`+table+`), sent AS (`+outbox+`)
            SELECT (SELECT count(*) FROM (SELECT id FROM real EXCEPT ALL SELECT id FROM sent) x)::int,
                (SELECT count(*) FROM (SELECT id FROM sent EXCEPT ALL SELECT id FROM real) y)::int`).Scan(&missing, &extra); err != nil {
			t.Fatal(err)
		}
		if missing != 0 || extra != 0 {
			t.Fatalf("%s: %d renglones sin su renglón de salida y %d renglones de salida de más", name, missing, extra)
		}
	}
	var cancelledUnits int
	if err := fixture.pool.QueryRow(fixture.ctx, "SELECT count(*)::int FROM app.restaurant_item_units WHERE state='cancelled'").
		Scan(&cancelledUnits); err != nil || cancelledUnits != 1+3+5+2 {
		t.Fatalf("unidades canceladas: %d %v", cancelledUnits, err)
	}
	compare("unit_cancellation", "SELECT id::text AS id FROM app.restaurant_item_units WHERE state='cancelled'",
		"SELECT record_id AS id FROM app.cloud_outbox WHERE record_type='unit_cancellation'")
	for _, table := range []string{"restaurant_item_versions", "payments", "sales_recognitions", "cash_movements",
		"account_cancellations", "cash_shift_reports"} {
		id := "id::text"
		if table == "account_cancellations" {
			id = "account_id::text"
		}
		compare(table, "SELECT "+id+" AS id FROM app."+table,
			"SELECT record_id AS id FROM app.cloud_outbox WHERE record_type='"+table+"'")
	}
	var deleted, payments int
	if err := fixture.pool.QueryRow(fixture.ctx, `SELECT count(*) FILTER (WHERE deleted)::int,
        count(*) FILTER (WHERE record_type='payments')::int FROM app.cloud_outbox`).Scan(&deleted, &payments); err != nil ||
		deleted != 0 || payments < 2 {
		t.Fatalf("renglones borrados %d (ninguno se borró) y cobros %d: %v", deleted, payments, err)
	}
	for _, table := range []string{"restaurant_accounts", "cash_shifts", "restaurant_tables", "restaurant_areas"} {
		compare(table, "SELECT id::text AS id FROM app."+table,
			"SELECT DISTINCT record_id AS id FROM app.cloud_outbox WHERE record_type='"+table+"'")
	}
}

// expectStageN1Report: «Modificaciones de cantidades» muestra la mesa y la unión de la fila nueva (no la mesa actual de
// la cuenta) y quantity_before por versión; sin la fila (como una cancelación anterior a la etapa), la receta de placeAt.
func expectStageN1Report(t *testing.T, fixture *stageM1Fixture, cancelledFolio, modifiedFolio, wholeFolio int64, modifiedID string) {
	t.Helper()
	type report struct {
		Rows []map[string]any `json:"rows"`
	}
	run := func() report {
		return decodeResponse[report](t, fixture.adminCall(t, "GET", "reports/run/products.quantity_changes", nil, 200))
	}
	find := func(result report, folio int64) []map[string]any {
		found := []map[string]any{}
		for _, row := range result.Rows {
			if fmt.Sprint(row["folio"]) == fmt.Sprint(folio) {
				found = append(found, row)
			}
		}
		return found
	}
	result := run()
	expect := func(name string, rows []map[string]any, places []string, previous []string) {
		t.Helper()
		gotPlaces, gotPrevious := []string{}, []string{}
		for _, row := range rows {
			gotPlaces = append(gotPlaces, fmt.Sprint(row["place"]))
			gotPrevious = append(gotPrevious, fmt.Sprint(row["previous_quantity"]))
		}
		slices.Sort(gotPrevious)
		if !slices.Equal(gotPlaces, places) || !slices.Equal(gotPrevious, previous) {
			t.Fatalf("%s: lugares %v y cantidades anteriores %v, se esperaban %v y %v", name, gotPlaces, gotPrevious, places, previous)
		}
	}
	expect("item.cancelled en la unión", find(result, cancelledFolio), []string{"Mesa 1 + 2"}, []string{"3"})
	expect("item.modified", find(result, modifiedFolio), []string{"Mesa 4"}, []string{"4"})
	expect("account.cancelled en dos versiones", find(result, wholeFolio), []string{"Mesa 7 + 8", "Mesa 7 + 8"}, []string{"2", "3"})
	// Sin la fila, la modificación muestra lo que mostraba antes de la etapa: la mesa actual de la cuenta.
	if _, err := fixture.pool.Exec(fixture.ctx, "DELETE FROM app.cancellation_lines WHERE account_id=$1", modifiedID); err != nil {
		t.Fatal(err)
	}
	expect("item.modified sin fila", find(run(), modifiedFolio), []string{"Mesa 6"}, []string{"4"})
}
