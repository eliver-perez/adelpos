package database

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"local/ad-el-pos/server/migrations"
)

// Etapa N1 (Fase B; §4.2 de la especificación y guía de la nube 5, regla 2): las 25 tablas de tipos que solo se agregan
// nunca reciben un UPDATE ni un ON CONFLICT … DO UPDATE. La carga inicial las lee por su llave de orden o por rangos de
// ctid, y sus disparadores solo atienden INSERT: un UPDATE cambiaría un registro que la nube ya no vuelve a recibir (su
// versión es siempre 1) y podría mover el renglón a una página ya leída. Esta prueba revisa el código de backend/ (sin
// las pruebas, que fechan hacia atrás filas de su base desechable) y las migraciones desde la 0033, y falla si aparece
// uno. No necesita base de datos.
//
// Revisión G1-O3: tampoco reciben un DELETE ni un TRUNCATE las 14 tablas de esos tipos que no son legacy_* y
// restaurant_item_units, de donde sale unit_cancellation (cloudsync/records/cancellations.go). Ninguna tiene disparador de
// DELETE y sus tipos no admiten deleted: true: un borrado dejaría en la nube un registro que ya no existe, sin aviso. Las
// once legacy_* sí se borran al reemplazar un lote (contrato 9.7: esos borrados no se envían; basta el status del lote).
// Hoy no hay ninguno: la búsqueda en internal/, cmd/ y migrations/ solo encontró DELETE sobre otras tablas y ninguna
// llave foránea ON DELETE CASCADE hacia estas (la única cascada es la de license_seats). Un DELETE con la tabla armada en
// tiempo de ejecución no se puede revisar por nombre: solo se admiten los tres que existen hoy (allowedDynamicDeletes),
// con las tablas a las que pueden ir leídas de su mismo archivo.

// appendOnlyTables son las tablas de los tipos que solo se agregan, de record-types.json.
func appendOnlyTables(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "nube", "v1", "schemas", "record-types.json"))
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Types []struct {
			Table   *string `json:"table"`
			Mutable bool    `json:"mutable"`
		} `json:"types"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	tables := []string{}
	for _, kind := range document.Types {
		if kind.Table != nil && !kind.Mutable {
			tables = append(tables, *kind.Table)
		}
	}
	if len(tables) != 25 {
		t.Fatalf("se esperaban 25 tablas de tipos que solo se agregan: %v", tables)
	}
	return tables
}

var (
	// updatePattern es un UPDATE (o MERGE) sobre una tabla de app, con o sin ONLY ni comillas.
	updatePattern = regexp.MustCompile(`(?i)\b(?:UPDATE|MERGE\s+INTO)\s+(?:ONLY\s+)?"?app"?\s*\.\s*"?([a-z_][a-z0-9_]*)"?`)
	// insertPattern es un INSERT sobre una tabla de app.
	insertPattern = regexp.MustCompile(`(?i)\bINSERT\s+INTO\s+"?app"?\s*\.\s*"?([a-z_][a-z0-9_]*)"?`)
	// conflictUpdatePattern es ON CONFLICT … DO UPDATE dentro de la misma sentencia.
	conflictUpdatePattern = regexp.MustCompile(`(?is)\bON\s+CONFLICT\b.*?\bDO\s+UPDATE\b`)
	// statementEnd corta la sentencia de un INSERT: el fin de la cadena de Go o de la sentencia SQL, u otra sentencia.
	statementEnd = regexp.MustCompile("(?i)[`;]|\\bINSERT\\s+INTO\\b|\\bUPDATE\\s+(?:ONLY\\s+)?\"?app\"?\\.")
	// lineComment es un comentario de una línea de Go (//) o de SQL (--).
	lineComment = regexp.MustCompile(`(?m)^\s*(?://|--).*$`)
	// deletePattern es un DELETE sobre una tabla de app, con o sin ONLY ni comillas.
	deletePattern = regexp.MustCompile(`(?i)\bDELETE\s+FROM\s+(?:ONLY\s+)?"?app"?\s*\.\s*"?([a-z_][a-z0-9_]*)"?`)
	// truncatePattern es un TRUNCATE de una o varias tablas de app; truncateTable saca cada una.
	truncatePattern = regexp.MustCompile(`(?i)\bTRUNCATE\s+(?:TABLE\s+)?(?:ONLY\s+)?"?app"?\s*\.\s*"?[a-z_][a-z0-9_]*"?(?:\s*,\s*(?:ONLY\s+)?"?app"?\s*\.\s*"?[a-z_][a-z0-9_]*"?)*`)
	truncateTable   = regexp.MustCompile(`(?i)"?app"?\s*\.\s*"?([a-z_][a-z0-9_]*)"?`)
	// dynamicDeletePattern es un DELETE cuya tabla se arma en tiempo de ejecución ("DELETE FROM app."+tabla o
	// fmt.Sprintf("DELETE FROM app.%s", …)).
	dynamicDeletePattern = regexp.MustCompile("(?i)\\bDELETE\\s+FROM\\s+(?:ONLY\\s+)?(?:\"?app\"?\\s*\\.\\s*)?(?:%[\\[\\]0-9]*s|[\"`]\\s*\\+)")
	// quotedName es un nombre de tabla entre comillas de Go.
	quotedName = regexp.MustCompile(`"([a-z_][a-z0-9_]*)"`)
)

// allowedDynamicDeletes son los DELETE con la tabla armada que existen hoy, por archivo: cuántos hay y dónde están, en
// el mismo archivo, las tablas a las que pueden ir (tables: cada nombre entre comillas de lo que encuentra). Ninguna
// puede ser de las que no se borran.
var allowedDynamicDeletes = map[string]struct {
	count  int
	tables *regexp.Regexp
}{
	// Al reemplazar un lote importado se borran sus filas de historyTables: las once legacy_* de los tipos (contrato 9.7:
	// esos borrados no se envían) y legacy_price_history, que no se envía.
	"internal/legacyimport/write.go": {count: 1, tables: regexp.MustCompile(`(?s)var historyTables = \[\]string\{.*?\}`)},
	// Al repetir la importación se retira una entidad viva de un lote anterior que ya no viene en el paquete (liveTables:
	// el catálogo, las áreas, las mesas y los usuarios; tipos que cambian, con disparador de DELETE).
	"internal/legacyimport/write_live.go": {count: 1, tables: regexp.MustCompile(`table:\s*"[a-z_][a-z0-9_]*"`)},
	// Al guardar una promoción se reemplazan sus productos, categorías y listas de precios.
	"internal/catalog/persistence.go": {count: 1, tables: regexp.MustCompile(`\{"[a-z_][a-z0-9_]*",\s*"[a-z_]+",\s*value\.`)},
}

// deleteGuardedTables son las tablas que nunca reciben un DELETE ni un TRUNCATE: las de los tipos que solo se agregan
// sin las once legacy_*, y restaurant_item_units (unit_cancellation).
func deleteGuardedTables(t *testing.T) []string {
	t.Helper()
	tables := []string{"restaurant_item_units"}
	for _, table := range appendOnlyTables(t) {
		if !strings.HasPrefix(table, "legacy_") {
			tables = append(tables, table)
		}
	}
	if len(tables) != 15 {
		t.Fatalf("se esperaban las 14 tablas que solo se agregan sin las legacy_* y restaurant_item_units: %v", tables)
	}
	return tables
}

// appendOnlyDeletes devuelve los DELETE y TRUNCATE sobre las tablas dadas que aparecen en source, y cuántos DELETE con la
// tabla armada hay.
func appendOnlyDeletes(source string, tables []string) ([]string, int) {
	source = lineComment.ReplaceAllString(source, "")
	found := []string{}
	for _, match := range deletePattern.FindAllStringSubmatchIndex(source, -1) {
		if table := strings.ToLower(source[match[2]:match[3]]); slices.Contains(tables, table) {
			found = append(found, strings.Join(strings.Fields(source[match[0]:match[1]]), " "))
		}
	}
	for _, statement := range truncatePattern.FindAllString(source, -1) {
		for _, name := range truncateTable.FindAllStringSubmatch(statement, -1) {
			if table := strings.ToLower(name[1]); slices.Contains(tables, table) {
				found = append(found, "TRUNCATE app."+table)
			}
		}
	}
	return found, len(dynamicDeletePattern.FindAllStringIndex(source, -1))
}

// appendOnlyWrites devuelve las escrituras prohibidas sobre las tablas dadas que aparecen en source.
func appendOnlyWrites(source string, tables []string) []string {
	source = lineComment.ReplaceAllString(source, "")
	found := []string{}
	for _, match := range updatePattern.FindAllStringSubmatchIndex(source, -1) {
		if table := strings.ToLower(source[match[2]:match[3]]); slices.Contains(tables, table) {
			found = append(found, strings.Join(strings.Fields(source[match[0]:match[1]]), " "))
		}
	}
	for _, match := range insertPattern.FindAllStringSubmatchIndex(source, -1) {
		table := strings.ToLower(source[match[2]:match[3]])
		if !slices.Contains(tables, table) {
			continue
		}
		rest := source[match[1]:]
		if end := statementEnd.FindStringIndex(rest); end != nil {
			rest = rest[:end[0]]
		}
		if conflictUpdatePattern.MatchString(rest) {
			found = append(found, "INSERT INTO app."+table+" … ON CONFLICT … DO UPDATE")
		}
	}
	return found
}

// backendSource es un archivo de Go de backend/ (sin las pruebas) o una migración desde la 0033.
type backendSource struct {
	name   string
	source string
}

// backendSources reúne lo que revisan las pruebas de las tablas que solo se agregan.
func backendSources(t *testing.T) []backendSource {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	sources := []backendSource{}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if name := entry.Name(); name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(root, path)
		sources = append(sources, backendSource{name: filepath.ToSlash(relative), source: string(raw)})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Si el recorrido no encontrara el código (otra carpeta de trabajo), no probaría nada.
	if len(sources) < 300 {
		t.Fatalf("solo se revisaron %d archivos de Go en %s", len(sources), root)
	}
	all, err := ReadMigrations(migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	for _, migration := range all {
		if migration.Version >= 33 {
			sources = append(sources, backendSource{name: migration.Name, source: migration.SQL})
		}
	}
	return sources
}

func TestCloudAppendOnlyTablesNeverUpdated(t *testing.T) {
	tables := appendOnlyTables(t)
	for _, file := range backendSources(t) {
		for _, write := range appendOnlyWrites(file.source, tables) {
			t.Errorf("%s: %s sobre una tabla de un tipo que solo se agrega", file.name, write)
		}
	}
}

// Revisión G1-O3: ningún DELETE ni TRUNCATE sobre las tablas que solo se agregan (sin las legacy_*) ni sobre
// restaurant_item_units, y ningún DELETE con la tabla armada fuera de los tres de hoy, que no pueden ir a ellas.
func TestCloudAppendOnlyTablesNeverDeleted(t *testing.T) {
	tables := deleteGuardedTables(t)
	seen := map[string]bool{}
	for _, file := range backendSources(t) {
		found, dynamic := appendOnlyDeletes(file.source, tables)
		for _, write := range found {
			t.Errorf("%s: %s sobre una tabla sin disparador de DELETE (un tipo que solo se agrega o unit_cancellation)", file.name, write)
		}
		allowed, listed := allowedDynamicDeletes[file.name]
		if dynamic != allowed.count {
			t.Errorf("%s: %d DELETE con la tabla armada y se esperaban %d: revisa a qué tablas pueden ir y anótalo en allowedDynamicDeletes",
				file.name, dynamic, allowed.count)
		}
		if !listed {
			continue
		}
		seen[file.name] = true
		names := []string{}
		for _, text := range allowed.tables.FindAllString(file.source, -1) {
			for _, name := range quotedName.FindAllStringSubmatch(text, -1) {
				names = append(names, name[1])
			}
		}
		if len(names) == 0 {
			t.Errorf("%s: no se encontraron las tablas del DELETE con la tabla armada", file.name)
		}
		for _, name := range names {
			if slices.Contains(tables, name) {
				t.Errorf("%s: el DELETE con la tabla armada puede ir a app.%s, que no se borra", file.name, name)
			}
		}
	}
	for name := range allowedDynamicDeletes {
		if !seen[name] {
			t.Errorf("%s ya no existe: quítalo de allowedDynamicDeletes", name)
		}
	}
}

// TestAppendOnlyWritesDetector: la búsqueda encuentra lo que debe y no confunde otras tablas ni los comentarios.
func TestAppendOnlyWritesDetector(t *testing.T) {
	tables := []string{"payments", "legacy_sales", "cash_movements"}
	for source, want := range map[string]int{
		"UPDATE app.payments SET amount=1":                                                                                              1,
		"update  app.payments p set amount=1":                                                                                           1,
		`UPDATE ONLY "app"."legacy_sales" SET x=1`:                                                                                      1,
		"MERGE INTO app.cash_movements m USING x ON true WHEN MATCHED THEN UPDATE SET a=1":                                              1,
		"INSERT INTO app.payments(id) VALUES ($1) ON CONFLICT (id) DO UPDATE SET amount=EXCLUDED.amount":                                1,
		"`INSERT INTO app.payments(id)\n VALUES ($1)\n ON CONFLICT (id)\n DO UPDATE SET a=1`":                                           1,
		"INSERT INTO app.payments(id) VALUES ($1) ON CONFLICT DO NOTHING":                                                               0,
		"INSERT INTO app.payments(id) VALUES ($1)`; x := `INSERT INTO app.registers(id) VALUES ($1) ON CONFLICT (id) DO UPDATE SET a=1": 0,
		"UPDATE app.payment_settings SET tax_rate=16":                                                                                   0,
		"UPDATE app.legacy_import_batches SET status='replaced'":                                                                        0,
		"// UPDATE app.payments SET amount=1":                                                                                           0,
		"-- UPDATE app.payments SET amount=1":                                                                                           0,
		"SELECT * FROM app.payments FOR UPDATE":                                                                                         0,
		// Los DELETE los vigila appendOnlyDeletes (TestCloudAppendOnlyTablesNeverDeleted).
		"DELETE FROM app.payments": 0,
	} {
		if got := appendOnlyWrites(source, tables); len(got) != want {
			t.Errorf("%q: %d hallazgos %v, se esperaban %d", source, len(got), got, want)
		}
	}
}

// TestAppendOnlyDeletesDetector: la búsqueda de DELETE y TRUNCATE encuentra lo que debe, no confunde otras tablas ni los
// comentarios y cuenta los DELETE con la tabla armada.
func TestAppendOnlyDeletesDetector(t *testing.T) {
	tables := []string{"payments", "restaurant_item_units"}
	for source, want := range map[string][2]int{
		"DELETE FROM app.payments": {1, 0},
		"delete  from app.payments p USING app.registers r WHERE p.id=r.id":              {1, 0},
		`DELETE FROM ONLY "app"."restaurant_item_units" WHERE id=$1`:                     {1, 0},
		"WITH gone AS (DELETE FROM app.payments RETURNING id) SELECT count(*) FROM gone": {1, 0},
		"TRUNCATE app.payments": {1, 0},
		"TRUNCATE TABLE app.registers, ONLY app.restaurant_item_units, app.payments": {2, 0},
		"DELETE FROM app.payment_settings":                                           {0, 0},
		"DELETE FROM app.legacy_payments WHERE batch_id=$1":                          {0, 0},
		"// DELETE FROM app.payments":                                                {0, 0},
		"-- TRUNCATE app.payments":                                                   {0, 0},
		"BEFORE TRUNCATE ON app.payments":                                            {0, 0},
		"UPDATE app.payments SET amount=1":                                           {0, 0},
		`tx.Exec(ctx, "DELETE FROM app."+table+" WHERE batch_id = $1")`:              {0, 1},
		`fmt.Sprintf("DELETE FROM app.%s WHERE id = $1", table)`:                     {0, 1},
		`fmt.Sprintf("DELETE FROM app.%[1]s WHERE id = $1", table)`:                  {0, 1},
		"tx.Exec(ctx, `DELETE FROM app.license_seats seat WHERE `+condition)":        {0, 0},
	} {
		got, dynamic := appendOnlyDeletes(source, tables)
		if len(got) != want[0] || dynamic != want[1] {
			t.Errorf("%q: %d hallazgos %v y %d con la tabla armada, se esperaban %d y %d", source, len(got), got, dynamic, want[0], want[1])
		}
	}
}
