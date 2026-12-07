//go:build integration

package database

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Etapa N1 (Fase B): los disparadores de la tabla de salida (0033, sección «Fase B»), contra el contrato de la nube. El
// contrato manda: si cambia record-types.json, o una tabla del contrato, sin cambiar el disparador, estas pruebas
// fallan. Leen el archivo directamente de contracts/nube/v1/schemas (el paquete del contrato es de la Fase A).

// recordTypesPath es record-types.json del contrato, desde este paquete.
var recordTypesPath = filepath.Join("..", "..", "..", "contracts", "nube", "v1", "schemas", "record-types.json")

// contractType es lo que estas pruebas usan de un tipo de record-types.json.
type contractType struct {
	Name    string  `json:"name"`
	Table   *string `json:"table"`
	Mutable bool    `json:"mutable"`
	ID      struct {
		Kind    string   `json:"kind"`
		Value   string   `json:"value"`
		Columns []string `json:"columns"`
	} `json:"id"`
	Excluded []string `json:"excluded"`
	Columns  []struct {
		Name string `json:"name"`
	} `json:"columns"`
}

func readContractTypes(t *testing.T) []contractType {
	t.Helper()
	raw, err := os.ReadFile(recordTypesPath)
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		ContractVersion string         `json:"contract_version"`
		Types           []contractType `json:"types"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	if document.ContractVersion != "1.0.0" || len(document.Types) != 55 {
		t.Fatalf("record-types.json inesperado: %s, %d tipos", document.ContractVersion, len(document.Types))
	}
	return document.Types
}

// outboxFunctions es la función de la tabla de salida de cada regla de id (record-types.json, id.columns).
var outboxFunctions = map[string]string{
	"id":                   "cloud_outbox_by_id",
	"code":                 "cloud_outbox_by_code",
	"account_id":           "cloud_outbox_by_account_id",
	"adjustment_id":        "cloud_outbox_by_adjustment_id",
	"shift_id":             "cloud_outbox_by_shift_id",
	"item_id,warehouse_id": "cloud_outbox_by_item_warehouse",
}

// expectedTrigger es un disparador AFTER … FOR EACH ROW que debe existir.
type expectedTrigger struct {
	name, event, function, when string
	arguments                   []string
	// changed son las columnas cuyo cambio dispara el UPDATE.
	changed []string
}

// tgtype de pg_trigger: 1 = FOR EACH ROW, 4 = INSERT, 8 = DELETE, 16 = UPDATE; sin 2 (BEFORE) ni 64 (INSTEAD OF).
var triggerTypes = map[int16]string{5: "INSERT", 9: "DELETE", 17: "UPDATE"}

// expectedOutboxTriggers arma, de record-types.json, los disparadores de cada una de las 42 tablas.
func expectedOutboxTriggers(t *testing.T, types []contractType) map[string][]expectedTrigger {
	t.Helper()
	result := map[string][]expectedTrigger{}
	for _, kind := range types {
		if kind.Table == nil {
			continue
		}
		table := *kind.Table
		if strings.HasPrefix(table, "legacy_") && !kind.Mutable {
			continue // sugerencia 3: sin disparador
		}
		if table != kind.Name {
			t.Fatalf("el tipo %s no se llama como su tabla %s", kind.Name, table)
		}
		function, arguments := "cloud_outbox_fixed_id", []string{kind.Name, kind.ID.Value}
		if kind.ID.Kind != "fixed" {
			found, ok := outboxFunctions[strings.Join(kind.ID.Columns, ",")]
			if !ok || kind.ID.Kind != "columns" {
				t.Fatalf("%s: regla de id sin función en la tabla de salida: %s %v", kind.Name, kind.ID.Kind, kind.ID.Columns)
			}
			function, arguments = found, []string{kind.Name}
		}
		reserved := map[string]string{"users": "support", "roles": "reserved"}[kind.Name]
		insertWhen, deleteWhen, updateWhen := "", "", ""
		if reserved != "" {
			insertWhen, deleteWhen, updateWhen = "NOT new."+reserved, "NOT old."+reserved, "NOT new."+reserved
		}
		triggers := []expectedTrigger{{name: "cloud_outbox_insert", event: "INSERT", function: function, arguments: arguments, when: insertWhen}}
		if kind.Mutable {
			changed := []string{}
			for _, column := range kind.Columns {
				changed = append(changed, column.Name)
			}
			triggers = append(triggers,
				expectedTrigger{name: "cloud_outbox_update", event: "UPDATE", function: function, arguments: arguments, when: updateWhen, changed: changed},
				expectedTrigger{name: "cloud_outbox_delete", event: "DELETE", function: function, arguments: arguments, when: deleteWhen})
		}
		result[table] = triggers
	}
	// restaurant_item_units no es un tipo del contrato: escribe unit_cancellation cuando una unidad pasa a cancelled.
	result["restaurant_item_units"] = []expectedTrigger{
		{name: "cloud_outbox_insert", event: "INSERT", function: "cloud_outbox_by_id", arguments: []string{"unit_cancellation"},
			when: "new.state = 'cancelled'::text"},
		{name: "cloud_outbox_update", event: "UPDATE", function: "cloud_outbox_by_id", arguments: []string{"unit_cancellation"},
			when: "old.state <> 'cancelled'::text AND new.state = 'cancelled'::text"},
	}
	return result
}

// actualTrigger es un disparador de la base que llama a una función de la tabla de salida.
type actualTrigger struct {
	table, name, function, definition string
	kind                              int16
	arguments                         []string
}

func migratedPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("ADEL_TEST_DATABASE_URL")
	u, err := url.Parse(dsn)
	if err != nil || !strings.HasPrefix(u.Path, "/adel_pos_test_") {
		t.Fatal("Se requiere una base temporal exclusiva")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("pool creation failed")
	}
	t.Cleanup(pool.Close)
	reset := func() {
		if _, err := pool.Exec(context.Background(), "DROP SCHEMA IF EXISTS app CASCADE; DROP TABLE IF EXISTS public.schema_migrations"); err != nil {
			t.Fatal(err)
		}
	}
	reset()
	t.Cleanup(reset)
	if _, err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return ctx, pool
}

// readOutboxTriggers lee de pg_trigger todo disparador de usuario que llame a una función app.cloud_outbox_*, o que se
// llame cloud_outbox_*, en cualquier tabla.
func readOutboxTriggers(ctx context.Context, t *testing.T, pool *pgxpool.Pool) map[string][]actualTrigger {
	t.Helper()
	rows, err := pool.Query(ctx, `SELECT n.nspname || '.' || c.relname,t.tgname,p.proname,t.tgtype,pg_get_triggerdef(t.oid),
            CASE WHEN t.tgnargs = 0 THEN '{}'::text[]
                ELSE string_to_array(rtrim(encode(t.tgargs,'escape'),'\000'),'\000') END
        FROM pg_trigger t
        JOIN pg_class c ON c.oid=t.tgrelid JOIN pg_namespace n ON n.oid=c.relnamespace JOIN pg_proc p ON p.oid=t.tgfoid
        WHERE NOT t.tgisinternal AND (p.proname LIKE 'cloud\_outbox%' OR t.tgname LIKE 'cloud\_outbox%')
        ORDER BY 1,2`)
	if err != nil {
		t.Fatal(err)
	}
	result := map[string][]actualTrigger{}
	for rows.Next() {
		var trigger actualTrigger
		var qualified string
		if err := rows.Scan(&qualified, &trigger.name, &trigger.function, &trigger.kind, &trigger.definition, &trigger.arguments); err != nil {
			t.Fatal(err)
		}
		schema, table, _ := strings.Cut(qualified, ".")
		if schema != "app" {
			t.Fatalf("disparador de la tabla de salida fuera del esquema app: %s", qualified)
		}
		trigger.table = table
		result[table] = append(result[table], trigger)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return result
}

var (
	// whenPattern es la cláusula WHEN de pg_get_triggerdef.
	whenPattern = regexp.MustCompile(` FOR EACH ROW WHEN \((.*)\) EXECUTE FUNCTION `)
	// distinctPattern es cada comparación «old.c IS DISTINCT FROM new.c» del filtro de UPDATE.
	distinctPattern = regexp.MustCompile(`\(old\.("?)([a-z_][a-z0-9_]*)"? IS DISTINCT FROM new\.("?)([a-z_][a-z0-9_]*)"?\)`)
	// referencePattern es cada columna de OLD o NEW que nombra la cláusula.
	referencePattern = regexp.MustCompile(`\b(old|new)\."?([a-z_][a-z0-9_]*)"?`)
)

// normalizedWhen quita los paréntesis de la cláusula WHEN para compararla con la esperada.
func normalizedWhen(definition string) string {
	match := whenPattern.FindStringSubmatch(definition)
	if match == nil {
		return ""
	}
	return strings.NewReplacer("(", "", ")", "").Replace(match[1])
}

// TestCloudOutboxTriggersMatchRecordTypes compara, en una base migrada, los disparadores de la tabla de salida con
// record-types.json: exactamente las 42 tablas de la Fase 0 (las 27 de tipos que cambian, las 14 que solo se agregan
// salvo las once legacy_* y restaurant_item_units), ninguna legacy_* salvo legacy_import_batches, todos AFTER … FOR EACH
// ROW, la función de la regla de id de su tipo con su tipo (y su id fijo) como argumentos, y en cada tipo que cambia un
// filtro de UPDATE que es exactamente su lista columns. Además, columns más excluded de cada tipo son las columnas reales
// de su tabla: una columna nueva en una tabla del contrato obliga a decidir si viaja.
func TestCloudOutboxTriggersMatchRecordTypes(t *testing.T) {
	ctx, pool := migratedPool(t)
	types := readContractTypes(t)
	expected := expectedOutboxTriggers(t, types)
	actual := readOutboxTriggers(ctx, t, pool)

	mutable, appendOnly := 0, 0
	for _, kind := range types {
		if kind.Table != nil && kind.Mutable {
			mutable++
		} else if kind.Table != nil && !strings.HasPrefix(*kind.Table, "legacy_") {
			appendOnly++
		}
	}
	if len(expected) != 42 || mutable != 27 || appendOnly != 14 {
		t.Fatalf("la lista de la Fase 0 son 42 tablas (27 que cambian y 14 que solo se agregan): %d, %d y %d", len(expected), mutable, appendOnly)
	}
	expectedTables, actualTables := slices.Sorted(mapKeys(expected)), slices.Sorted(mapKeys(actual))
	if !slices.Equal(expectedTables, actualTables) {
		t.Fatalf("tablas con disparador de la tabla de salida:\nesperadas %v\nreales    %v", expectedTables, actualTables)
	}
	for _, table := range actualTables {
		if strings.HasPrefix(table, "legacy_") && table != "legacy_import_batches" {
			t.Fatalf("%s solo se agrega y no lleva disparador (sugerencia 3)", table)
		}
	}
	total := 0
	for table, wanted := range expected {
		found := actual[table]
		total += len(found)
		if len(found) != len(wanted) {
			t.Fatalf("%s: %d disparadores, se esperaban %d: %+v", table, len(found), len(wanted), found)
		}
		for _, want := range wanted {
			index := slices.IndexFunc(found, func(trigger actualTrigger) bool { return trigger.name == want.name })
			if index < 0 {
				t.Fatalf("%s: falta %s", table, want.name)
			}
			trigger := found[index]
			if triggerTypes[trigger.kind] != want.event {
				t.Fatalf("%s.%s: tgtype %d, se esperaba AFTER %s FOR EACH ROW", table, trigger.name, trigger.kind, want.event)
			}
			if trigger.function != want.function || !slices.Equal(trigger.arguments, want.arguments) {
				t.Fatalf("%s.%s: %s(%v), se esperaba %s(%v)", table, trigger.name, trigger.function, trigger.arguments,
					want.function, want.arguments)
			}
			if want.event != "UPDATE" || want.changed == nil {
				if when := normalizedWhen(trigger.definition); when != want.when {
					t.Fatalf("%s.%s: WHEN %q, se esperaba %q", table, trigger.name, when, want.when)
				}
				continue
			}
			checkUpdateFilter(t, table, trigger.definition, want)
		}
	}
	if total != 97 {
		t.Fatalf("se esperaban 97 disparadores (27 × 3 + 14 + 2): %d", total)
	}
	checkContractColumns(ctx, t, pool, types)
}

// checkUpdateFilter: el WHEN del UPDATE compara exactamente las columnas de columns (cada una consigo misma, en OLD y
// NEW), más la identidad de soporte en users y roles, y nada más.
func checkUpdateFilter(t *testing.T, table, definition string, want expectedTrigger) {
	t.Helper()
	match := whenPattern.FindStringSubmatch(definition)
	if match == nil {
		t.Fatalf("%s.%s: sin WHEN: %s", table, want.name, definition)
	}
	when := match[1]
	compared := []string{}
	for _, pair := range distinctPattern.FindAllStringSubmatch(when, -1) {
		if pair[2] != pair[4] {
			t.Fatalf("%s.%s: compara old.%s con new.%s", table, want.name, pair[2], pair[4])
		}
		compared = append(compared, pair[2])
	}
	sort.Strings(compared)
	changed := slices.Clone(want.changed)
	sort.Strings(changed)
	if !slices.Equal(compared, changed) {
		t.Fatalf("%s: el filtro de UPDATE no es la lista columns de record-types.json:\nfiltro  %v\ncolumns %v", table, compared, changed)
	}
	referenced := map[string]bool{}
	for _, reference := range referencePattern.FindAllStringSubmatch(when, -1) {
		referenced[reference[2]] = true
	}
	allowed := map[string]bool{}
	for _, column := range want.changed {
		allowed[column] = true
	}
	if want.when != "" {
		reserved := strings.TrimPrefix(want.when, "NOT new.")
		if !strings.Contains(when, "(NOT new."+reserved+") AND ") {
			t.Fatalf("%s: el filtro de UPDATE no excluye la identidad de soporte: %s", table, when)
		}
		allowed[reserved] = true
	}
	for column := range referenced {
		if !allowed[column] {
			t.Fatalf("%s: el filtro de UPDATE nombra %s, que no está en columns", table, column)
		}
	}
	if strings.Count(when, " OR ")+1 != len(want.changed) || strings.Contains(when, "IS NOT DISTINCT") {
		t.Fatalf("%s: el filtro de UPDATE debe ser un OR de cada columna: %s", table, when)
	}
}

// checkContractColumns: columns más excluded de cada tipo que copia una tabla son exactamente sus columnas reales.
func checkContractColumns(ctx context.Context, t *testing.T, pool *pgxpool.Pool, types []contractType) {
	t.Helper()
	for _, kind := range types {
		if kind.Table == nil {
			continue
		}
		rows, err := pool.Query(ctx, `SELECT column_name::text FROM information_schema.columns
            WHERE table_schema='app' AND table_name=$1 ORDER BY 1`, *kind.Table)
		if err != nil {
			t.Fatal(err)
		}
		real, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		declared := slices.Clone(kind.Excluded)
		for _, column := range kind.Columns {
			declared = append(declared, column.Name)
		}
		sort.Strings(declared)
		if !slices.Equal(real, declared) {
			t.Fatalf("%s: columns más excluded de record-types.json no son las columnas de la tabla:\ncontrato %v\ntabla    %v",
				kind.Name, declared, real)
		}
	}
}

func mapKeys[V any](values map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for key := range values {
			if !yield(key) {
				return
			}
		}
	}
}

// outboxRow es un renglón de la tabla de salida.
type outboxRow struct {
	Type, ID string
	Deleted  bool
}

// TestCloudOutboxTriggerBehavior: lo que escribe cada disparador, en una base migrada y con SQL directo. INSERT y
// DELETE siempre (el DELETE con el id del renglón viejo), UPDATE solo si cambia una columna que viaja (no una que no
// viaja ni un UPDATE sin cambios), el id de cada regla (fijo, una columna que no es id, la columna id y dos columnas con
// «:»), la identidad de soporte excluida, un tipo que solo se agrega y la unidad que pasa a cancelled (también en
// operations, con las tres cancelaciones reales). Cada caso corre en su propia transacción y la deshace.
func TestCloudOutboxTriggerBehavior(t *testing.T) {
	ctx, pool := migratedPool(t)
	cases := []struct {
		name      string
		statement string
		want      []outboxRow
	}{
		{"id fijo: INSERT", `INSERT INTO app.establishment(name,timezone) VALUES ('Restaurante N1','America/Monterrey')`,
			[]outboxRow{{"establishment", "establishment", false}}},
		{"id fijo: UPDATE de una columna que viaja", establishmentRow + `; UPDATE app.establishment SET phone='8180000000'`,
			[]outboxRow{{"establishment", "establishment", false}}},
		{"id fijo: UPDATE de una columna que no viaja", establishmentRow + `; UPDATE app.establishment SET theme='dark'`, nil},
		{"id fijo: UPDATE sin cambios", establishmentRow + `; UPDATE app.establishment SET name=name,phone=phone`, nil},
		{"id fijo: DELETE", establishmentRow + `; DELETE FROM app.establishment`,
			[]outboxRow{{"establishment", "establishment", true}}},
		{"una columna (code): UPDATE", `UPDATE app.establishment_features SET enabled=NOT enabled WHERE code='usd_cash'`,
			[]outboxRow{{"establishment_features", "usd_cash", false}}},
		{"una columna (code): UPDATE de una columna que no viaja",
			`UPDATE app.establishment_features SET updated_by=(SELECT id FROM app.users LIMIT 1) WHERE code='usd_cash'`, nil},
		{"id: INSERT, UPDATE, UPDATE sin cambios y DELETE", `INSERT INTO app.registers(id,name)
                VALUES ('00000000-0000-4000-8000-00000000a001','Caja N1');
            UPDATE app.registers SET name='Caja N1 bis' WHERE id='00000000-0000-4000-8000-00000000a001';
            UPDATE app.registers SET name=name WHERE id='00000000-0000-4000-8000-00000000a001';
            DELETE FROM app.registers WHERE id='00000000-0000-4000-8000-00000000a001'`,
			[]outboxRow{{"registers", "00000000-0000-4000-8000-00000000a001", false},
				{"registers", "00000000-0000-4000-8000-00000000a001", false},
				{"registers", "00000000-0000-4000-8000-00000000a001", true}}},
		{"dos columnas: INSERT, UPDATE que viaja, sin cambios y DELETE", inventoryRow + `;
            INSERT INTO app.inventory_stock(item_id,warehouse_id,quantity)
                SELECT '00000000-0000-4000-8000-00000000b001',id,5 FROM app.inventory_warehouses;
            UPDATE app.inventory_stock SET quantity=7 WHERE item_id='00000000-0000-4000-8000-00000000b001';
            UPDATE app.inventory_stock SET quantity=7.000000 WHERE item_id='00000000-0000-4000-8000-00000000b001';
            DELETE FROM app.inventory_stock WHERE item_id='00000000-0000-4000-8000-00000000b001'`,
			[]outboxRow{{"inventory_stock", "00000000-0000-4000-8000-00000000b001:" + warehouseToken, false},
				{"inventory_stock", "00000000-0000-4000-8000-00000000b001:" + warehouseToken, false},
				{"inventory_stock", "00000000-0000-4000-8000-00000000b001:" + warehouseToken, true}}},
		{"la identidad de soporte no viaja", `UPDATE app.users SET display_name='Soporte N1' WHERE support;
            UPDATE app.roles SET name='Soporte reservado N1' WHERE reserved`, nil},
		{"un usuario normal sí, salvo sus columnas excluidas", `INSERT INTO app.users(id,username,display_name,role_id)
                SELECT '00000000-0000-4000-8000-00000000c001','cajera_n1','Cajera',id FROM app.roles WHERE reserved;
            UPDATE app.users SET password_hash='x',initial_password=true,badge_color='#aabbcc'
                WHERE id='00000000-0000-4000-8000-00000000c001';
            UPDATE app.users SET display_name='Cajera Uno' WHERE id='00000000-0000-4000-8000-00000000c001'`,
			[]outboxRow{{"users", "00000000-0000-4000-8000-00000000c001", false},
				{"users", "00000000-0000-4000-8000-00000000c001", false}}},
		{"una terminal: last_seen_at no viaja", deviceRow + `;
            UPDATE app.devices SET last_seen_at=now(),app_version='9.9.9' WHERE id='00000000-0000-4000-8000-00000000d002'`,
			[]outboxRow{{"registers", "00000000-0000-4000-8000-00000000d001", false},
				{"devices", "00000000-0000-4000-8000-00000000d002", false}}},
		{"solo se agrega: INSERT", accountRow + `;
            INSERT INTO app.payment_authorizations(id,operation_id,scope,account_id,amount,requested_by,authorized_by,device_id)
                SELECT '00000000-0000-4000-8000-00000000e001',gen_random_uuid(),'refund','00000000-0000-4000-8000-00000000f002',
                    10,'00000000-0000-4000-8000-00000000c002',u.id,'00000000-0000-4000-8000-00000000d002'
                FROM app.users u WHERE u.support`,
			[]outboxRow{{"payment_authorizations", "00000000-0000-4000-8000-00000000e001", false}}},
		{"la unidad que pasa a cancelled, una sola vez", accountRow + `;
            INSERT INTO app.catalog_categories(id,name) VALUES ('00000000-0000-4000-8000-00000000f003','Categoría N1');
            INSERT INTO app.catalog_products(id,category_id,name,code,kind,base_price) VALUES
                ('00000000-0000-4000-8000-00000000f004','00000000-0000-4000-8000-00000000f003','Producto N1','N1','product',10);
            INSERT INTO app.restaurant_orders(id,original_account_id,operation_id,kind,author_id,device_id,price_list_id,
                pricing_snapshot,quote) VALUES ('00000000-0000-4000-8000-00000000f005','00000000-0000-4000-8000-00000000f002',
                gen_random_uuid(),'confirmation','00000000-0000-4000-8000-00000000c002','00000000-0000-4000-8000-00000000d002',
                '00000000-0000-4000-8000-00000000f001','{}','{}');
            INSERT INTO app.restaurant_items(id,original_order_id,product_id) VALUES
                ('00000000-0000-4000-8000-00000000f006','00000000-0000-4000-8000-00000000f005','00000000-0000-4000-8000-00000000f004');
            INSERT INTO app.restaurant_item_versions(id,item_id,order_id,version,request,quote_line,author_id,device_id,tax_rate)
                VALUES ('00000000-0000-4000-8000-00000000f007','00000000-0000-4000-8000-00000000f006',
                '00000000-0000-4000-8000-00000000f005',1,'{}','{}','00000000-0000-4000-8000-00000000c002',
                '00000000-0000-4000-8000-00000000d002',16);
            DELETE FROM app.cloud_outbox;
            INSERT INTO app.restaurant_item_units(id,item_id,version_id,ordinal,account_id,subtotal,discount,total)
                SELECT ('00000000-0000-4000-8000-00000000f1' || n)::uuid,'00000000-0000-4000-8000-00000000f006',
                    '00000000-0000-4000-8000-00000000f007',n,'00000000-0000-4000-8000-00000000f002',10,0,10
                FROM generate_series(10,12) n;
            UPDATE app.restaurant_item_units SET subtotal=10 WHERE item_id='00000000-0000-4000-8000-00000000f006';
            UPDATE app.restaurant_item_units SET state='cancelled',cancelled_at=now()
                WHERE id='00000000-0000-4000-8000-00000000f110';
            UPDATE app.restaurant_item_units SET state='cancelled',cancelled_at=now()
                WHERE id='00000000-0000-4000-8000-00000000f112';
            UPDATE app.restaurant_item_units SET cancelled_at=now()+interval '1 second'
                WHERE id='00000000-0000-4000-8000-00000000f110'`,
			[]outboxRow{{"unit_cancellation", "00000000-0000-4000-8000-00000000f110", false},
				{"unit_cancellation", "00000000-0000-4000-8000-00000000f112", false}}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := outboxAfter(ctx, t, pool, test.statement)
			if !slices.Equal(got, test.want) {
				t.Fatalf("renglones de salida:\nreales    %+v\nesperados %+v", got, test.want)
			}
		})
	}
}

const (
	establishmentRow = `INSERT INTO app.establishment(name,timezone) VALUES ('Restaurante N1','America/Monterrey');
        DELETE FROM app.cloud_outbox`
	inventoryRow = `INSERT INTO app.inventory_items(id,code,name,base_unit_id)
            SELECT '00000000-0000-4000-8000-00000000b001','N1-1','Insumo N1',id FROM app.inventory_units WHERE code='g';
        DELETE FROM app.cloud_outbox`
	deviceRow = `INSERT INTO app.registers(id,name) VALUES ('00000000-0000-4000-8000-00000000d001','Caja N1');
        INSERT INTO app.devices(id,name,secret_hash,register_id) VALUES
            ('00000000-0000-4000-8000-00000000d002','Terminal N1','hash-n1','00000000-0000-4000-8000-00000000d001')`
	// accountRow deja una cuenta abierta (su llave diferida hacia la operación nunca se comprueba: la prueba deshace).
	accountRow = deviceRow + `;
        INSERT INTO app.catalog_price_lists(id,name,fallback) VALUES ('00000000-0000-4000-8000-00000000f001','Lista N1','base');
        INSERT INTO app.users(id,username,display_name,role_id)
            SELECT '00000000-0000-4000-8000-00000000c002','cajero_n1','Cajero',id FROM app.roles WHERE reserved;
        INSERT INTO app.restaurant_accounts(id,mode,name,price_list_id,origin,state,opened_by,assigned_user_id,device_id)
            VALUES ('00000000-0000-4000-8000-00000000f002','dine_in','Cuenta N1','00000000-0000-4000-8000-00000000f001',
                'Mostrador','open','00000000-0000-4000-8000-00000000c002','00000000-0000-4000-8000-00000000c002',
                '00000000-0000-4000-8000-00000000d002');
        DELETE FROM app.cloud_outbox`
	// warehouseToken se reemplaza por el id del almacén predeterminado de la base migrada.
	warehouseToken = "{almacén}"
)

// outboxAfter corre el SQL en una transacción, devuelve los renglones de salida que dejó (en orden de posición, todos
// de esa misma transacción) y la deshace.
func outboxAfter(ctx context.Context, t *testing.T, pool *pgxpool.Pool, statement string) []outboxRow {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, statement); err != nil {
		t.Fatal(err)
	}
	var warehouse string
	if err := tx.QueryRow(ctx, "SELECT id::text FROM app.inventory_warehouses ORDER BY created_at LIMIT 1").Scan(&warehouse); err != nil {
		t.Fatal(err)
	}
	rows, err := tx.Query(ctx, `SELECT record_type,record_id,deleted,xid=pg_current_xact_id() FROM app.cloud_outbox ORDER BY position`)
	if err != nil {
		t.Fatal(err)
	}
	var result []outboxRow
	for rows.Next() {
		var row outboxRow
		var same bool
		if err := rows.Scan(&row.Type, &row.ID, &row.Deleted, &same); err != nil {
			t.Fatal(err)
		}
		if !same {
			t.Fatalf("el renglón %+v no lleva el xid de su transacción", row)
		}
		row.ID = strings.ReplaceAll(row.ID, warehouse, warehouseToken)
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return result
}
