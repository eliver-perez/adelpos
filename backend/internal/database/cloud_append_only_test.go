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
)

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

func TestCloudAppendOnlyTablesNeverUpdated(t *testing.T) {
	tables := appendOnlyTables(t)
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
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
		checked++
		relative, _ := filepath.Rel(root, path)
		for _, write := range appendOnlyWrites(string(raw), tables) {
			t.Errorf("%s: %s sobre una tabla de un tipo que solo se agrega", relative, write)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Si el recorrido no encontrara el código (otra carpeta de trabajo), no probaría nada.
	if checked < 300 {
		t.Fatalf("solo se revisaron %d archivos de Go en %s", checked, root)
	}
	all, err := ReadMigrations(migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	for _, migration := range all {
		if migration.Version < 33 {
			continue
		}
		for _, write := range appendOnlyWrites(migration.SQL, tables) {
			t.Errorf("%s: %s sobre una tabla de un tipo que solo se agrega", migration.Name, write)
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
		"DELETE FROM app.payments":                                                                                                      0,
	} {
		if got := appendOnlyWrites(source, tables); len(got) != want {
			t.Errorf("%q: %d hallazgos %v, se esperaban %d", source, len(got), got, want)
		}
	}
}
