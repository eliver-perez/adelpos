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

// Etapa L2 (Fase B): actualización desde el esquema 31 con lo que dejó la 0.18.0 (los datos de la prueba de la K1.1 y de
// la M1) y la licencia de la L1 (las segundas copias de la revisión aceptada y de la última hora confiable). La sección
// «Fase B» de la 0032 crea app.license_used_unlocks vacía, con sus restricciones; ninguna fila de ninguna tabla existente
// cambia (tampoco la hora confiable ni su fuente). Es repetible y deja la base vacía.
func TestStageL2Upgrade(t *testing.T) {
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
	if last := expected[len(expected)-1].Version; last < 32 || last != product.Read().SchemaVersion {
		t.Fatalf("la última migración (%d) no coincide con el esquema del producto (%d)", last, product.Read().SchemaVersion)
	}
	schema31 := fstest.MapFS{}
	for _, migration := range expected {
		if migration.Version <= 31 {
			schema31[migration.Name] = &fstest.MapFile{Data: []byte(migration.SQL)}
		}
	}
	if n, err := Apply(ctx, pool, schema31); err != nil || n != 31 {
		t.Fatalf("no se preparó el esquema 31: %d %v", n, err)
	}
	if _, err := pool.Exec(ctx, stageK11ExistingData+stageM1ExistingData+stageL2ExistingData); err != nil {
		t.Fatal(err)
	}
	tables := stageA1Tables(ctx, t, pool)
	before := map[string]string{}
	for table, columns := range tables {
		before[table] = stageA1Snapshot(ctx, t, pool, table, columns)
	}
	if n, err := Migrate(ctx, pool); err != nil || n != len(expected)-31 {
		t.Fatalf("la 0032 no se aplicó sobre el esquema 31: %d %v", n, err)
	}
	if n, err := Migrate(ctx, pool); err != nil || n != 0 {
		t.Fatal("la 0032 no es repetible")
	}
	for table, columns := range tables {
		if after := stageA1Snapshot(ctx, t, pool, table, columns); after != before[table] {
			t.Fatalf("la 0032 cambió filas existentes de %s:\nantes   %s\ndespués %s", table, before[table], after)
		}
	}
	checkStageL2UsedUnlocks(ctx, t, pool)
}

// stageL2ExistingData agrega lo que guarda la licencia de la L1 en la base: la revisión aceptada y la última hora
// confiable, que quedó bajada por el desbloqueo de soporte de la L1 (su fuente se sigue leyendo).
const stageL2ExistingData = `
INSERT INTO app.license_revisions(license_id,license_revision,sha256)
    VALUES ('10000000-0000-4000-8000-0000000000c1',3,'` + "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" + `');
INSERT INTO app.license_trusted_time(trusted_time,source) VALUES ('2026-11-30T18:00:00Z','support_unlock');
`

// checkStageL2UsedUnlocks: la copia de los desbloqueos usados (D-4) nace vacía, con su llave por unlock_id (un mismo
// archivo no entra dos veces), todos sus datos obligatorios y un vencimiento posterior a la emisión.
func checkStageL2UsedUnlocks(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var rows int
	if err := pool.QueryRow(ctx, "SELECT count(*)::int FROM app.license_used_unlocks").Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("license_used_unlocks nace vacía: %d %v", rows, err)
	}
	const columns = "INSERT INTO app.license_used_unlocks(unlock_id,license_id,activation_id,issued_at,expires_at,accepted_at,previous_trusted_time) "
	valid := columns + `VALUES ('77777777-7777-4777-8777-000000000001','10000000-0000-4000-8000-0000000000c1',
        '30000000-0000-4000-8000-0000000000c1','2026-11-30T18:00:00Z','2026-12-01T18:00:00Z','2026-11-30T18:05:00Z',
        '2026-12-05T12:00:00Z')`
	if _, err := pool.Exec(ctx, valid); err != nil {
		t.Fatalf("un desbloqueo aceptado: %v", err)
	}
	if _, err := pool.Exec(ctx, columns+`VALUES ('77777777-7777-4777-8777-000000000002','10000000-0000-4000-8000-0000000000c1',
        '30000000-0000-4000-8000-0000000000c1','2026-11-30T18:00:00Z','2026-12-01T18:00:00Z','2026-11-30T18:05:00Z',NULL)`); err != nil {
		t.Fatalf("sin hora confiable anterior: %v", err)
	}
	for name, statement := range map[string]string{
		"el mismo unlock_id": valid,
		"sin licencia": columns + `VALUES ('77777777-7777-4777-8777-000000000003',NULL,'30000000-0000-4000-8000-0000000000c1',
            '2026-11-30T18:00:00Z','2026-12-01T18:00:00Z','2026-11-30T18:05:00Z',NULL)`,
		"sin aceptación": columns + `VALUES ('77777777-7777-4777-8777-000000000004','10000000-0000-4000-8000-0000000000c1',
            '30000000-0000-4000-8000-0000000000c1','2026-11-30T18:00:00Z','2026-12-01T18:00:00Z',NULL,NULL)`,
		"vence antes de emitirse": columns + `VALUES ('77777777-7777-4777-8777-000000000005','10000000-0000-4000-8000-0000000000c1',
            '30000000-0000-4000-8000-0000000000c1','2026-12-01T18:00:00Z','2026-11-30T18:00:00Z','2026-11-30T18:05:00Z',NULL)`,
	} {
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("license_used_unlocks acepta %s", name)
		}
	}
	var source string
	if err := pool.QueryRow(ctx, "SELECT source FROM app.license_trusted_time").Scan(&source); err != nil || source != "support_unlock" {
		t.Fatalf("la hora confiable y su fuente no cambian: %q %v", source, err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM app.license_used_unlocks; DELETE FROM app.license_trusted_time; DELETE FROM app.license_revisions"); err != nil {
		t.Fatal(err)
	}
}
