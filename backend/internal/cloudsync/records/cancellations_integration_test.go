//go:build integration

package records_test

// unit_cancellation contra PostgreSQL con las rutas reales de operations (etapa N1, Fase D): los tres caminos que
// cancelan unidades, la misma partida en dos versiones activas al cancelar la cuenta, una cuenta en una unión, una
// cancelación «anterior a la etapa» (sin fila de historia) armada con la receta del reporte, y que los registros dicen
// lo mismo que «Modificaciones de cantidades» y «Productos cancelados». Después se borra toda la historia y los
// registros se vuelven a armar con la receta: el evento, la versión y la cantidad anterior no cambian.

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/records"
	"local/ad-el-pos/server/internal/operations"
)

// unitCancellation es «data» de un unit_cancellation.
type unitCancellation struct {
	UnitID            string  `json:"unit_id"`
	AccountID         string  `json:"account_id"`
	AccountFolio      int64   `json:"account_folio"`
	ProductID         string  `json:"product_id"`
	ProductName       string  `json:"product_name"`
	ProductCode       *string `json:"product_code"`
	VariantID         *string `json:"variant_id"`
	VariantName       *string `json:"variant_name"`
	CategoryID        *string `json:"category_id"`
	CategoryName      *string `json:"category_name"`
	Subtotal          string  `json:"subtotal"`
	Discount          string  `json:"discount"`
	Total             string  `json:"total"`
	CancelledAt       string  `json:"cancelled_at"`
	EventKind         string  `json:"event_kind"`
	Reason            *string `json:"reason"`
	AuthorID          string  `json:"author_id"`
	AuthorizedBy      *string `json:"authorized_by"`
	DeviceID          string  `json:"device_id"`
	ReleasedToKitchen bool    `json:"released_to_kitchen"`
	EventID           *string `json:"event_id"`
	ItemID            *string `json:"item_id"`
	VersionID         *string `json:"version_id"`
	QuantityBefore    *int    `json:"quantity_before"`
	TableID           *string `json:"table_id"`
	TableName         *string `json:"table_name"`
	TableUnionID      *string `json:"table_union_id"`
	TableUnionName    *string `json:"table_union_name"`
}

func show(value *string) string {
	if value == nil {
		return "NULL"
	}
	return *value
}

func some(value string) *string {
	return &value
}

// expectValid revisa un registro como la nube: sin cuarentena y sin columnas descartadas.
func expectValid(t *testing.T, record contract.Record) {
	t.Helper()
	checked := contract.CheckRecord(&record)
	if checked.Problem != nil || len(checked.Dropped) != 0 || checked.Type == nil {
		t.Fatalf("%s %s no pasa la revisión de la nube: %+v %v", record.Type, record.ID, checked.Problem, checked.Dropped)
	}
}

func decodeCancellations(t *testing.T, list []contract.Record) map[string]unitCancellation {
	t.Helper()
	result := map[string]unitCancellation{}
	for _, record := range list {
		expectValid(t, record)
		if record.Type != contract.TypeUnitCancellation || record.Version != 1 || record.Deleted {
			t.Fatalf("registro mal formado: %+v", record)
		}
		var data unitCancellation
		if err := json.Unmarshal(record.Data, &data); err != nil {
			t.Fatal(err)
		}
		if data.UnitID != record.ID {
			t.Fatalf("el id %s no es el de la unidad %s", record.ID, data.UnitID)
		}
		// Lo que el contrato pide enviar siempre que exista: en las cinco cancelaciones de la prueba existe.
		if data.EventID == nil || data.ItemID == nil || data.VersionID == nil || data.QuantityBefore == nil ||
			data.EventKind == "" || data.AuthorID == "" || data.DeviceID == "" {
			t.Fatalf("%s: faltan datos del evento: %+v", record.ID, data)
		}
		result[record.ID] = data
	}
	return result
}

// cancelledUnits son las unidades canceladas de una cuenta, en orden de id.
func (fixture *recordsFixture) cancelledUnits(t *testing.T, accountID string) []string {
	t.Helper()
	var units []string
	if err := fixture.pool.QueryRow(fixture.ctx, `SELECT coalesce(array_agg(id::text ORDER BY id),'{}') FROM app.restaurant_item_units
        WHERE account_id=$1 AND state='cancelled'`, accountID).Scan(&units); err != nil {
		t.Fatal(err)
	}
	return units
}

func (fixture *recordsFixture) lastEvent(t *testing.T, accountID, kind string) string {
	t.Helper()
	return fixture.scalar(t, `SELECT id::text FROM app.restaurant_events WHERE account_id=$1 AND kind=$2
        ORDER BY sequence DESC LIMIT 1`, accountID, kind)
}

// readCancellations arma los registros de todas las unidades canceladas por id y por páginas, y comprueba que las
// dos lecturas y el conteo coinciden.
func (fixture *recordsFixture) readCancellations(t *testing.T) map[string]unitCancellation {
	t.Helper()
	var all []string
	if err := fixture.pool.QueryRow(fixture.ctx, `SELECT array_agg(id::text ORDER BY id) FROM app.restaurant_item_units
        WHERE state='cancelled'`).Scan(&all); err != nil {
		t.Fatal(err)
	}
	active := fixture.scalar(t, `SELECT id::text FROM app.restaurant_item_units WHERE state='active' LIMIT 1`)
	var byID, paged []contract.Record
	var count int64
	// Repetidas, una que no existe y una activa: solo las canceladas, una vez (la primera), en el orden pedido.
	requested := append(append([]string{}, all...), all[0], randomID(), active)
	slices.Reverse(requested)
	order := []string{}
	for _, id := range requested {
		if slices.Contains(all, id) && !slices.Contains(order, id) {
			order = append(order, id)
		}
	}
	fixture.readOnly(t, func(tx pgx.Tx) {
		var err error
		byID, err = records.UnitCancellations(fixture.ctx, tx, requested)
		if err != nil {
			t.Fatal(err)
		}
		count, err = records.CountUnitCancellations(fixture.ctx, tx)
		if err != nil {
			t.Fatal(err)
		}
		after := ""
		for page := 0; ; page++ {
			list, last, err := records.UnitCancellationPage(fixture.ctx, tx, after, 4)
			if err != nil {
				t.Fatal(err)
			}
			paged = append(paged, list...)
			if len(list) < 4 {
				if len(list) == 0 && last != "" {
					t.Fatal("una página vacía no tiene última llave")
				}
				break
			}
			if last != list[len(list)-1].ID || last <= after {
				t.Fatalf("la última llave de la página %d no avanza: %q", page, last)
			}
			after = last
		}
		if _, err := records.UnitCancellations(fixture.ctx, tx, []string{"no-es-un-uuid"}); !errors.Is(err, contract.ErrInvalidRecordID) {
			t.Fatalf("un id mal formado debía rechazarse: %v", err)
		}
		if _, _, err := records.UnitCancellationPage(fixture.ctx, tx, "", 0); err == nil {
			t.Fatal("una página de cero debía rechazarse")
		}
	})
	if int(count) != len(all) || len(byID) != len(all) || len(paged) != len(all) {
		t.Fatalf("unidades canceladas %d, por id %d, por páginas %d, conteo %d", len(all), len(byID), len(paged), count)
	}
	for index := range all {
		if byID[index].ID != order[index] || paged[index].ID != all[index] {
			t.Fatalf("orden: por id %s (se pidió %s), por página %s (llave %s)", byID[index].ID, order[index],
				paged[index].ID, all[index])
		}
	}
	decoded := decodeCancellations(t, byID)
	for _, record := range paged {
		other := byID[slices.IndexFunc(byID, func(item contract.Record) bool { return item.ID == record.ID })]
		if string(other.Data) != string(record.Data) {
			t.Fatalf("%s: la página y la lectura por id difieren:\n%s\n%s", record.ID, record.Data, other.Data)
		}
	}
	return decoded
}

// scenario es una cancelación de la prueba con lo que deben decir sus registros.
type scenario struct {
	name      string
	accountID string
	kind      string
	reason    string
	// versions: versión → cantidad anterior y unidades canceladas de esa versión.
	versions    map[string][2]int
	itemID      string
	product     string
	code        string
	variantID   *string
	variantName *string
	categoryID  string
	category    string
	subtotal    string
	tableID     *string
	tableName   *string
	unionID     *string
	unionName   *string
	released    bool
}

func expectScenario(t *testing.T, fixture *recordsFixture, found map[string]unitCancellation, item scenario) {
	t.Helper()
	units := fixture.cancelledUnits(t, item.accountID)
	event := fixture.lastEvent(t, item.accountID, item.kind)
	adminID := fixture.scalar(t, "SELECT id::text FROM app.users WHERE username='admin'")
	folio := fixture.scalar(t, "SELECT folio::text FROM app.restaurant_accounts WHERE id=$1", item.accountID)
	byVersion := map[string]int{}
	for _, unit := range units {
		record, ok := found[unit]
		if !ok {
			t.Fatalf("%s: la unidad %s no tiene registro", item.name, unit)
		}
		var cancelledAt, subtotal, discount, total string
		if err := fixture.pool.QueryRow(fixture.ctx, `SELECT cancelled_at,subtotal::text,discount::text,total::text
            FROM app.restaurant_item_units WHERE id=$1`, unit).Scan(scanInstant(&cancelledAt), &subtotal, &discount, &total); err != nil {
			t.Fatal(err)
		}
		released := fixture.scalar(t, "SELECT EXISTS(SELECT FROM app.kitchen_unit_releases WHERE unit_id=$1)::text", unit) == "true"
		expected := map[string][2]string{
			"account_id":      {record.AccountID, item.accountID},
			"account_folio":   {fmt.Sprint(record.AccountFolio), folio},
			"product_name":    {record.ProductName, item.product},
			"product_code":    {show(record.ProductCode), item.code},
			"variant_id":      {show(record.VariantID), show(item.variantID)},
			"variant_name":    {show(record.VariantName), show(item.variantName)},
			"category_id":     {show(record.CategoryID), item.categoryID},
			"category_name":   {show(record.CategoryName), item.category},
			"importes":        {record.Subtotal + " " + record.Discount + " " + record.Total, subtotal + " " + discount + " " + total},
			"subtotal":        {record.Subtotal, item.subtotal},
			"cancelled_at":    {record.CancelledAt, cancelledAt},
			"event_kind":      {record.EventKind, item.kind},
			"reason":          {show(record.Reason), item.reason},
			"author_id":       {record.AuthorID, adminID},
			"authorized_by":   {show(record.AuthorizedBy), "NULL"},
			"device_id":       {record.DeviceID, fixture.admin.deviceID},
			"released":        {fmt.Sprint(record.ReleasedToKitchen), fmt.Sprint(released)},
			"released (caso)": {fmt.Sprint(record.ReleasedToKitchen), fmt.Sprint(item.released)},
			"event_id":        {show(record.EventID), event},
			"item_id":         {show(record.ItemID), item.itemID},
			"table_id":        {show(record.TableID), show(item.tableID)},
			"table_name":      {show(record.TableName), show(item.tableName)},
			"table_union_id":  {show(record.TableUnionID), show(item.unionID)},
			"union_name":      {show(record.TableUnionName), show(item.unionName)},
		}
		for field, pair := range expected {
			if pair[0] != pair[1] {
				t.Errorf("%s, unidad %s: %s = %q, se esperaba %q", item.name, unit, field, pair[0], pair[1])
			}
		}
		version := show(record.VersionID)
		want, known := item.versions[version]
		if !known || *record.QuantityBefore != want[0] {
			t.Errorf("%s, unidad %s: versión %s con cantidad anterior %d; se esperaban %v", item.name, unit, version,
				*record.QuantityBefore, item.versions)
		}
		byVersion[version]++
	}
	for version, want := range item.versions {
		if byVersion[version] != want[1] {
			t.Errorf("%s: la versión %s tiene %d unidades canceladas, se esperaban %d", item.name, version, byVersion[version],
				want[1])
		}
	}
}

// scanInstant lee un instante y lo escribe con el formato del contrato.
type instantText struct {
	target *string
}

func scanInstant(target *string) *instantText {
	return &instantText{target: target}
}

func (scanner *instantText) Scan(source any) error {
	instant, ok := source.(time.Time)
	if !ok {
		return fmt.Errorf("se esperaba un instante: %T", source)
	}
	*scanner.target = contract.FormatInstant(instant)
	return nil
}

func TestStageN1UnitCancellations(t *testing.T) {
	fixture := newRecordsFixture(t)
	reasons := decode[[]operations.CancelReason](t, fixture.get(t, "restaurant/cancel-reasons"))
	tableID := func(name string) *string {
		return some(fixture.tables[name].ID)
	}

	// 1. item.cancelled en una unión: tres refrescos en la Mesa 1, unida con la 2; se cancela uno y después la cuenta se
	// va a la 12 (la unión se deshace). El registro dice la mesa y la unión de ese momento.
	unionBill := fixture.account(t, "Unión N1", "Mesa 1", nil, line(fixture.soda, 3))
	firstUnion := fixture.join(t, "Mesa 1", "Mesa 2")
	soda := activeLine(t, fixture.refresh(t, unionBill.Account.ID), fixture.soda.ID)
	fixture.cancelUnits(t, unionBill.Account.ID, soda.VersionID, 1, "Refresco servido de más")
	fixture.move(t, unionBill.Account.ID, "Mesa 12")

	// 2. item.modified con variante: cuatro hamburguesas dobles en la Mesa 4 se reducen a una; las tres retiradas
	// conservan la versión anterior. Después la cuenta se va a la Mesa 6.
	modified := fixture.account(t, "Modificada N1", "Mesa 4", nil, fixture.doubleBurgers(4))
	burger := activeLine(t, modified, fixture.burger.ID)
	fewer := burger.Request
	fewer.Quantity = 1
	fixture.edit(t, modified.Account.ID, burger.VersionID, fewer, "El cliente pidió menos")
	fixture.move(t, modified.Account.ID, "Mesa 6")

	// 3. account.cancelled con la misma partida en dos versiones activas: cinco hamburguesas en la Mesa 7; dos se dividen
	// a otra cuenta, ahí se cambian sus indicaciones (versión nueva, sin cancelar nada) y se vuelven a juntar. La Mesa 7
	// se une con la 8 y la cuenta se cancela completa.
	whole := fixture.account(t, "Cancelada N1", "Mesa 7", nil, line(fixture.burger, 5))
	original := activeLine(t, whole, fixture.burger.ID)
	pair := decode[struct {
		Target operations.Bill `json:"target"`
	}](t, fixture.mutate(t, "POST", "restaurant/accounts/"+whole.Account.ID+"/split", map[string]any{
		"revision":    fixture.refresh(t, whole.Account.ID).Account.Revision,
		"new_account": map[string]any{"name": "Dividida N1"},
		"selections":  []map[string]any{{"version_id": original.VersionID, "quantity": 2}},
	}))
	split := pair.Target.Account.ID
	splitLine := activeLine(t, fixture.refresh(t, split), fixture.burger.ID)
	notes := splitLine.Request
	notes.Quantity = splitLine.Quantity
	notes.Customization.Notes = "Sin cebolla"
	fixture.edit(t, split, splitLine.VersionID, notes, "Cambio de indicaciones")
	source, target := fixture.refresh(t, split), fixture.refresh(t, whole.Account.ID)
	fixture.mutate(t, "POST", "restaurant/accounts/"+split+"/merge", map[string]any{
		"revision": source.Account.Revision, "target_account_id": target.Account.ID, "target_revision": target.Account.Revision,
	})
	edited := ""
	for _, item := range fixture.refresh(t, whole.Account.ID).Lines {
		if item.State == "active" && item.ItemID == original.ItemID && item.VersionID != original.VersionID {
			edited = item.VersionID
		}
	}
	if edited == "" {
		t.Fatal("la cuenta debía tener la misma partida en dos versiones activas")
	}
	secondUnion := fixture.join(t, "Mesa 7", "Mesa 8")
	fixture.mutate(t, "POST", "restaurant/accounts/"+whole.Account.ID+"/cancel-account", map[string]any{
		"revision": fixture.refresh(t, whole.Account.ID).Account.Revision, "reason_id": reasons[0].ID, "description": "Prueba N1",
	})

	// 4. Una cancelación «anterior a la etapa»: dos refrescos en la Mesa 9, unida con la 10; se cancela uno y después se
	// quita la Mesa 10 (la unión se deshace y la cuenta sigue en la 9). Se borra su fila de historia, como si fuera de
	// antes de la etapa: el registro sale de la receta del reporte.
	before := fixture.account(t, "Anterior N1", "Mesa 9", nil, line(fixture.soda, 2))
	thirdUnion := fixture.join(t, "Mesa 9", "Mesa 10")
	beforeSoda := activeLine(t, fixture.refresh(t, before.Account.ID), fixture.soda.ID)
	fixture.cancelUnits(t, before.Account.ID, beforeSoda.VersionID, 1, "Cancelación anterior a la etapa")
	fixture.removeFromUnion(t, thirdUnion, "Mesa 10")
	if _, err := fixture.pool.Exec(fixture.ctx, "DELETE FROM app.cancellation_lines WHERE account_id=$1", before.Account.ID); err != nil {
		t.Fatal(err)
	}

	// 5. Para llevar, programada para dentro de 12 horas (todavía no se libera a cocina): se cancelan sus dos refrescos.
	location, _ := time.LoadLocation("America/Monterrey")
	later := time.Now().In(location).Add(12 * time.Hour).Truncate(time.Minute).Format("2006-01-02T15:04")
	takeaway := fixture.account(t, "Programada N1", "", map[string]any{"scheduled_local": later, "schedule_kind": "preparation"},
		line(fixture.soda, 2))
	takeawaySoda := activeLine(t, takeaway, fixture.soda.ID)
	fixture.cancelUnits(t, takeaway.Account.ID, takeawaySoda.VersionID, 2, "Cliente ya no lo quiso")

	scenarios := []scenario{
		{name: "item.cancelled en la unión", accountID: unionBill.Account.ID, kind: "item.cancelled",
			reason: "Refresco servido de más", versions: map[string][2]int{soda.VersionID: {3, 1}}, itemID: soda.ItemID,
			product: "Refresco N1", code: "REFR-N1", categoryID: fixture.drinks.ID, category: "Bebidas N1", subtotal: "35.00",
			tableID: tableID("Mesa 1"), tableName: some("Mesa 1"), unionID: some(firstUnion.ID), unionName: some("Mesa 1 + 2"),
			released: true},
		{name: "item.modified con variante", accountID: modified.Account.ID, kind: "item.modified",
			reason: "El cliente pidió menos", versions: map[string][2]int{burger.VersionID: {4, 3}}, itemID: burger.ItemID,
			product: "Hamburguesa N1", code: "HAMB-N1", variantID: some(fixture.double.ID), variantName: some("Doble"),
			categoryID: fixture.meals.ID, category: "Platillos N1", subtotal: "150.00", tableID: tableID("Mesa 4"),
			tableName: some("Mesa 4"), released: true},
		{name: "account.cancelled en dos versiones", accountID: whole.Account.ID, kind: "account.cancelled",
			reason: reasons[0].Name, versions: map[string][2]int{original.VersionID: {3, 3}, edited: {2, 2}},
			itemID: original.ItemID, product: "Hamburguesa N1", code: "HAMB-N1", categoryID: fixture.meals.ID,
			category: "Platillos N1", subtotal: "120.00", tableID: tableID("Mesa 7"), tableName: some("Mesa 7"),
			unionID: some(secondUnion.ID), unionName: some("Mesa 7 + 8"), released: true},
		{name: "anterior a la etapa (receta del reporte)", accountID: before.Account.ID, kind: "item.cancelled",
			reason: "Cancelación anterior a la etapa", versions: map[string][2]int{beforeSoda.VersionID: {2, 1}},
			itemID: beforeSoda.ItemID, product: "Refresco N1", code: "REFR-N1", categoryID: fixture.drinks.ID,
			category: "Bebidas N1", subtotal: "35.00", tableID: tableID("Mesa 9"), tableName: some("Mesa 9"),
			unionID: some(thirdUnion.ID), unionName: some("Mesa 9 + 10"), released: true},
		{name: "para llevar sin liberar", accountID: takeaway.Account.ID, kind: "item.cancelled",
			reason: "Cliente ya no lo quiso", versions: map[string][2]int{takeawaySoda.VersionID: {2, 2}},
			itemID: takeawaySoda.ItemID, product: "Refresco N1", code: "REFR-N1", categoryID: fixture.drinks.ID,
			category: "Bebidas N1", subtotal: "35.00", released: false},
	}

	withHistory := fixture.readCancellations(t)
	if len(withHistory) != 1+3+5+1+2 {
		t.Fatalf("se esperaban 12 unidades canceladas: %d", len(withHistory))
	}
	t.Run("los campos de cada camino", func(t *testing.T) {
		for _, item := range scenarios {
			expectScenario(t, fixture, withHistory, item)
		}
	})
	t.Run("coinciden con «Modificaciones de cantidades» y «Productos cancelados»", func(t *testing.T) {
		expectReports(t, fixture, withHistory)
	})

	// Sin ninguna fila de historia (todas «anteriores a la etapa»): el evento, la versión y la cantidad anterior salen
	// iguales de la receta del reporte en los tres caminos. La mesa es la actual de la cuenta y la unión, la de la hora
	// del evento: lo mismo que muestra el reporte sin la fila.
	if _, err := fixture.pool.Exec(fixture.ctx, "DELETE FROM app.cancellation_lines"); err != nil {
		t.Fatal(err)
	}
	withoutHistory := fixture.readCancellations(t)
	t.Run("sin historia, la receta del reporte", func(t *testing.T) {
		scenarios[0].tableID, scenarios[0].tableName, scenarios[0].unionID, scenarios[0].unionName = tableID("Mesa 12"),
			some("Mesa 12"), nil, nil
		scenarios[1].tableID, scenarios[1].tableName = tableID("Mesa 6"), some("Mesa 6")
		for _, item := range scenarios {
			expectScenario(t, fixture, withoutHistory, item)
		}
		for unit, record := range withoutHistory {
			previous := withHistory[unit]
			record.TableID, record.TableName, record.TableUnionID, record.TableUnionName = previous.TableID, previous.TableName,
				previous.TableUnionID, previous.TableUnionName
			if !reflect.DeepEqual(record, previous) {
				t.Errorf("%s: sin la historia cambió algo más que la mesa:\n%+v\n%+v", unit, record, previous)
			}
		}
		expectReports(t, fixture, withoutHistory)
	})

	// Una unidad cancelada sin ningún evento que la nombre (no la deja ningún camino: se fuerza en la base de la prueba)
	// viaja igual, con los campos del evento en null, y la nube la pone en cuarentena: es la señal del defecto. El conteo
	// sigue siendo el de las unidades canceladas (decisión N1-D-D3).
	t.Run("una unidad cancelada sin evento viaja y la nube la marca", func(t *testing.T) {
		orphan := fixture.scalar(t, `UPDATE app.restaurant_item_units SET state='cancelled',cancelled_at=now()
            WHERE id=(SELECT id FROM app.restaurant_item_units WHERE state='active' ORDER BY id LIMIT 1) RETURNING id::text`)
		fixture.readOnly(t, func(tx pgx.Tx) {
			list, err := records.UnitCancellations(fixture.ctx, tx, []string{orphan})
			if err != nil || len(list) != 1 {
				t.Fatalf("la unidad sin evento debía armarse: %v %d", err, len(list))
			}
			checked := contract.CheckRecord(&list[0])
			if checked.Problem == nil || checked.Problem.Code != contract.ProblemMissingColumn {
				t.Fatalf("la nube debía ponerla en cuarentena por missing_column: %+v", checked.Problem)
			}
			var data unitCancellation
			if err := json.Unmarshal(list[0].Data, &data); err != nil {
				t.Fatal(err)
			}
			if data.EventID != nil || data.QuantityBefore != nil || data.Reason != nil || data.ItemID == nil {
				t.Fatalf("sin evento, sus campos van en null (nunca inventados): %+v", data)
			}
			count, err := records.CountUnitCancellations(fixture.ctx, tx)
			if err != nil || count != int64(len(withoutHistory)+1) {
				t.Fatalf("el conteo debía incluirla: %d %v", count, err)
			}
		})
	})
}

// expectReports compara los registros con los dos reportes de AD-EL POS (renglón por renglón, como multiconjuntos):
//   - «Modificaciones de cantidades»: un renglón por par (event_id, version_id), con la cantidad anterior, la diferencia,
//     el lugar (la unión, la mesa o el origen), el motivo, quién, la terminal, el importe y las liberadas;
//   - «Productos cancelados»: un renglón por unidad, con su hora, importe, motivo, quién y si se liberó.
func expectReports(t *testing.T, fixture *recordsFixture, found map[string]unitCancellation) {
	t.Helper()
	type group struct {
		record   unitCancellation
		units    int
		amount   decimal.Decimal
		released int
	}
	groups := map[string]*group{}
	for _, record := range found {
		key := show(record.EventID) + "|" + show(record.VersionID)
		if groups[key] == nil {
			groups[key] = &group{record: record}
		}
		groups[key].units++
		groups[key].amount = groups[key].amount.Add(decimal.RequireFromString(record.Total))
		if record.ReleasedToKitchen {
			groups[key].released++
		}
	}
	names := func(query string) map[string]string {
		rows, err := fixture.pool.Query(fixture.ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		result := map[string]string{}
		for rows.Next() {
			var key, value string
			if err := rows.Scan(&key, &value); err != nil {
				t.Fatal(err)
			}
			result[key] = value
		}
		return result
	}
	users := names("SELECT id::text,display_name FROM app.users")
	devices := names("SELECT id::text,name FROM app.devices")
	modes := names("SELECT id::text,mode FROM app.restaurant_accounts")
	origins := names("SELECT id::text,origin FROM app.restaurant_accounts")
	place := func(record unitCancellation) string {
		if modes[record.AccountID] != "dine_in" {
			return origins[record.AccountID]
		}
		switch {
		case record.TableUnionName != nil:
			return *record.TableUnionName
		case record.TableName != nil:
			return *record.TableName
		}
		return "Sin mesa"
	}
	amount := func(value any) string {
		return decimal.RequireFromString(text(value)).StringFixed(2)
	}
	expected, got := []string{}, []string{}
	for _, item := range groups {
		record := item.record
		expected = append(expected, strings.Join([]string{fmt.Sprint(record.AccountFolio), record.ProductName,
			fmt.Sprint(*record.QuantityBefore), fmt.Sprint(*record.QuantityBefore - item.units), fmt.Sprint(-item.units),
			item.amount.Neg().StringFixed(2), place(record), show(record.Reason), users[record.AuthorID], devices[record.DeviceID],
			fmt.Sprint(item.released)}, " | "))
	}
	for _, row := range fixture.reportRows(t, "products.quantity_changes", "") {
		got = append(got, strings.Join([]string{text(row["folio"]), text(row["product"]), text(row["previous_quantity"]),
			text(row["new_quantity"]), text(row["difference"]), amount(row["amount_difference"]), text(row["place"]),
			text(row["reason"]), text(row["changed_by"]), text(row["terminal"]), text(row["released_units"])}, " | "))
	}
	expectSameRows(t, "Modificaciones de cantidades", expected, got)

	expected, got = []string{}, []string{}
	for _, record := range found {
		reason := show(record.Reason)
		if record.EventKind == "account.cancelled" {
			reason = "Cuenta cancelada: " + reason
		}
		released := "No"
		if record.ReleasedToKitchen {
			released = "Sí"
		}
		// El reporte escribe la hora al segundo.
		cancelledAt, ok := contract.ParseInstant(record.CancelledAt)
		if !ok {
			t.Fatalf("cancelled_at ilegible: %s", record.CancelledAt)
		}
		expected = append(expected, strings.Join([]string{cancelledAt.Truncate(time.Second).Format(time.RFC3339),
			fmt.Sprint(record.AccountFolio), record.ProductName,
			record.Total, reason, users[record.AuthorID], released}, " | "))
	}
	for _, row := range fixture.reportRows(t, "products.cancelled", "") {
		at, err := time.Parse(time.RFC3339Nano, text(row["cancelled_at"]))
		if err != nil {
			t.Fatalf("«Productos cancelados» con una hora ilegible: %v", row["cancelled_at"])
		}
		got = append(got, strings.Join([]string{at.UTC().Format(time.RFC3339), text(row["folio"]), text(row["product"]),
			amount(row["amount"]), text(row["reason"]), text(row["cancelled_by"]), text(row["released"])}, " | "))
	}
	expectSameRows(t, "Productos cancelados", expected, got)
}

func expectSameRows(t *testing.T, name string, expected, got []string) {
	t.Helper()
	sort.Strings(expected)
	sort.Strings(got)
	if !slices.Equal(expected, got) {
		t.Fatalf("%s no coincide con los registros:\nregistros:\n  %s\nreporte:\n  %s", name, strings.Join(expected, "\n  "),
			strings.Join(got, "\n  "))
	}
}
