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

// Etapa N2 (Fase A, N2-D3): actualización desde el esquema 33 con lo que dejó la 0.20.0 (los datos de la prueba de la
// K1.1, de la M1 y de la L2, sus renglones de la tabla de salida, y una sucursal vinculada con su estado del envío, una
// pausa y un lote pendiente). La sección «Fase A» de la 0034 solo agrega a la fila de app.cloud_state el último corte de
// control comparado (con su época), vacío, con sus restricciones; ninguna fila de ninguna tabla existente cambia (tampoco la del
// estado). Es repetible y deja la base vacía.
func TestStageN2Upgrade(t *testing.T) {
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
	if last := expected[len(expected)-1].Version; last < 34 || last != product.Read().SchemaVersion {
		t.Fatalf("la última migración (%d) no coincide con el esquema del producto (%d)", last, product.Read().SchemaVersion)
	}
	schema33 := fstest.MapFS{}
	for _, migration := range expected {
		if migration.Version <= 33 {
			schema33[migration.Name] = &fstest.MapFile{Data: []byte(migration.SQL)}
		}
	}
	if n, err := Apply(ctx, pool, schema33); err != nil || n != 33 {
		t.Fatalf("no se preparó el esquema 33: %d %v", n, err)
	}
	if _, err := pool.Exec(ctx, stageK11ExistingData+stageM1ExistingData+stageL2ExistingData+stageN2ExistingCloud); err != nil {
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
	if n, err := Migrate(ctx, pool); err != nil || n != len(expected)-33 {
		t.Fatalf("la 0034 no se aplicó sobre el esquema 33: %d %v", n, err)
	}
	if n, err := Migrate(ctx, pool); err != nil || n != 0 {
		t.Fatal("la 0034 no es repetible")
	}
	for table, columns := range tables {
		if after := stageA1Snapshot(ctx, t, pool, table, columns); after != before[table] {
			t.Fatalf("la 0034 cambió filas existentes de %s:\nantes   %s\ndespués %s", table, before[table], after)
		}
	}
	checkStageN2PhaseA(ctx, t, pool, tables["cloud_state"])
}

// stageN2ExistingCloud es una sucursal vinculada en la 0.20.0: la vinculación y la época, la «Última sincronización»,
// una pausa con su error, el objeto cloud, la licencia entregada y un lote live pendiente.
const stageN2ExistingCloud = `
UPDATE app.cloud_state SET cloud_url='https://nube.example/api/v1', link_id='66666666-6666-4666-8666-000000000001',
    branch_name='Centro', account_name='Restaurante de prueba', linked_at='2026-12-07T18:00:00Z', epoch='epoca-0-20-0',
    epoch_started_at='2026-12-07T18:00:00Z', epoch_reason='link', history_started_at='2026-12-07T18:00:00Z',
    history_completed_at='2026-12-07T18:05:00Z', history_sent_records=12, live_next_sequence=4, history_next_sequence=3,
    last_checkpoint_at='2026-12-07T18:05:00Z', last_accepted_at='2026-12-07T18:06:00Z',
    last_contact_at='2026-12-07T18:06:00Z', last_error_code='unavailable',
    last_error_message='ADEL POS Cloud no está disponible.', last_error_at='2026-12-07T18:07:00Z',
    paused_until='2026-12-07T18:08:00Z', pause_reason='unavailable', retry_attempts=1,
    cloud_status='{"active":true,"reason":"active"}', quarantined_records=0,
    license_delivered_sha256=repeat('c',64);
INSERT INTO app.cloud_batches(stream,sequence,batch_id,epoch,body,outbox_positions,record_count)
    VALUES ('live',4,'88888888-8888-4888-8888-0000000000a4','epoca-0-20-0','\x7b7d','{}',1);
`

// checkStageN2PhaseA: la sección «Fase A» agrega a cloud_state exactamente las cuatro columnas del corte comparado
// (compared_checkpoint_id, _result, _at y _epoch), vacías en la fila que ya existía, que van juntas, con un resultado
// match o mismatch, un id UUID y una época con la forma del contrato. Desde la etapa N3 la prueba migra hasta la última
// (la 0035 agrega las columnas auto_check_*, que comprueba stagen3_upgrade_test.go): aquí solo cuentan las del corte.
func checkStageN2PhaseA(ctx context.Context, t *testing.T, pool *pgxpool.Pool, columnsBefore string) {
	t.Helper()
	var added string
	if err := pool.QueryRow(ctx, `SELECT string_agg(column_name::text || ':' || data_type, ',' ORDER BY column_name)
        FROM information_schema.columns WHERE table_schema='app' AND table_name='cloud_state'
            AND NOT (column_name = ANY(string_to_array($1, ','))) AND column_name LIKE 'compared\_checkpoint\_%'`,
		columnsBefore).Scan(&added); err != nil ||
		added != "compared_checkpoint_at:timestamp with time zone,compared_checkpoint_epoch:text,compared_checkpoint_id:uuid,"+
			"compared_checkpoint_result:text" {
		t.Fatalf("columnas nuevas de cloud_state: %q %v", added, err)
	}
	var empty bool
	if err := pool.QueryRow(ctx, `SELECT compared_checkpoint_id IS NULL AND compared_checkpoint_result IS NULL
            AND compared_checkpoint_at IS NULL AND compared_checkpoint_epoch IS NULL FROM app.cloud_state`).Scan(&empty); err != nil || !empty {
		t.Fatalf("el corte comparado nace vacío: %v %v", empty, err)
	}
	const id = "'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa'"
	const full = "UPDATE app.cloud_state SET compared_checkpoint_id=" + id +
		",compared_checkpoint_result='mismatch',compared_checkpoint_at=now(),compared_checkpoint_epoch='epoca-1'"
	for name, statement := range map[string]string{
		"un resultado desconocido":    strings.Replace(full, "'mismatch'", "'not_compared'", 1),
		"un resultado sin id ni hora": "UPDATE app.cloud_state SET compared_checkpoint_result='mismatch'",
		"un id sin resultado":         "UPDATE app.cloud_state SET compared_checkpoint_id=" + id,
		"una hora sin resultado":      "UPDATE app.cloud_state SET compared_checkpoint_at=now()",
		"una época sin resultado":     "UPDATE app.cloud_state SET compared_checkpoint_epoch='epoca-1'",
		"sin hora":                    strings.Replace(full, ",compared_checkpoint_at=now()", "", 1),
		"sin época":                   strings.Replace(full, ",compared_checkpoint_epoch='epoca-1'", "", 1),
		"un id que no es UUID":        strings.Replace(full, id, "'corte-1'", 1),
		"una época inválida":          strings.Replace(full, "'epoca-1'", "'época con espacios'", 1),
	} {
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("cloud_state acepta %s", name)
		}
	}
	for _, result := range []string{"mismatch", "match"} {
		if _, err := pool.Exec(ctx, strings.Replace(full, "'mismatch'", "$1", 1), result); err != nil {
			t.Fatalf("un corte %s: %v", result, err)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE app.cloud_state SET compared_checkpoint_id=NULL,compared_checkpoint_result=NULL,
        compared_checkpoint_at=NULL,compared_checkpoint_epoch=NULL`); err != nil {
		t.Fatal(err)
	}
}
