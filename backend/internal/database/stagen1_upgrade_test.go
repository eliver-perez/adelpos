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

// Etapa N1 (Fase B): actualización desde el esquema 32 con lo que dejó la 0.19.0 (los datos de la prueba de la K1.1, de
// la M1 y de la L2: cuentas abiertas, cobradas, canceladas y combinadas, unidades activas y canceladas, eventos,
// uniones y la licencia). La sección «Fase B» de la 0033 crea la tabla de salida vacía (sus disparadores no se disparan
// por nada de lo que ya existía), la fila única del estado con su semilla, la cola de lotes vacía y la historia de las
// cancelaciones vacía, con sus restricciones; ninguna fila de ninguna tabla existente cambia. Desde la 0033, un cambio
// en una tabla del contrato deja su renglón de salida. Es repetible y deja la base vacía. Cada fase que agregue su
// sección a la 0033 comprueba aquí lo suyo.
func TestStageN1Upgrade(t *testing.T) {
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
	if last := expected[len(expected)-1].Version; last < 33 || last != product.Read().SchemaVersion {
		t.Fatalf("la última migración (%d) no coincide con el esquema del producto (%d)", last, product.Read().SchemaVersion)
	}
	schema32 := fstest.MapFS{}
	for _, migration := range expected {
		if migration.Version <= 32 {
			schema32[migration.Name] = &fstest.MapFile{Data: []byte(migration.SQL)}
		}
	}
	if n, err := Apply(ctx, pool, schema32); err != nil || n != 32 {
		t.Fatalf("no se preparó el esquema 32: %d %v", n, err)
	}
	if _, err := pool.Exec(ctx, stageK11ExistingData+stageM1ExistingData+stageL2ExistingData); err != nil {
		t.Fatal(err)
	}
	tables := stageA1Tables(ctx, t, pool)
	before := map[string]string{}
	for table, columns := range tables {
		before[table] = stageA1Snapshot(ctx, t, pool, table, columns)
	}
	if n, err := Migrate(ctx, pool); err != nil || n != len(expected)-32 {
		t.Fatalf("la 0033 no se aplicó sobre el esquema 32: %d %v", n, err)
	}
	if n, err := Migrate(ctx, pool); err != nil || n != 0 {
		t.Fatal("la 0033 no es repetible")
	}
	for table, columns := range tables {
		if after := stageA1Snapshot(ctx, t, pool, table, columns); after != before[table] {
			t.Fatalf("la 0033 cambió filas existentes de %s:\nantes   %s\ndespués %s", table, before[table], after)
		}
	}
	for _, table := range []string{"cloud_outbox", "cloud_state", "cloud_batches", "cancellation_lines"} {
		if _, existed := tables[table]; existed {
			t.Fatalf("%s ya existía en el esquema 32", table)
		}
	}
	checkStageN1Outbox(ctx, t, pool)
	checkStageN1State(ctx, t, pool)
	checkStageN1Batches(ctx, t, pool)
	checkStageN1CancellationLines(ctx, t, pool)
	checkStageN1PhaseC(ctx, t, pool)
	checkStageN1PhaseE(ctx, t, pool)
	checkStageN1PhaseG(ctx, t, pool)
}

// checkStageN1Outbox: la tabla de salida nace vacía, con 97 disparadores en 42 tablas (el detalle contra
// record-types.json está en TestCloudOutboxTriggersMatchRecordTypes), y desde ahora un cambio en una tabla del contrato
// escribe su renglón con la transacción que lo hizo.
func checkStageN1Outbox(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var rows, triggers, triggerTables int
	if err := pool.QueryRow(ctx, "SELECT count(*)::int FROM app.cloud_outbox").Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("la tabla de salida nace vacía: %d %v", rows, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*)::int,count(DISTINCT t.tgrelid)::int FROM pg_trigger t
        JOIN pg_proc p ON p.oid=t.tgfoid WHERE NOT t.tgisinternal AND p.proname LIKE 'cloud\_outbox\_%'`).Scan(&triggers, &triggerTables); err != nil ||
		triggers != 97 || triggerTables != 42 {
		t.Fatalf("disparadores de la tabla de salida: %d en %d tablas %v", triggers, triggerTables, err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "UPDATE app.registers SET name='Caja principal N1' WHERE id='00000000-0000-4000-8000-000000000021'"); err != nil {
		t.Fatal(err)
	}
	var recordType, recordID string
	var deleted, sameTransaction bool
	if err := tx.QueryRow(ctx, `SELECT record_type,record_id,deleted,xid=pg_current_xact_id() FROM app.cloud_outbox`).Scan(
		&recordType, &recordID, &deleted, &sameTransaction); err != nil || recordType != "registers" ||
		recordID != "00000000-0000-4000-8000-000000000021" || deleted || !sameTransaction {
		t.Fatalf("renglón de salida de una caja existente: %s %s %v %v %v", recordType, recordID, deleted, sameTransaction, err)
	}
}

// checkStageN1State: una sola fila, con una semilla al azar, sin vincular, sin época ni instantánea, sin carga inicial
// y con las dos secuencias en 1.
func checkStageN1State(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var rows int
	var seed string
	var linked, epoch, snapshot, history bool
	var live, historySequence, sent int64
	if err := pool.QueryRow(ctx, `SELECT count(*) OVER ()::int,seed::text,link_id IS NOT NULL OR cloud_url IS NOT NULL,
            epoch IS NOT NULL,previous_snapshot IS NOT NULL,
            history_started_at IS NOT NULL OR history_completed_at IS NOT NULL OR history_table IS NOT NULL,
            history_sent_records,live_next_sequence,history_next_sequence
        FROM app.cloud_state`).Scan(&rows, &seed, &linked, &epoch, &snapshot, &history, &sent, &live, &historySequence); err != nil {
		t.Fatal(err)
	}
	if rows != 1 || len(seed) != 36 || linked || epoch || snapshot || history || sent != 0 || live != 1 || historySequence != 1 {
		t.Fatalf("estado inicial: filas %d semilla %q vinculada %v época %v instantánea %v carga %v %d secuencias %d %d",
			rows, seed, linked, epoch, snapshot, history, sent, live, historySequence)
	}
	for name, statement := range map[string]string{
		"una segunda fila":    "INSERT INTO app.cloud_state(singleton) VALUES (true)",
		"singleton falso":     "INSERT INTO app.cloud_state(singleton) VALUES (false)",
		"una época inválida":  "UPDATE app.cloud_state SET epoch='época con espacios'",
		"la secuencia 0":      "UPDATE app.cloud_state SET live_next_sequence=0",
		"sin semilla":         "UPDATE app.cloud_state SET seed=NULL",
		"enviados negativos":  "UPDATE app.cloud_state SET history_sent_records=-1",
		"la secuencia 0 de h": "UPDATE app.cloud_state SET history_next_sequence=0",
	} {
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("cloud_state acepta %s", name)
		}
	}
	// La instantánea se guarda como pg_snapshot y la época con la forma del contrato.
	if _, err := pool.Exec(ctx, `UPDATE app.cloud_state SET previous_snapshot=pg_current_snapshot(),
        epoch=md5(seed::text || ':1:2')::uuid::text`); err != nil {
		t.Fatalf("instantánea y época: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE app.cloud_state SET previous_snapshot=NULL,epoch=NULL"); err != nil {
		t.Fatal(err)
	}
}

// checkStageN1Batches: la cola nace vacía; un lote por flujo y secuencia, con su batch_id único, su época y su cuerpo
// exacto (bytes), y las posiciones de sus renglones de salida.
func checkStageN1Batches(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var rows int
	if err := pool.QueryRow(ctx, "SELECT count(*)::int FROM app.cloud_batches").Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("la cola nace vacía: %d %v", rows, err)
	}
	const columns = "INSERT INTO app.cloud_batches(stream,sequence,batch_id,epoch,body,outbox_positions) "
	valid := columns + `VALUES ('live',1,'88888888-8888-4888-8888-000000000001','e1','\x7b7d','{1,2,3}')`
	if _, err := pool.Exec(ctx, valid); err != nil {
		t.Fatalf("un lote válido: %v", err)
	}
	if _, err := pool.Exec(ctx, columns+`VALUES ('history',1,'88888888-8888-4888-8888-000000000002','e1','\x7b7d','{}')`); err != nil {
		t.Fatalf("la misma secuencia en el otro flujo: %v", err)
	}
	for name, statement := range map[string]string{
		"la misma secuencia del flujo": columns + `VALUES ('live',1,'88888888-8888-4888-8888-000000000003','e1','\x7b7d','{}')`,
		"el mismo batch_id":            columns + `VALUES ('live',2,'88888888-8888-4888-8888-000000000001','e1','\x7b7d','{}')`,
		"otro flujo":                   columns + `VALUES ('other',1,'88888888-8888-4888-8888-000000000004','e1','\x7b7d','{}')`,
		"la secuencia 0":               columns + `VALUES ('live',0,'88888888-8888-4888-8888-000000000005','e1','\x7b7d','{}')`,
		"una época inválida":           columns + `VALUES ('live',3,'88888888-8888-4888-8888-000000000006','a b','\x7b7d','{}')`,
		"sin cuerpo":                   columns + `VALUES ('live',4,'88888888-8888-4888-8888-000000000007','e1',NULL,'{}')`,
	} {
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("cloud_batches acepta %s", name)
		}
	}
	if _, err := pool.Exec(ctx, "DELETE FROM app.cloud_batches"); err != nil {
		t.Fatal(err)
	}
}

// checkStageN1CancellationLines: la historia nace vacía (las cancelaciones anteriores no tienen fila: su mesa sale de la
// receta del reporte) y exige el evento, la versión de la partida, la cuenta, al menos una unidad y no más que las que
// había, y nunca un nombre de mesa o de unión sin su id.
func checkStageN1CancellationLines(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var rows int
	if err := pool.QueryRow(ctx, "SELECT count(*)::int FROM app.cancellation_lines").Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("la historia de las cancelaciones nace vacía: %d %v", rows, err)
	}
	const columns = "INSERT INTO app.cancellation_lines(event_id,version_id,item_id,account_id,quantity_before,unit_ids," +
		"table_id,table_name,table_union_id,table_union_name) "
	// La unidad 332 (partida 283, versión 293) se canceló en la cuenta a3 con el evento ec3.
	valid := columns + `VALUES ('00000000-0000-4000-8000-000000000ec3','00000000-0000-4000-8000-000000000293',
        '00000000-0000-4000-8000-000000000283','00000000-0000-4000-8000-0000000000a3',2,'{00000000-0000-4000-8000-000000000332}',
        '00000000-0000-4000-8000-000000000072','Mesa 5','00000000-0000-4000-8000-000000000081','Mesa 5 + 6')`
	if _, err := pool.Exec(ctx, valid); err != nil {
		t.Fatalf("una fila válida: %v", err)
	}
	if _, err := pool.Exec(ctx, columns+`VALUES ('00000000-0000-4000-8000-000000000ec2','00000000-0000-4000-8000-000000000294',
        '00000000-0000-4000-8000-000000000284','00000000-0000-4000-8000-0000000000a4',1,'{00000000-0000-4000-8000-000000000341}',
        NULL,NULL,NULL,NULL)`); err != nil {
		t.Fatalf("una fila sin mesa: %v", err)
	}
	for name, statement := range map[string]string{
		"el mismo evento y versión": valid,
		"un evento que no existe":   strings.Replace(valid, "000000000ec3", "000000000ec9", 1),
		"una versión de otra partida": strings.Replace(valid, "'00000000-0000-4000-8000-000000000293'",
			"'00000000-0000-4000-8000-000000000294'", 1),
		"una cuenta que no existe": strings.Replace(valid, "0000000000a3", "0000000000a9", 1),
		"sin unidades":             strings.Replace(valid, "'{00000000-0000-4000-8000-000000000332}'", "'{}'", 1),
		"más unidades que antes": strings.Replace(valid, ",2,'{00000000-0000-4000-8000-000000000332}'",
			",1,'{00000000-0000-4000-8000-000000000332,00000000-0000-4000-8000-000000000331}'", 1),
		"quantity_before 0": strings.Replace(valid, ",2,'{", ",0,'{", 1),
		"un nombre de mesa sin mesa": strings.Replace(valid, "'00000000-0000-4000-8000-000000000072','Mesa 5'",
			"NULL,'Mesa 5'", 1),
		"un nombre de unión sin unión": strings.Replace(valid, "'00000000-0000-4000-8000-000000000081','Mesa 5 + 6'",
			"NULL,'Mesa 5 + 6'", 1),
	} {
		if _, err := pool.Exec(ctx, "DELETE FROM app.cancellation_lines WHERE event_id='00000000-0000-4000-8000-000000000ec3'"); err != nil {
			t.Fatal(err)
		}
		if name == "el mismo evento y versión" {
			if _, err := pool.Exec(ctx, valid); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("cancellation_lines acepta %s", name)
		}
	}
	// Cada unidad cancelada llega a su fila por su versión (que ya no cambia) y su id en unit_ids.
	if _, err := pool.Exec(ctx, "DELETE FROM app.cancellation_lines WHERE event_id='00000000-0000-4000-8000-000000000ec3'"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, valid); err != nil {
		t.Fatal(err)
	}
	var unit, event string
	if err := pool.QueryRow(ctx, `SELECT u.id::text,l.event_id::text FROM app.restaurant_item_units u
        JOIN app.cancellation_lines l ON l.version_id=u.version_id AND u.id=ANY(l.unit_ids)
        WHERE u.state='cancelled'`).Scan(&unit, &event); err != nil || unit != "00000000-0000-4000-8000-000000000332" ||
		event != "00000000-0000-4000-8000-000000000ec3" {
		t.Fatalf("la unidad cancelada y su fila: %s %s %v", unit, event, err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM app.cancellation_lines"); err != nil {
		t.Fatal(err)
	}
}

// checkStageN1PhaseE: la sección «Fase E» agrega a la fila del estado lo del trabajo de envío, vacío (sin sincronizar,
// sin error, sin pausa, sin paradas, sin aviso de hora y sin licencia entregada), con sus restricciones; y el permiso
// «Administrar Reportes en línea» (cloud.manage), con la descripción de Go, concedido solo al rol Administrador.
func checkStageN1PhaseE(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var empty bool
	if err := pool.QueryRow(ctx, `SELECT last_contact_at IS NULL AND last_error_code IS NULL
            AND last_error_message IS NULL AND last_error_at IS NULL AND paused_until IS NULL AND pause_reason IS NULL
            AND retry_attempts = 0 AND stopped_code IS NULL AND live_stopped_code IS NULL AND history_stopped_code IS NULL
            AND streams_stopped_epoch IS NULL
            AND cloud_status IS NULL AND NOT clock_warning AND quarantined_records = 0
            AND license_delivered_sha256 IS NULL AND license_rejected_sha256 IS NULL AND license_rejected_reason IS NULL
        FROM app.cloud_state`).Scan(&empty); err != nil || !empty {
		t.Fatalf("estado del trabajo de envío: %v %v", empty, err)
	}
	// Una sola «Última sincronización»: last_accepted_at de la sección «Fase C», que escribe el motor con el 200 de un
	// lote. La sección «Fase E» no agrega otra columna con lo mismo (N1-X-D1).
	var lastColumns string
	if err := pool.QueryRow(ctx, `SELECT string_agg(column_name::text, ',' ORDER BY column_name)
        FROM information_schema.columns WHERE table_schema='app' AND table_name='cloud_state'
            AND data_type='timestamp with time zone' AND column_name LIKE 'last\_%'`).Scan(&lastColumns); err != nil ||
		lastColumns != "last_accepted_at,last_checkpoint_at,last_contact_at,last_error_at" {
		t.Fatalf("las horas last_* de cloud_state: %q %v", lastColumns, err)
	}
	for name, statement := range map[string]string{
		"intentos negativos":           "UPDATE app.cloud_state SET retry_attempts=-1",
		"cuarentena negativa":          "UPDATE app.cloud_state SET quarantined_records=-1",
		"un objeto cloud que no es":    `UPDATE app.cloud_state SET cloud_status='[]'`,
		"un sha256 de licencia malo":   "UPDATE app.cloud_state SET license_delivered_sha256='ABC'",
		"un sha256 rechazado malo":     "UPDATE app.cloud_state SET license_rejected_sha256='abc'",
		"una pausa sin motivo":         "UPDATE app.cloud_state SET paused_until=now()",
		"un motivo sin pausa":          "UPDATE app.cloud_state SET pause_reason='unavailable'",
		"un error sin hora":            "UPDATE app.cloud_state SET last_error_code='unavailable'",
		"una hora de error sin código": "UPDATE app.cloud_state SET last_error_at=now()",
	} {
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("cloud_state acepta %s", name)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE app.cloud_state SET paused_until=now(),pause_reason='unavailable',retry_attempts=2,
            last_error_code='unavailable',last_error_message='ADEL POS Cloud no está disponible.',last_error_at=now(),
            cloud_status='{"active":true}',license_delivered_sha256=repeat('a',64)`); err != nil {
		t.Fatalf("un estado válido: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE app.cloud_state SET paused_until=NULL,pause_reason=NULL,retry_attempts=0,
            last_error_code=NULL,last_error_message=NULL,last_error_at=NULL,cloud_status=NULL,license_delivered_sha256=NULL`); err != nil {
		t.Fatal(err)
	}
	var description, holders string
	if err := pool.QueryRow(ctx, `SELECT p.description,
            coalesce((SELECT string_agg(r.code,',' ORDER BY r.code) FROM app.role_permissions rp JOIN app.roles r ON r.id=rp.role_id
                WHERE rp.permission_key='cloud.manage'),'')
        FROM app.permissions p WHERE p.key='cloud.manage'`).Scan(&description, &holders); err != nil ||
		description != "Administrar Reportes en línea" || holders != "administrator" {
		t.Fatalf("cloud.manage: %q %q %v", description, holders, err)
	}
}
