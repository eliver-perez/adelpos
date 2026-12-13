//go:build integration

package database

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/product"
	"local/ad-el-pos/server/migrations"
)

// Etapa N3 (Fase B, N3-D8): actualización desde el esquema 34 con lo que dejó la 0.21.0 (los datos de la prueba de la
// K1.1, de la M1 y de la L2, sus renglones de la tabla de salida, y una sucursal vinculada con su estado del envío, una
// pausa, un lote pendiente y el último corte comparado de la N2). La sección «Fase B» de la 0035 solo agrega a la fila
// de app.cloud_state lo que dijo la última consulta de fondo de la conexión automática (el SHA-256 de la licencia, si
// dijo «ready» y cuándo), vacío y apagado, con sus restricciones; ninguna fila de ninguna tabla existente cambia
// (tampoco la del estado). Es repetible y deja la base vacía.
func TestStageN3Upgrade(t *testing.T) {
	dsn := os.Getenv("ADEL_TEST_DATABASE_URL")
	u, err := url.Parse(dsn)
	if err != nil || !strings.HasPrefix(u.Path, "/adel_pos_test_") {
		t.Fatal("Se requiere una base temporal exclusiva")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("pool creation failed")
	}
	defer pool.Close()
	reset := func() {
		if _, err := pool.Exec(context.Background(), "DROP SCHEMA IF EXISTS app CASCADE; DROP TABLE IF EXISTS public.schema_migrations"); err != nil {
			t.Fatal(err)
		}
	}
	reset()
	defer reset()
	expected, err := ReadMigrations(migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	if last := expected[len(expected)-1].Version; last < 35 || last != product.Read().SchemaVersion {
		t.Fatalf("la última migración (%d) no coincide con el esquema del producto (%d)", last, product.Read().SchemaVersion)
	}
	schema34 := fstest.MapFS{}
	for _, migration := range expected {
		if migration.Version <= 34 {
			schema34[migration.Name] = &fstest.MapFile{Data: []byte(migration.SQL)}
		}
	}
	if n, err := Apply(ctx, pool, schema34); err != nil || n != 34 {
		t.Fatalf("no se preparó el esquema 34: %d %v", n, err)
	}
	if _, err := pool.Exec(ctx, stageK11ExistingData+stageM1ExistingData+stageL2ExistingData+stageN2ExistingCloud+
		stageN3ExistingCheckpoint); err != nil {
		t.Fatal(err)
	}
	var outbox int
	if err := pool.QueryRow(ctx, "SELECT count(*)::int FROM app.cloud_outbox").Scan(&outbox); err != nil || outbox == 0 {
		t.Fatalf("los datos existentes no dejaron renglones de salida: %d %v", outbox, err)
	}
	tables := stageA1Tables(ctx, t, pool)
	before := map[string]string{}
	for table, columns := range tables {
		before[table] = stageA1Snapshot(ctx, t, pool, table, columns)
	}
	if n, err := Migrate(ctx, pool); err != nil || n != len(expected)-34 {
		t.Fatalf("la 0035 no se aplicó sobre el esquema 34: %d %v", n, err)
	}
	if n, err := Migrate(ctx, pool); err != nil || n != 0 {
		t.Fatal("la 0035 no es repetible")
	}
	for table, columns := range tables {
		if after := stageA1Snapshot(ctx, t, pool, table, columns); after != before[table] {
			t.Fatalf("la 0035 cambió filas existentes de %s:\nantes   %s\ndespués %s", table, before[table], after)
		}
	}
	checkStageN3PhaseB(ctx, t, pool, tables["cloud_state"])
}

// stageN3ExistingCheckpoint es el último corte comparado que dejó la 0.21.0 (la sección «Fase A» de la 0034).
const stageN3ExistingCheckpoint = `
UPDATE app.cloud_state SET compared_checkpoint_id='aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa', compared_checkpoint_result='match',
    compared_checkpoint_at='2026-12-07T18:06:00Z', compared_checkpoint_epoch='epoca-0-20-0';
`

// checkStageN3PhaseB: la sección «Fase B» agrega a cloud_state exactamente las tres columnas de la consulta de fondo
// (auto_check_license_sha256, auto_check_ready y auto_check_at), vacías y apagada en la fila que ya existía (ninguna
// con el prefijo «last_»: stagen1_upgrade_test.go lo comprueba con la última migración). El SHA-256 y la hora van juntos, el SHA-256 es hexadecimal en minúsculas de 64 caracteres, y
// «ready» no puede estar encendido sin el SHA-256 de la licencia consultada.
func checkStageN3PhaseB(ctx context.Context, t *testing.T, pool *pgxpool.Pool, columnsBefore string) {
	t.Helper()
	var added string
	if err := pool.QueryRow(ctx, `SELECT string_agg(column_name::text || ':' || data_type, ',' ORDER BY column_name)
        FROM information_schema.columns WHERE table_schema='app' AND table_name='cloud_state'
            AND NOT (column_name = ANY(string_to_array($1, ',')))`, columnsBefore).Scan(&added); err != nil ||
		added != "auto_check_at:timestamp with time zone,auto_check_license_sha256:text,auto_check_ready:boolean" {
		t.Fatalf("columnas nuevas de cloud_state: %q %v", added, err)
	}
	var empty bool
	if err := pool.QueryRow(ctx, `SELECT auto_check_license_sha256 IS NULL AND NOT auto_check_ready AND auto_check_at IS NULL
        FROM app.cloud_state`).Scan(&empty); err != nil || !empty {
		t.Fatalf("la consulta de fondo nace vacía: %v %v", empty, err)
	}
	const full = "UPDATE app.cloud_state SET auto_check_license_sha256=repeat('a',64),auto_check_ready=true,auto_check_at=now()"
	for name, statement := range map[string]string{
		"un SHA-256 en mayúsculas":        strings.Replace(full, "repeat('a',64)", "repeat('A',64)", 1),
		"un SHA-256 corto":                strings.Replace(full, "repeat('a',64)", "repeat('a',63)", 1),
		"un SHA-256 que no es hex":        strings.Replace(full, "repeat('a',64)", "repeat('g',64)", 1),
		"un SHA-256 sin hora":             "UPDATE app.cloud_state SET auto_check_license_sha256=repeat('a',64)",
		"una hora sin SHA-256":            "UPDATE app.cloud_state SET auto_check_at=now()",
		"«ready» sin SHA-256 ni hora":     "UPDATE app.cloud_state SET auto_check_ready=true",
		"«ready» nulo":                    "UPDATE app.cloud_state SET auto_check_ready=NULL",
		"«ready» y hora sin el SHA-256":   "UPDATE app.cloud_state SET auto_check_ready=true,auto_check_at=now()",
		"«ready» y SHA-256 sin la hora":   "UPDATE app.cloud_state SET auto_check_ready=true,auto_check_license_sha256=repeat('a',64)",
		"un SHA-256 con espacio al final": strings.Replace(full, "repeat('a',64)", "repeat('a',64)||' '", 1),
	} {
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("cloud_state acepta %s", name)
		}
	}
	for _, statement := range []string{full, strings.Replace(full, "auto_check_ready=true", "auto_check_ready=false", 1)} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("una consulta de fondo válida: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE app.cloud_state SET auto_check_license_sha256=NULL,auto_check_ready=false,
        auto_check_at=NULL`); err != nil {
		t.Fatal(err)
	}
}
