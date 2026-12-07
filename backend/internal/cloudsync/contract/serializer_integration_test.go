//go:build integration

package contract

// La lista blanca contra el esquema real (especificación §2.2; guía 4.3). Con una base migrada:
//
//   - las columnas de record-types.json existen en cada tabla con su tipo y su obligatoriedad, y las que viajan más
//     las excluidas son todas las de la tabla;
//   - la llave primaria (y la llave «sequence» de los libros) es la que usa ReadPage;
//   - la consulta de cada tipo corre contra una copia de su tabla (CREATE TEMP TABLE … LIKE, con todas sus columnas,
//     también las excluidas y las prohibidas, llenas) y cada columna se convierte con el formato del contrato; «data»
//     trae exactamente las columnas del tipo y la nube lo acepta sin cuarentena ni columnas descartadas;
//   - los renglones que crean las migraciones y una instalación de prueba se serializan igual, por páginas y por
//     «id», y la identidad reservada de soporte no viaja.
//
// Así la respuesta de la nube con «records.excluded_columns_dropped» es siempre 0.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/database"
)

// testDatabase abre la base temporal (exige un nombre adel_pos_test_*), la deja vacía y la migra.
func testDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("ADEL_TEST_DATABASE_URL")
	parsed, err := url.Parse(dsn)
	if err != nil || !strings.HasPrefix(parsed.Path, "/adel_pos_test_") {
		t.Fatal("Se requiere una base temporal exclusiva")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS app CASCADE; DROP TABLE IF EXISTS public.schema_migrations"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DROP SCHEMA IF EXISTS app CASCADE; DROP TABLE IF EXISTS public.schema_migrations")
	})
	return pool
}

// realColumn es una columna de una tabla real.
type realColumn struct {
	name     string
	sqlType  string
	nullable bool
}

func tableColumns(t *testing.T, ctx context.Context, querier Querier, schema string, table string) []realColumn {
	t.Helper()
	rows, err := querier.Query(ctx, `SELECT a.attname, format_type(a.atttypid, a.atttypmod), NOT a.attnotnull
        FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = $1 AND c.relname = $2 AND a.attnum > 0 AND NOT a.attisdropped
        ORDER BY a.attnum`, schema, table)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var columns []realColumn
	for rows.Next() {
		var column realColumn
		if err := rows.Scan(&column.name, &column.sqlType, &column.nullable); err != nil {
			t.Fatal(err)
		}
		columns = append(columns, column)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return columns
}

// contractSQLType es el tipo de PostgreSQL (format_type) de una columna del contrato.
func contractSQLType(column *Column) string {
	switch column.Kind {
	case KindNumeric:
		return fmt.Sprintf("numeric(%d,%d)", column.Precision, column.Scale)
	case KindTimestamp:
		return "timestamp with time zone"
	case KindTime:
		return "time without time zone"
	}
	return string(column.Kind)
}

// Las columnas de cada tipo existen en su tabla con el mismo tipo y la misma obligatoriedad, y las que viajan más las
// excluidas son exactamente las de la tabla.
func TestIntegrationColumnsMatchTheSchema(t *testing.T) {
	pool := testDatabase(t)
	ctx := context.Background()
	for _, recordType := range TableRecordTypes() {
		real := tableColumns(t, ctx, pool, "app", recordType.Table)
		if len(real) == 0 {
			t.Errorf("%s: la tabla app.%s no existe", recordType.Name, recordType.Table)
			continue
		}
		seen := map[string]bool{}
		for _, column := range real {
			seen[column.name] = true
			contractColumn := recordType.Column(column.name)
			switch {
			case contractColumn != nil:
				if contractSQLType(contractColumn) != column.sqlType || contractColumn.Nullable != column.nullable {
					t.Errorf("%s.%s: en la base %s (null=%t); en el contrato %s (null=%t)", recordType.Name, column.name,
						column.sqlType, column.nullable, contractSQLType(contractColumn), contractColumn.Nullable)
				}
			case recordType.IsExcluded(column.name):
			default:
				t.Errorf("%s.%s: la columna no está ni en las que viajan ni en las excluidas", recordType.Name, column.name)
			}
		}
		for _, name := range append(recordType.ColumnNames(), recordType.Excluded...) {
			if !seen[name] {
				t.Errorf("%s.%s: la columna del contrato no existe en la tabla", recordType.Name, name)
			}
		}
	}
}

// La llave de las páginas es la llave primaria de cada tabla, y la de «sequence» es única.
func TestIntegrationPageKeysAreTheTableKeys(t *testing.T) {
	pool := testDatabase(t)
	ctx := context.Background()
	keyQuery := `SELECT array_agg(a.attname::text ORDER BY k.position)
        FROM pg_index i
        JOIN pg_class c ON c.oid = i.indrelid JOIN pg_namespace n ON n.oid = c.relnamespace
        CROSS JOIN LATERAL unnest(i.indkey) WITH ORDINALITY AS k(attnum, position)
        JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = k.attnum
        WHERE n.nspname = 'app' AND c.relname = $1 AND %s
        GROUP BY i.indexrelid`
	for _, recordType := range TableRecordTypes() {
		var primary []string
		if err := pool.QueryRow(ctx, fmt.Sprintf(keyQuery, "i.indisprimary"), recordType.Table).Scan(&primary); err != nil {
			t.Fatalf("%s: %v", recordType.Name, err)
		}
		expected, _ := recordType.PageKeyColumns(OrderPrimaryKey)
		if strings.Join(primary, ",") != strings.Join(expected, ",") {
			t.Errorf("%s: la llave primaria es %v y ReadPage usa %v", recordType.Name, primary, expected)
		}
		if recordType.SupportsOrder(OrderSequence) {
			rows, err := pool.Query(ctx, fmt.Sprintf(keyQuery, "i.indisunique"), recordType.Table)
			if err != nil {
				t.Fatal(err)
			}
			unique := false
			for rows.Next() {
				var columns []string
				if err := rows.Scan(&columns); err != nil {
					t.Fatal(err)
				}
				if strings.Join(columns, ",") == "sequence" {
					unique = true
				}
			}
			rows.Close()
			if !unique {
				t.Errorf("%s: no tiene una llave única (sequence)", recordType.Name)
			}
		}
	}
}

// sampleLiteral es un valor de ejemplo para una columna de la copia de una tabla, según su tipo real.
func sampleLiteral(t *testing.T, recordType *RecordType, column realColumn, withheld bool) string {
	t.Helper()
	isID := false
	for _, name := range recordType.ID.Columns {
		if name == column.name {
			isID = true
		}
	}
	switch {
	case column.name == "support" && recordType.Table == "users", column.name == "reserved" && recordType.Table == "roles":
		return strconv.FormatBool(withheld)
	case column.sqlType == "uuid":
		return "gen_random_uuid()"
	case column.sqlType == "text" && isID:
		return "'usd_cash'"
	case column.sqlType == "text":
		return `$$Texto "con" comillas, ñ y \ diagonal$$ || chr(10) || 'fin'`
	case column.sqlType == "integer", column.sqlType == "smallint":
		return "7"
	case column.sqlType == "bigint":
		return "9007199254740991"
	case strings.HasPrefix(column.sqlType, "numeric("):
		return "12.5"
	case column.sqlType == "boolean":
		return "true"
	case column.sqlType == "timestamp with time zone":
		return "'2026-12-01 12:00:00.123456-06'::timestamptz"
	case column.sqlType == "date":
		return "'2026-12-01'::date"
	case column.sqlType == "time without time zone":
		return "'06:30:15'::time"
	case column.sqlType == "jsonb":
		return `'{"b": [1, 2.50, "x"], "a": null}'::jsonb`
	case column.sqlType == "text[]":
		return "ARRAY['uno', 'dos tres']"
	}
	t.Fatalf("%s.%s: tipo sin valor de ejemplo %s", recordType.Name, column.name, column.sqlType)
	return ""
}

// expectedJSON es lo que debe escribir el serializador para el valor de sampleLiteral de una columna del contrato.
func expectedJSON(recordType *RecordType, column *Column) string {
	for _, name := range recordType.ID.Columns {
		if name == column.Name && column.Kind == KindText {
			return `"usd_cash"`
		}
	}
	switch column.Kind {
	case KindText:
		return `"Texto \"con\" comillas, ñ y \\ diagonal\nfin"`
	case KindInteger, KindSmallint:
		return "7"
	case KindBigint:
		return "9007199254740991"
	case KindNumeric:
		return `"` + NormalizeDecimal("12.5", column.Scale) + `"`
	case KindBoolean:
		return "true"
	case KindTimestamp:
		return `"2026-12-01T18:00:00.123456Z"`
	case KindDate:
		return `"2026-12-01"`
	case KindTime:
		return `"06:30:15"`
	case KindJSON:
		return `{"a":null,"b":[1,2.50,"x"]}`
	case KindTextArray:
		return `["uno","dos tres"]`
	}
	return ""
}

// Cada tipo, contra una copia de su tabla con todas sus columnas llenas (también las excluidas y las prohibidas) y
// otra con las que admiten null en null: la consulta corre, cada columna se convierte con su formato, «data» trae
// exactamente las columnas del tipo y la nube lo acepta tal cual. Por páginas, por «sequence» y por «id».
func TestIntegrationEveryColumnConverts(t *testing.T) {
	pool := testDatabase(t)
	ctx := context.Background()
	probes, columns := 0, 0
	for _, recordType := range TableRecordTypes() {
		for _, nulls := range []bool{false, true} {
			columns += probeTable(t, ctx, pool, recordType, nulls)
			probes++
		}
	}
	if probes != 104 {
		t.Fatalf("copias probadas: %d", probes)
	}
	t.Logf("copias de tabla probadas: %d; columnas comprobadas una por una: %d", probes, columns)
}

// probeTable prueba un tipo contra una copia de su tabla y devuelve cuántas columnas comprobó.
func probeTable(t *testing.T, ctx context.Context, pool *pgxpool.Pool, recordType *RecordType, nulls bool) int {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	probe := "probe_" + recordType.Table
	relation := `pg_temp."` + probe + `"`
	if _, err := tx.Exec(ctx, `CREATE TEMP TABLE "`+probe+`" (LIKE app."`+recordType.Table+`") ON COMMIT DROP`); err != nil {
		t.Fatalf("%s: %v", recordType.Name, err)
	}
	// pg_temp es un alias: el catálogo guarda la copia en el esquema temporal de esta sesión (pg_temp_N).
	var temporarySchema string
	if err := tx.QueryRow(ctx, "SELECT nspname FROM pg_namespace WHERE oid = pg_my_temp_schema()").Scan(&temporarySchema); err != nil {
		t.Fatal(err)
	}
	real := tableColumns(t, ctx, tx, temporarySchema, probe)
	if len(real) != len(recordType.Columns)+len(recordType.Excluded) {
		t.Fatalf("%s: la copia tiene %d columnas", recordType.Name, len(real))
	}
	withheldRow := recordType.Table == "users" || recordType.Table == "roles"
	insert := func(withheld bool) {
		names := make([]string, 0, len(real))
		values := make([]string, 0, len(real))
		for _, column := range real {
			names = append(names, `"`+column.name+`"`)
			if nulls && column.nullable {
				values = append(values, "NULL")
			} else {
				values = append(values, sampleLiteral(t, recordType, column, withheld))
			}
		}
		statement := `INSERT INTO ` + relation + ` (` + strings.Join(names, ", ") + `) VALUES (` + strings.Join(values, ", ") + `)`
		if _, err := tx.Exec(ctx, statement); err != nil {
			t.Fatalf("%s: %v\n%s", recordType.Name, err, statement)
		}
	}
	insert(false)
	if withheldRow {
		insert(true)
	}

	page, err := recordType.readPage(ctx, tx, relation, OrderPrimaryKey, nil, 10)
	if err != nil {
		t.Fatalf("%s: %v", recordType.Name, err)
	}
	if len(page.Rows) != 1 || !page.Done || len(page.Next) == 0 {
		t.Fatalf("%s: la página trae %d registros (solo viaja uno)", recordType.Name, len(page.Rows))
	}
	row := page.Rows[0]
	var data map[string]json.RawMessage
	if err := json.Unmarshal(row.Data, &data); err != nil {
		t.Fatal(err)
	}
	if keys := dataKeys(t, row.Data); strings.Join(keys, ",") != strings.Join(recordType.ColumnNames(), ",") {
		t.Errorf("%s: claves %v; columnas %v", recordType.Name, keys, recordType.ColumnNames())
	}
	verified := 0
	for position := range recordType.Columns {
		column := &recordType.Columns[position]
		verified++
		got := string(data[column.Name])
		switch {
		case nulls && column.Nullable:
			if got != "null" {
				t.Errorf("%s.%s: %s; esperado null", recordType.Name, column.Name, got)
			}
		case column.Kind == KindUUID:
			var text string
			if err := json.Unmarshal(data[column.Name], &text); err != nil || !IsUUID(text) {
				t.Errorf("%s.%s: %s no es un UUID en minúsculas", recordType.Name, column.Name, got)
			}
		default:
			if want := expectedJSON(recordType, column); got != want {
				t.Errorf("%s.%s: %s; esperado %s", recordType.Name, column.Name, got, want)
			}
		}
	}
	checked := CheckRecord(&Record{Type: row.Type, ID: row.ID, Version: 1, Data: row.Data})
	if checked.Problem != nil || checked.Dropped != nil {
		t.Errorf("%s: la nube lo pondría en cuarentena o descartaría columnas: %+v %v", recordType.Name, checked.Problem, checked.Dropped)
	}
	for _, name := range recordType.Excluded {
		if strings.Contains(string(row.Data), `"`+name+`":`) && recordType.Column(name) == nil {
			// Una columna excluida puede llamarse como una clave de dentro de un jsonb; en primer nivel nunca.
			if _, found := data[name]; found {
				t.Errorf("%s: data trae la columna excluida %s", recordType.Name, name)
			}
		}
	}

	// La siguiente página empieza después: vacía.
	next, err := recordType.readPage(ctx, tx, relation, OrderPrimaryKey, page.Next, 10)
	if err != nil || len(next.Rows) != 0 || !next.Done {
		t.Errorf("%s: la página siguiente debía venir vacía: %d %v", recordType.Name, len(next.Rows), err)
	}
	if recordType.SupportsOrder(OrderSequence) {
		bySequence, err := recordType.readPage(ctx, tx, relation, OrderSequence, nil, 10)
		if err != nil || len(bySequence.Rows) != 1 || string(bySequence.Rows[0].Data) != string(row.Data) || bySequence.Next[0] != "9007199254740991" {
			t.Errorf("%s: por sequence: %+v %v", recordType.Name, bySequence, err)
		}
	}

	// Por «id»: el mismo registro, el inexistente como borrado y el de soporte como retenido.
	ids := []string{row.ID}
	missing := missingID(recordType)
	if missing != "" {
		ids = append(ids, missing)
	}
	if withheldRow {
		var withheldID string
		filter := map[string]string{"users": `"support"`, "roles": `"reserved"`}[recordType.Table]
		if err := tx.QueryRow(ctx, `SELECT id::text FROM `+relation+` WHERE `+filter).Scan(&withheldID); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, withheldID)
		lookup, err := recordType.readByID(ctx, tx, relation, ids)
		if err != nil || len(lookup.Rows) != 1 || len(lookup.Withheld) != 1 || lookup.Withheld[0] != withheldID ||
			len(lookup.Missing) != 1 || lookup.Missing[0] != missing {
			t.Errorf("%s: por id: %+v %v", recordType.Name, lookup, err)
		}
		return verified
	}
	lookup, err := recordType.readByID(ctx, tx, relation, append(ids, row.ID))
	if err != nil {
		t.Fatalf("%s: %v", recordType.Name, err)
	}
	if len(lookup.Rows) != 1 || string(lookup.Rows[0].Data) != string(row.Data) || lookup.Rows[0].ID != row.ID || len(lookup.Withheld) != 0 {
		t.Errorf("%s: por id no da el mismo registro: %+v", recordType.Name, lookup)
	}
	if missing != "" && (len(lookup.Missing) != 1 || lookup.Missing[0] != missing) {
		t.Errorf("%s: el id inexistente debía ir en Missing: %+v", recordType.Name, lookup.Missing)
	}
	return verified
}

// missingID es un «id» bien formado del tipo que no existe en la copia (vacío en las tablas de una fila).
func missingID(recordType *RecordType) string {
	if recordType.ID.Kind != IDColumns {
		return ""
	}
	parts := make([]string, len(recordType.ID.Columns))
	for position, name := range recordType.ID.Columns {
		switch recordType.Column(name).Kind {
		case KindUUID:
			parts[position] = "4b9e4f1c-0d4a-4c43-9d8a-5f5b6f1f2a3b"
		case KindText:
			parts[position] = "no_existe"
		default:
			parts[position] = "8"
		}
	}
	return strings.Join(parts, ":")
}

// Los renglones que crean las migraciones y una instalación de prueba (el establecimiento, los roles de fábrica como
// los crea el asistente (administration.ensureFoundations), el administrador con su contraseña y su PIN, una caja,
// una terminal con su secreto, un área, una mesa y una categoría), leídos como el
// envío: en una transacción REPEATABLE READ READ ONLY, por páginas de 2 y por «id». Cada registro trae exactamente sus
// columnas, la nube lo acepta, ningún secreto viaja y la identidad reservada de soporte nunca sale.
func TestIntegrationRealInstallationRows(t *testing.T) {
	pool := testDatabase(t)
	ctx := context.Background()
	const passwordHash = "hash-de-prueba-de-la-nube"
	const pinHash = "pin-de-prueba-de-la-nube"
	const deviceSecret = "secreto-de-prueba-de-la-nube"
	setup := `
        INSERT INTO app.roles(code, name, reserved) VALUES ('administrator', 'Administrador', false),
            ('supervisor', 'Supervisor', false), ('cashier', 'Cajero', false), ('waiter', 'Mesero', false),
            ('kitchen', 'Cocina', false), ('inventory', 'Inventarios', false), ('finance', 'Finanzas', false)
            ON CONFLICT DO NOTHING;
        INSERT INTO app.establishment(name, timezone, currency, phone, email, address, theme)
            VALUES ('Restaurante de prueba', 'America/Monterrey', 'MXN', '81 0000 0000', 'prueba@example.com', 'Calle 1', 'dark');
        INSERT INTO app.users(username, display_name, password_hash, pin_hash, pin_set_at, role_id, initial_password)
            SELECT 'admin', 'Administrador', '` + passwordHash + `', '` + pinHash + `', now(), id, true
            FROM app.roles WHERE code = 'administrator';
        INSERT INTO app.registers(name) VALUES ('Caja 1');
        INSERT INTO app.devices(name, secret_hash, register_id) SELECT 'Caja principal', '` + deviceSecret + `', id FROM app.registers;
        INSERT INTO app.restaurant_areas(name) VALUES ('Salón');
        INSERT INTO app.restaurant_tables(area_id, name) SELECT id, 'Mesa 1' FROM app.restaurant_areas;
        INSERT INTO app.catalog_categories(name, color) VALUES ('Bebidas', 'blue');`
	if _, err := pool.Exec(ctx, setup); err != nil {
		t.Fatal(err)
	}
	var supportUser, supportRole string
	if err := pool.QueryRow(ctx, "SELECT u.id::text, u.role_id::text FROM app.users u WHERE u.support").Scan(&supportUser, &supportRole); err != nil {
		t.Fatal(err)
	}

	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	counts := map[string]int{}
	total := 0
	for _, recordType := range TableRecordTypes() {
		var rows []Row
		var cursor Cursor
		for pages := 0; ; pages++ {
			page, err := recordType.ReadPage(ctx, tx, OrderPrimaryKey, cursor, 2)
			if err != nil {
				t.Fatalf("%s: %v", recordType.Name, err)
			}
			rows = append(rows, page.Rows...)
			cursor = page.Next
			if page.Done {
				break
			}
			if pages > 1000 {
				t.Fatalf("%s: las páginas no terminan", recordType.Name)
			}
		}
		counts[recordType.Name] = len(rows)
		total += len(rows)
		ids := make([]string, len(rows))
		for position, row := range rows {
			ids[position] = row.ID
			if keys := dataKeys(t, row.Data); strings.Join(keys, ",") != strings.Join(recordType.ColumnNames(), ",") {
				t.Errorf("%s %s: claves %v", recordType.Name, row.ID, keys)
			}
			checked := CheckRecord(&Record{Type: row.Type, ID: row.ID, Version: 1, Data: row.Data})
			if checked.Problem != nil || checked.Dropped != nil {
				t.Errorf("%s %s: %+v %v", recordType.Name, row.ID, checked.Problem, checked.Dropped)
			}
			for _, secret := range []string{passwordHash, pinHash, deviceSecret} {
				if strings.Contains(string(row.Data), secret) {
					t.Errorf("%s %s: viaja un secreto", recordType.Name, row.ID)
				}
			}
			if row.ID == supportUser || row.ID == supportRole {
				t.Errorf("%s: la identidad reservada de soporte viajó", recordType.Name)
			}
		}
		if len(ids) > 0 {
			lookup, err := recordType.ReadByID(ctx, tx, ids)
			if err != nil {
				t.Fatalf("%s: %v", recordType.Name, err)
			}
			if len(lookup.Rows) != len(rows) || len(lookup.Missing) != 0 {
				t.Errorf("%s: por id trajo %d de %d", recordType.Name, len(lookup.Rows), len(rows))
			}
			for position := range lookup.Rows {
				if lookup.Rows[position].ID != rows[position].ID || string(lookup.Rows[position].Data) != string(rows[position].Data) {
					t.Errorf("%s %s: por id y por página no dan lo mismo", recordType.Name, rows[position].ID)
				}
			}
		}
	}
	for _, check := range []struct {
		typeName string
		id       string
	}{{"users", supportUser}, {"roles", supportRole}} {
		lookup, err := LookupRecordType(check.typeName).ReadByID(ctx, tx, []string{check.id})
		if err != nil || len(lookup.Withheld) != 1 || len(lookup.Rows) != 0 || len(lookup.Missing) != 0 {
			t.Errorf("%s: la identidad de soporte debía quedar retenida: %+v %v", check.typeName, lookup, err)
		}
	}
	for _, name := range []string{
		"establishment", "inventory_settings", "payment_settings", "establishment_features", "users", "roles", "devices",
		"registers", "restaurant_areas", "restaurant_tables", "catalog_categories", "catalog_price_lists",
		"payment_methods", "discount_reasons", "account_cancel_reasons", "cash_expense_categories", "inventory_warehouses",
		"inventory_units",
	} {
		if counts[name] == 0 {
			t.Errorf("%s: no se serializó ningún renglón", name)
		}
	}
	if counts["users"] != 1 || counts["roles"] != 7 {
		t.Errorf("viajan solo el administrador (%d) y los 7 roles de fábrica (%d)", counts["users"], counts["roles"])
	}
	names := make([]string, 0, len(counts))
	for name, count := range counts {
		if count > 0 {
			names = append(names, name+"="+strconv.Itoa(count))
		}
	}
	sort.Strings(names)
	t.Logf("registros serializados: %d (%s)", total, strings.Join(names, ", "))
}
