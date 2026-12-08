package contract

// La lista blanca del serializador sin base de datos (especificación §2.2): las consultas nombran solo las columnas
// de cada tipo, y «data» lleva exactamente esas columnas aunque la fila traiga las excluidas y las prohibidas. La
// prueba contra el esquema real está en serializer_integration_test.go.

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

// columnReference encuentra cada columna que nombra una consulta: t."nombre".
var columnReference = regexp.MustCompile(`t\."([a-z0-9_]+)"`)

// Las consultas de cada tipo que copia una tabla solo nombran sus columnas (en el orden del contrato) y su llave. Las
// únicas columnas de fuera de la lista son la llave de las tablas de una fila (singleton) y las dos marcas de la
// identidad de soporte (users.support y roles.reserved), que solo filtran. Nunca «*», to_jsonb ni row_to_json.
func TestQueriesNameOnlyTheWhitelistedColumns(t *testing.T) {
	forbiddenSQL := []string{"*", "to_jsonb", "row_to_json", "to_json", "json_build", "jsonb_build", "json_agg", "jsonb_agg"}
	for _, recordType := range TableRecordTypes() {
		allowedOutside := map[string]bool{}
		if recordType.ID.Kind == IDFixed {
			allowedOutside["singleton"] = true
		}
		switch recordType.Table {
		case "users":
			allowedOutside["support"] = true
		case "roles":
			allowedOutside["reserved"] = true
		}
		var statements []string
		page, _ := recordType.pageStatement(recordType.query.relation, recordType.query.primaryKey, Cursor{"a", "b"}[:len(recordType.query.primaryKey)], 10)
		statements = append(statements, page)
		if recordType.query.sequence != nil {
			sequencePage, _ := recordType.pageStatement(recordType.query.relation, recordType.query.sequence, nil, 10)
			statements = append(statements, sequencePage)
		}
		parts := make([][]string, len(recordType.query.idColumns))
		lookup, _ := recordType.lookupStatement(recordType.query.relation, parts)
		statements = append(statements, lookup)
		for _, statement := range statements {
			for _, word := range forbiddenSQL {
				if strings.Contains(statement, word) {
					t.Errorf("%s: la consulta usa %q: %s", recordType.Name, word, statement)
				}
			}
			for _, match := range columnReference.FindAllStringSubmatch(statement, -1) {
				name := match[1]
				if recordType.Column(name) == nil && !allowedOutside[name] {
					t.Errorf("%s: la consulta lee la columna %s, que no viaja: %s", recordType.Name, name, statement)
				}
				if ForbiddenColumn(name) {
					t.Errorf("%s: la consulta lee la columna prohibida %s", recordType.Name, name)
				}
			}
			if !strings.Contains(statement, "FROM app.\""+recordType.Table+"\" AS t") {
				t.Errorf("%s: la consulta no lee su tabla: %s", recordType.Name, statement)
			}
		}
		// La lista de columnas es exactamente la del contrato, en su orden.
		var selected []string
		for _, match := range columnReference.FindAllStringSubmatch(recordType.query.selectList, -1) {
			selected = append(selected, match[1])
		}
		if strings.Join(selected, ",") != strings.Join(recordType.ColumnNames(), ",") {
			t.Errorf("%s: la consulta lee %v y las columnas son %v", recordType.Name, selected, recordType.ColumnNames())
		}
	}
}

// sampleValue es un valor de una columna como lo entregan los lectores de serializer.go.
func sampleValue(column *Column, forID bool) any {
	switch column.Kind {
	case KindUUID:
		return "00000000-0000-4000-8000-000000000001"
	case KindText:
		if forID {
			return "usd_cash"
		}
		return "Texto \"con\" comillas,\nñ y \\ diagonal"
	case KindInteger, KindSmallint:
		return int64(7)
	case KindBigint:
		return int64(MaxSafeInteger)
	case KindNumeric:
		return "12.5"
	case KindBoolean:
		return true
	case KindTimestamp:
		return time.Date(2026, 12, 1, 12, 0, 0, 123456000, time.FixedZone("CST", -6*3600))
	case KindDate:
		return "2026-12-01"
	case KindTime:
		return "06:00:00"
	case KindJSON:
		return json.RawMessage(`{"b": [1, 2.50, "x"], "a": null, "request": {"notes": "sin cebolla"}}`)
	case KindTextArray:
		first, second := "uno", "dos"
		return []*string{&first, &second}
	}
	return nil
}

// fullRow arma una fila de la tabla del tipo con **todas** sus columnas: las que viajan, con un valor (o en null si
// nullAll y la columna lo admite), y las excluidas, también con valor.
func fullRow(recordType *RecordType, nullAll bool) map[string]any {
	values := map[string]any{}
	idColumns := map[string]bool{}
	for _, name := range recordType.ID.Columns {
		idColumns[name] = true
	}
	for position := range recordType.Columns {
		column := &recordType.Columns[position]
		if nullAll && column.Nullable {
			values[column.Name] = nil
			continue
		}
		values[column.Name] = sampleValue(column, idColumns[column.Name])
	}
	for _, name := range recordType.Excluded {
		values[name] = "valor-de-una-columna-excluida"
	}
	return values
}

// Para cada tipo que copia una tabla, las claves de «data» son exactamente las de Columns, en su orden, aunque la fila
// traiga las excluidas y las prohibidas (password_hash, pin_hash, secret_hash…): el serializador no las lee. Lo que
// arma lo acepta la nube sin cuarentena y sin descartar nada.
func TestDataKeysAreExactlyTheColumns(t *testing.T) {
	for _, recordType := range TableRecordTypes() {
		for _, nullAll := range []bool{false, true} {
			row, err := recordType.rowFromValues(fullRow(recordType, nullAll))
			if err != nil {
				t.Fatalf("%s: %v", recordType.Name, err)
			}
			if keys := dataKeys(t, row.Data); strings.Join(keys, ",") != strings.Join(recordType.ColumnNames(), ",") {
				t.Errorf("%s: claves %v; columnas %v", recordType.Name, keys, recordType.ColumnNames())
			}
			if strings.Contains(string(row.Data), "valor-de-una-columna-excluida") {
				t.Errorf("%s: data trae una columna excluida: %s", recordType.Name, row.Data)
			}
			checked := CheckRecord(&Record{Type: row.Type, ID: row.ID, Version: 1, Data: row.Data})
			if checked.Problem != nil || checked.Dropped != nil {
				t.Errorf("%s: la nube lo pondría en cuarentena o descartaría columnas: %+v %v\n%s", recordType.Name, checked.Problem, checked.Dropped, row.Data)
			}
		}
	}
}

// Los formatos exactos de cada tipo de columna (§2.4).
func TestValueFormats(t *testing.T) {
	text := "a\"b\\c\nd\te\x01ñ"
	cases := []struct {
		column Column
		value  any
		want   string
	}{
		{Column{Name: "x", Kind: KindUUID}, "00000000-0000-4000-8000-000000000001", `"00000000-0000-4000-8000-000000000001"`},
		{Column{Name: "x", Kind: KindText}, text, `"a\"b\\c\nd\te\u0001ñ"`},
		{Column{Name: "x", Kind: KindText}, "a\xffb", `"a�b"`},
		{Column{Name: "x", Kind: KindInteger}, int64(-42), `-42`},
		{Column{Name: "x", Kind: KindBigint}, int64(9007199254740991), `9007199254740991`},
		{Column{Name: "x", Kind: KindNumeric, Precision: 18, Scale: 2}, "12.50", `"12.50"`},
		{Column{Name: "x", Kind: KindNumeric, Precision: 18, Scale: 2}, "-0", `"0.00"`},
		{Column{Name: "x", Kind: KindNumeric, Precision: 24, Scale: 10}, "0.1850000001", `"0.1850000001"`},
		{Column{Name: "x", Kind: KindNumeric, Precision: 18, Scale: 2}, "NaN", `"NaN"`},
		{Column{Name: "x", Kind: KindNumeric, Precision: 18, Scale: 2}, decimal.RequireFromString("0.3333333333333333"), `"0.33"`},
		{Column{Name: "x", Kind: KindNumeric, Precision: 18, Scale: 2}, decimal.RequireFromString("12.5"), `"12.50"`},
		{Column{Name: "x", Kind: KindBoolean}, false, `false`},
		{Column{Name: "x", Kind: KindTimestamp}, time.Date(2026, 12, 1, 12, 0, 0, 0, time.FixedZone("CST", -6*3600)), `"2026-12-01T18:00:00.000000Z"`},
		{Column{Name: "x", Kind: KindTimestamp}, verbatim("infinity"), `"infinity"`},
		{Column{Name: "x", Kind: KindDate}, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), `"2026-12-01"`},
		{Column{Name: "x", Kind: KindTime}, "06:00:00", `"06:00:00"`},
		{Column{Name: "x", Kind: KindJSON}, json.RawMessage(`{"b": [1, 2.50], "a": "x y"}`), `{"b":[1,2.50],"a":"x y"}`},
		{Column{Name: "x", Kind: KindTextArray}, []string{"a", "b"}, `["a","b"]`},
		{Column{Name: "x", Kind: KindTextArray}, []string{}, `[]`},
		{Column{Name: "x", Kind: KindDecimalMap}, map[string]string{"tip": "4.00", "amount": "10.50"}, `{"amount":"10.50","tip":"4.00"}`},
		{Column{Name: "x", Kind: KindUUID}, (*string)(nil), `null`},
		{Column{Name: "x", Kind: KindJSON}, []byte(nil), `null`},
	}
	for _, current := range cases {
		written, err := appendValue(nil, &current.column, current.value)
		if err != nil || string(written) != current.want {
			t.Errorf("%s con %#v: %s (%v); esperado %s", current.column.Kind, current.value, written, err, current.want)
		}
	}
	// Un valor de Go que no corresponde a la columna es un error del programa.
	for _, current := range []struct {
		column Column
		value  any
	}{
		{Column{Name: "x", Kind: KindNumeric, Precision: 18, Scale: 2}, 12.5},
		{Column{Name: "x", Kind: KindTimestamp}, "2026-12-01T18:00:00Z"},
		{Column{Name: "x", Kind: KindInteger}, "7"},
		{Column{Name: "x", Kind: KindJSON}, json.RawMessage(`{"a":`)},
		{Column{Name: "x", Kind: KindBoolean}, 1},
	} {
		if _, err := appendValue(nil, &current.column, current.value); err == nil {
			t.Errorf("%s con %#v debía fallar", current.column.Kind, current.value)
		}
	}
}

// EncodeData, para los tres tipos propios: exactamente sus columnas (una de más o una de menos es un error), las
// listas de objetos con todos sus campos y el «id» con la regla del tipo.
func TestEncodeDataForAssembledTypes(t *testing.T) {
	checkpoint := LookupRecordType(TypeLedgerCheckpoint)
	values := map[string]any{
		"taken_at": time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC),
		"tables": []map[string]any{
			{"table": "sales_recognitions", "rows": int64(3), "sums": map[string]string{"net": "100.50", "tax": "16.08"}, "max_sequence": int64(3), "batch_id": nil},
			{"table": "payments", "rows": int64(1), "sums": map[string]decimal.Decimal{"amount": decimal.RequireFromString("100.5")}, "max_sequence": nil, "batch_id": nil},
		},
	}
	data, err := checkpoint.EncodeData(values)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"taken_at":"2026-12-01T20:00:00.000000Z","tables":[{"table":"sales_recognitions","rows":3,"sums":{"net":"100.50","tax":"16.08"},` +
		`"max_sequence":3,"batch_id":null},{"table":"payments","rows":1,"sums":{"amount":"100.5"},"max_sequence":null,"batch_id":null}]}`
	if string(data) != want {
		t.Fatalf("ledger_checkpoint:\n%s\nesperado:\n%s", data, want)
	}
	if checked := CheckRecord(&Record{Type: TypeLedgerCheckpoint, ID: "3e6ee9fa-e996-47f9-8059-5e9ccf483e54", Version: 1, Data: data}); checked.Problem != nil {
		t.Fatalf("el corte armado no es válido: %s", checked.Problem.Message)
	}
	if _, err := checkpoint.RecordID(values); err == nil {
		t.Error("el id de un corte lo da quien lo arma")
	}

	extra := map[string]any{"taken_at": time.Now(), "tables": []map[string]any{}, "password_hash": "x"}
	if _, err := checkpoint.EncodeData(extra); err == nil {
		t.Error("una columna de más debía fallar")
	}
	if _, err := checkpoint.EncodeData(map[string]any{"taken_at": time.Now()}); err == nil {
		t.Error("una columna de menos debía fallar")
	}
	missingField := map[string]any{"taken_at": time.Now(), "tables": []map[string]any{{"table": "payments", "rows": int64(1)}}}
	if _, err := checkpoint.EncodeData(missingField); err == nil {
		t.Error("un objeto de la lista sin todos sus campos debía fallar")
	}

	openAccounts := LookupRecordType(TypeOpenAccounts)
	if id, err := openAccounts.RecordID(nil); err != nil || id != OpenAccountsID {
		t.Errorf("el id de open_accounts es «current»: %q %v", id, err)
	}
	cancellation := LookupRecordType(TypeUnitCancellation)
	unit := "4b9e4f1c-0d4a-4c43-9d8a-5f5b6f1f2a3b"
	if id, err := cancellation.RecordID(map[string]any{"unit_id": &unit}); err != nil || id != unit {
		t.Errorf("el id de unit_cancellation es el de la unidad: %q %v", id, err)
	}
}

// ReadByID solo acepta «id» con la forma exacta que escribe el serializador: un «id» que ningún renglón podría tener
// es un error del programa, nunca un borrado.
func TestSplitID(t *testing.T) {
	uuid := "4b9e4f1c-0d4a-4c43-9d8a-5f5b6f1f2a3b"
	cases := []struct {
		typeName string
		id       string
		valid    bool
	}{
		{"roles", uuid, true},
		{"roles", strings.ToUpper(uuid), false},
		{"roles", uuid + ":1", false},
		{"establishment", "establishment", true},
		{"establishment", "inventory_settings", false},
		{"establishment_features", "usd_cash", true},
		{"inventory_stock", uuid + ":" + uuid, true},
		{"inventory_stock", uuid, false},
		{"legacy_sales", uuid + ":-5", true},
		{"legacy_sales", uuid + ":007", false},
		{"legacy_sales", uuid + ":5:6", false},
		{"legacy_sales_recognitions", uuid + ":12", true},
		{"payments", "", false},
	}
	for _, current := range cases {
		_, err := LookupRecordType(current.typeName).splitID(current.id)
		if (err == nil) != current.valid {
			t.Errorf("%s %q: válido=%t (%v)", current.typeName, current.id, err == nil, err)
		}
		if err != nil && !errors.Is(err, ErrInvalidRecordID) {
			t.Errorf("%s %q: el error debía ser ErrInvalidRecordID", current.typeName, current.id)
		}
	}
}

// Las llaves de las páginas: la primaria en todos, «sequence» solo en los dos libros de ventas.
func TestPageKeys(t *testing.T) {
	for _, recordType := range TableRecordTypes() {
		if !recordType.SupportsOrder(OrderPrimaryKey) {
			t.Errorf("%s: se lee por su llave primaria", recordType.Name)
		}
		bySequence := recordType.SupportsOrder(OrderSequence)
		if bySequence != (recordType.Name == "sales_recognitions" || recordType.Name == "legacy_sales_recognitions") {
			t.Errorf("%s: orden por sequence=%t", recordType.Name, bySequence)
		}
	}
	if keys, _ := LookupRecordType("inventory_stock").PageKeyColumns(OrderPrimaryKey); strings.Join(keys, ",") != "item_id,warehouse_id" {
		t.Errorf("inventory_stock: %v", keys)
	}
	if keys, _ := LookupRecordType("establishment").PageKeyColumns(OrderPrimaryKey); strings.Join(keys, ",") != "singleton" {
		t.Errorf("establishment: %v", keys)
	}
	if LookupRecordType(TypeOpenAccounts).SupportsOrder(OrderPrimaryKey) {
		t.Error("open_accounts no copia una tabla")
	}
	statement, args := LookupRecordType("inventory_stock").pageStatement(`app."inventory_stock"`, LookupRecordType("inventory_stock").query.primaryKey, Cursor{"a", "b"}, 50)
	if !strings.Contains(statement, `AND (t."item_id", t."warehouse_id") > ($1::text::uuid, $2::text::uuid) ORDER BY t."item_id", t."warehouse_id" LIMIT $3`) || len(args) != 3 {
		t.Errorf("la llave compuesta se compara como fila: %s %v", statement, args)
	}
}
