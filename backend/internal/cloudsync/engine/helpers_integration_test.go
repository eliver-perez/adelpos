//go:build integration

package engine

// Lo común de las pruebas de integración del motor: la base desechable, una instalación de prueba, los registros
// propios de prueba (la Fase D arma los de verdad), una nube simulada que aplica las reglas de versión del contrato
// (8.5 y 11.4) y compara los cortes (12.4), y la lectura de la base completa para comparar.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/database"
)

const (
	engineApplication = "adel-n1-motor"
	writerApplication = "adel-n1-escritor"
)

// testDSN es la base temporal (exige un nombre adel_pos_test_*).
func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("ADEL_TEST_DATABASE_URL")
	parsed, err := url.Parse(dsn)
	if err != nil || !strings.HasPrefix(parsed.Path, "/adel_pos_test_") {
		t.Fatal("Se requiere una base temporal exclusiva")
	}
	return dsn
}

// openPool abre un pool hacia dsn con su nombre de aplicación y un máximo de conexiones.
func openPool(t *testing.T, dsn, application string, connections int32) *pgxpool.Pool {
	t.Helper()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.MaxConns = connections
	config.ConnConfig.RuntimeParams["application_name"] = application
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// testDatabase deja la base vacía, la migra y devuelve el pool de los escritores.
func testDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := openPool(t, testDSN(t), writerApplication, 24)
	ctx := context.Background()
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

// fixture son los identificadores de la instalación de prueba.
type fixture struct {
	admin, device, register, shift, unit, warehouse string
}

// seed crea una instalación mínima: el establecimiento, los roles y usuarios (con la identidad reservada de soporte),
// una caja, una terminal, un turno abierto, una unidad, un almacén y un artículo de inventario.
func seed(t *testing.T, pool *pgxpool.Pool) fixture {
	t.Helper()
	ctx := context.Background()
	statements := []string{
		`INSERT INTO app.establishment(name, timezone) VALUES ('Fonda de prueba N1', 'America/Mexico_City')`,
		`INSERT INTO app.roles(code, name, reserved) VALUES ('administrator', 'Administrador', false),
            ('cashier', 'Cajero', false), ('support', 'Soporte reservado', true) ON CONFLICT DO NOTHING`,
		`INSERT INTO app.users(username, display_name, role_id, support)
            SELECT 'sa', 'Soporte', id, true FROM app.roles WHERE code = 'support' ON CONFLICT DO NOTHING`,
		`INSERT INTO app.users(username, display_name, password_hash, role_id)
            SELECT 'admin', 'Administrador', 'hash-de-prueba', id FROM app.roles WHERE code = 'administrator'`,
		`INSERT INTO app.registers(name) VALUES ('Caja N1')`,
		`INSERT INTO app.devices(name, secret_hash, register_id) SELECT 'Caja principal', 'hash-n1', id FROM app.registers`,
		`INSERT INTO app.inventory_units(code, name, dimension, factor) VALUES ('pieza_n1', 'Pieza N1', 'count', 1)`,
		`INSERT INTO app.inventory_warehouses(name) VALUES ('Almacén N1')`,
	}
	for _, statement := range statements {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	var f fixture
	if err := pool.QueryRow(ctx, `SELECT (SELECT id::text FROM app.users WHERE username = 'admin'),
            (SELECT id::text FROM app.devices LIMIT 1), (SELECT id::text FROM app.registers LIMIT 1),
            (SELECT id::text FROM app.inventory_units WHERE code = 'pieza_n1'),
            (SELECT id::text FROM app.inventory_warehouses WHERE name = 'Almacén N1')`).Scan(
		&f.admin, &f.device, &f.register, &f.unit, &f.warehouse); err != nil {
		t.Fatal(err)
	}
	f.shift = newUUID()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	operation := insertOperation(t, tx, f)
	if _, err := tx.Exec(ctx, `INSERT INTO app.cash_shifts(id, register_id, opening_float, opened_by, opened_device_id,
            operation_id) VALUES ($1, $2, 500, $3, $4, $5)`, f.shift, f.register, f.admin, f.device, operation); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return f
}

// insertOperation escribe una operación (la llave foránea de los movimientos de caja) y devuelve su id.
func insertOperation(t *testing.T, tx pgx.Tx, f fixture) string {
	t.Helper()
	id := newUUID()
	if _, err := tx.Exec(context.Background(), `INSERT INTO app.restaurant_operations(id, actor_id, device_id, route,
            fingerprint, response) VALUES ($1::uuid, $2, $3, 'prueba-n1', $1::text, '{}')`, id, f.admin, f.device); err != nil {
		t.Fatal(err)
	}
	return id
}

// Operaciones de los escritores sobre tablas del contrato. Cada una devuelve el error de la base (los escritores
// concurrentes pueden chocar; esa transacción se deshace como en la operación real).

func insertCategory(ctx context.Context, tx pgx.Tx, name string) (string, error) {
	var id string
	err := tx.QueryRow(ctx, "INSERT INTO app.catalog_categories(name, color) VALUES ($1, 'blue') RETURNING id::text",
		name).Scan(&id)
	return id, err
}

func insertDevice(ctx context.Context, tx pgx.Tx, name string) (string, error) {
	var id string
	err := tx.QueryRow(ctx, "INSERT INTO app.devices(name, secret_hash) VALUES ($1, $2) RETURNING id::text",
		name, "hash-"+newUUID()).Scan(&id)
	return id, err
}

func insertItem(ctx context.Context, tx pgx.Tx, f fixture, code string) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `WITH item AS (INSERT INTO app.inventory_items(code, name, base_unit_id) VALUES ($1, $1, $2)
            RETURNING id)
        INSERT INTO app.inventory_stock(item_id, warehouse_id, quantity) SELECT id, $3, 1 FROM item RETURNING item_id::text`,
		code, f.unit, f.warehouse).Scan(&id)
	return id, err
}

func insertCashOperation(ctx context.Context, tx pgx.Tx, f fixture, amount int) (string, error) {
	operation := newUUID()
	if _, err := tx.Exec(ctx, `INSERT INTO app.restaurant_operations(id, actor_id, device_id, route, fingerprint, response)
        VALUES ($1::uuid, $2, $3, 'prueba-n1', $1::text, '{}')`, operation, f.admin, f.device); err != nil {
		return "", err
	}
	id := newUUID()
	_, err := tx.Exec(ctx, `INSERT INTO app.cash_operations(id, shift_id, register_id, kind, currency, amount, direction,
            concept, subtype, actor_id, device_id, operation_id)
        VALUES ($1, $2, $3, 'income', 'MXN', $4, 'in', 'Ingreso de prueba', 'other_income', $5, $6, $7)`,
		id, f.shift, f.register, amount, f.admin, f.device, operation)
	return id, err
}

// fakeRecords son registros propios de prueba: leen la base en la transacción del envío como lo hará la Fase D, pero
// con un contenido mínimo. Los cortes cuentan los tipos pedidos y los que se agreguen en extra.
type fakeRecords struct {
	daily atomic.Bool
	mu    sync.Mutex
	// extra son tipos que todo corte cuenta además de los pedidos.
	extra []string
	// requested son los countTypes de cada corte armado, en orden.
	requested [][]string
	// legacy dice si LegacyCheckpoint arma su corte.
	legacy bool
	// check, si no es nil, se llama con la transacción de cada corte antes de armarlo (en la instantánea del armado).
	check func(ctx context.Context, tx pgx.Tx) error
}

func (f *fakeRecords) UnitCancellations(ctx context.Context, tx pgx.Tx, ids []string) ([]contract.Record, error) {
	rows, err := tx.Query(ctx, `SELECT id::text FROM app.restaurant_item_units WHERE id::text = ANY($1)
        AND state = 'cancelled' ORDER BY id`, ids)
	if err != nil {
		return nil, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	var records []contract.Record
	for _, id := range found {
		records = append(records, contract.Record{Type: contract.TypeUnitCancellation, ID: id, Version: 1,
			Data: json.RawMessage(`{"unit_id":"` + id + `"}`)})
	}
	return records, nil
}

func (f *fakeRecords) UnitCancellationPage(ctx context.Context, tx pgx.Tx, after string, limit int) ([]contract.Record, string, error) {
	rows, err := tx.Query(ctx, `SELECT id::text FROM app.restaurant_item_units WHERE state = 'cancelled'
        AND ($1 = '' OR id > $1::uuid) ORDER BY id LIMIT $2`, after, limit)
	if err != nil {
		return nil, "", err
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, "", err
	}
	var records []contract.Record
	last := ""
	for _, id := range found {
		records = append(records, contract.Record{Type: contract.TypeUnitCancellation, ID: id, Version: 1,
			Data: json.RawMessage(`{"unit_id":"` + id + `"}`)})
		last = id
	}
	return records, last, nil
}

func (f *fakeRecords) CountUnitCancellations(ctx context.Context, tx pgx.Tx) (int64, error) {
	var count int64
	err := tx.QueryRow(ctx, "SELECT count(*) FROM app.restaurant_item_units WHERE state = 'cancelled'").Scan(&count)
	return count, err
}

func (f *fakeRecords) OpenAccounts(ctx context.Context, tx pgx.Tx, takenAt time.Time) (contract.Record, string, error) {
	var hash string
	if err := tx.QueryRow(ctx, `SELECT md5(coalesce(string_agg(id::text || ':' || revision, ',' ORDER BY id), ''))
        FROM app.restaurant_accounts WHERE state = 'open'`).Scan(&hash); err != nil {
		return contract.Record{}, "", err
	}
	data := `{"taken_at":"` + contract.FormatInstant(takenAt) + `","accounts":[]}`
	return contract.Record{Type: contract.TypeOpenAccounts, ID: contract.OpenAccountsID, Data: json.RawMessage(data)}, hash, nil
}

// countType cuenta en la instantánea de tx los registros de un tipo, como los cuenta la nube.
func countType(ctx context.Context, tx pgx.Tx, name string) (int64, error) {
	var count int64
	var sql string
	switch name {
	case contract.TypeUnitCancellation:
		sql = "SELECT count(*) FROM app.restaurant_item_units WHERE state = 'cancelled'"
	case "users":
		sql = "SELECT count(*) FROM app.users WHERE NOT support"
	case "roles":
		sql = "SELECT count(*) FROM app.roles WHERE NOT reserved"
	default:
		sql = `SELECT count(*) FROM app."` + contract.LookupRecordType(name).Table + `"`
	}
	err := tx.QueryRow(ctx, sql).Scan(&count)
	return count, err
}

func (f *fakeRecords) checkpointRecord(ctx context.Context, tx pgx.Tx, takenAt time.Time, types []string) (contract.Record, error) {
	type table struct {
		Table string            `json:"table"`
		Rows  int64             `json:"rows"`
		Sums  map[string]string `json:"sums"`
	}
	var tables []table
	for _, name := range types {
		count, err := countType(ctx, tx, name)
		if err != nil {
			return contract.Record{}, err
		}
		tables = append(tables, table{Table: name, Rows: count, Sums: map[string]string{}})
	}
	data, err := json.Marshal(map[string]any{"taken_at": contract.FormatInstant(takenAt), "tables": tables})
	if err != nil {
		return contract.Record{}, err
	}
	return contract.Record{Type: contract.TypeLedgerCheckpoint, ID: newUUID(), Version: 1, Data: data}, nil
}

func (f *fakeRecords) Checkpoint(ctx context.Context, tx pgx.Tx, takenAt time.Time, countTypes []string) (contract.Record, error) {
	if f.check != nil {
		if err := f.check(ctx, tx); err != nil {
			return contract.Record{}, err
		}
	}
	f.mu.Lock()
	f.requested = append(f.requested, slices.Clone(countTypes))
	types := append([]string{"sales_recognitions", "payments", "payment_refunds", "cash_movements"}, f.extra...)
	f.mu.Unlock()
	for _, name := range countTypes {
		if !slices.Contains(types, name) {
			types = append(types, name)
		}
	}
	return f.checkpointRecord(ctx, tx, takenAt, types)
}

func (f *fakeRecords) LegacyCheckpoint(ctx context.Context, tx pgx.Tx, takenAt time.Time) (contract.Record, bool, error) {
	if !f.legacy {
		return contract.Record{}, false, nil
	}
	record, err := f.checkpointRecord(ctx, tx, takenAt, []string{"legacy_sales_recognitions", "legacy_payments"})
	return record, err == nil, err
}

func (f *fakeRecords) DailyCheckpointDue(context.Context, pgx.Tx, string, time.Time, time.Time) (bool, error) {
	return f.daily.Load(), nil
}

func (f *fakeRecords) StartupCheckpointDue(lastAt, now time.Time) bool {
	return lastAt.IsZero() || now.Sub(lastAt) > 24*time.Hour
}

func (f *fakeRecords) requestedTypes() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requested)
}

// newEngine crea un motor de prueba sobre su propio pool de dos conexiones (como el trabajo de envío).
func newEngine(t *testing.T, records Records) *Engine {
	t.Helper()
	pool := openPool(t, testDSN(t), engineApplication, 2)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if testing.Verbose() {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return New(pool, Options{AppVersion: "0.20.0-prueba", Logger: logger, Records: records})
}

// link vincula el motor con una vinculación de prueba.
func link(t *testing.T, e *Engine, legacyComplete []string) {
	t.Helper()
	if _, err := e.Link(context.Background(), "http://127.0.0.1:9/api/v1", LinkInfo{LinkID: newUUID(), BranchName: "Centro",
		AccountName: "Cuenta de prueba", LinkedAt: time.Now()}, legacyComplete, ""); err != nil {
		t.Fatal(err)
	}
}

// simKey identifica un registro en la nube simulada.
type simKey struct{ recordType, id string }

type simRecord struct {
	version int64
	deleted bool
	data    string
	epoch   string
}

// sentRecord es un registro recibido, con su lote.
type sentRecord struct {
	stream    string
	sequence  int64
	record    contract.Record
	positions []int64
}

// cloudSim es una nube simulada: aplica los lotes en orden con las reglas del contrato (8.4, 8.5 y 11.4), revisa cada
// registro como la nube (CheckRecord: sin cuarentena ni columnas descartadas) y compara cada corte con lo que tiene
// aplicado hasta su posición en el lote (12.3 y 12.4). Un lote repetido (el mismo batch_id con los mismos bytes: un 200
// perdido) no se aplica otra vez; con otros bytes, la prueba falla. Por live, la versión de un registro que cambia crece
// siempre y nunca se repite con otro contenido (8.5).
type cloudSim struct {
	t  *testing.T
	mu sync.Mutex
	// strict revisa también los registros que arma el punto de venta (con los registros propios de verdad).
	strict      bool
	epoch       string
	last        map[string]int64
	records     map[simKey]simRecord
	historyHits map[simKey]int
	complete    bool
	sent        []sentRecord
	checkpoints []checkpointResult
	batches     int
	applied     []appliedBatch
	// bodies son los cuerpos de los lotes aplicados por batch_id; duplicates, los repetidos que no se aplicaron.
	bodies     map[string]string
	duplicates int
	// liveLast es la última versión y el contenido de cada registro que llegó por live en la época.
	liveLast map[simKey]simRecord
}

// appliedBatch es un lote aplicado, con las posiciones de salida que guardaba la cola.
type appliedBatch struct {
	stream    string
	sequence  int64
	epoch     string
	positions []int64
	records   []contract.Record
}

// checkpointResult es la comparación de un corte.
type checkpointResult struct {
	stream   string
	tables   []string
	mismatch []string
	compared bool
}

func newCloudSim(t *testing.T) *cloudSim {
	return &cloudSim{t: t, last: map[string]int64{}, records: map[simKey]simRecord{}, historyHits: map[simKey]int{},
		bodies: map[string]string{}, liveLast: map[simKey]simRecord{}}
}

// apply aplica un lote aceptado.
func (s *cloudSim) apply(batch *Batch, positions []int64) {
	s.t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	parsed, problem := contract.ParseBatch(batch.Body)
	if problem != nil {
		s.t.Fatalf("lote inválido: %v", problem)
	}
	if parsed.BatchID != batch.BatchID || parsed.Sequence != batch.Sequence || parsed.Stream != batch.Stream ||
		parsed.DataEpoch != batch.Epoch || len(parsed.Records) != batch.RecordCount {
		s.t.Fatalf("el lote de la cola no coincide con su cuerpo: %+v", batch)
	}
	if body, seen := s.bodies[parsed.BatchID]; seen {
		if body != string(batch.Body) {
			s.t.Fatalf("el lote %s volvió con otros bytes", parsed.BatchID)
		}
		s.duplicates++
		return
	}
	s.bodies[parsed.BatchID] = string(batch.Body)
	if parsed.DataEpoch != s.epoch {
		s.epoch = parsed.DataEpoch
		s.last = map[string]int64{}
		s.historyHits = map[simKey]int{}
		s.liveLast = map[simKey]simRecord{}
		s.complete = false
	}
	if parsed.Sequence != s.last[parsed.Stream]+1 {
		s.t.Fatalf("secuencia %s %d después de %d", parsed.Stream, parsed.Sequence, s.last[parsed.Stream])
	}
	s.last[parsed.Stream] = parsed.Sequence
	s.batches++
	s.applied = append(s.applied, appliedBatch{stream: parsed.Stream, sequence: parsed.Sequence, epoch: parsed.DataEpoch,
		positions: positions, records: parsed.Records})
	for index := range parsed.Records {
		record := parsed.Records[index]
		key := simKey{record.Type, record.ID}
		s.sent = append(s.sent, sentRecord{stream: parsed.Stream, sequence: parsed.Sequence, record: record, positions: positions})
		if record.Type == contract.TypeLedgerCheckpoint {
			if s.strict {
				if checked := contract.CheckRecord(&record); checked.Problem != nil {
					s.t.Fatalf("el corte iría a cuarentena: %+v", checked.Problem)
				}
			}
			s.checkpoints = append(s.checkpoints, s.compare(parsed.Stream, record))
			continue
		}
		if rt := contract.LookupRecordType(record.Type); rt != nil && (rt.CopiesTable() || s.strict) {
			checked := contract.CheckRecord(&record)
			if checked.Problem != nil || len(checked.Dropped) > 0 {
				s.t.Fatalf("%s %s iría a cuarentena: %+v %v", record.Type, record.ID, checked.Problem, checked.Dropped)
			}
			if !rt.Mutable && (record.Version != 1 || record.Deleted) {
				s.t.Fatalf("%s %s solo se agrega: versión %d borrado %v", record.Type, record.ID, record.Version, record.Deleted)
			}
		}
		if parsed.Stream == contract.StreamHistory {
			s.historyHits[key]++
			if record.Version != 1 {
				s.t.Fatalf("la carga inicial manda %s %s con versión %d", record.Type, record.ID, record.Version)
			}
		} else if rt := contract.LookupRecordType(record.Type); rt != nil && rt.Mutable {
			if previous, found := s.liveLast[key]; found && record.Version <= previous.version {
				s.t.Fatalf("%s %s llegó por live con la versión %d después de la %d", record.Type, record.ID, record.Version,
					previous.version)
			}
			s.liveLast[key] = simRecord{version: record.Version, deleted: record.Deleted, data: string(record.Data)}
		}
		current, found := s.records[key]
		if !found || current.epoch != s.epoch || record.Version > current.version {
			s.records[key] = simRecord{version: record.Version, deleted: record.Deleted, data: string(record.Data), epoch: s.epoch}
		}
	}
	if parsed.History != nil && parsed.History.Complete {
		s.complete = true
	}
}

// compare compara un corte con lo aplicado hasta aquí (los registros vigentes de la época, sin borrar).
func (s *cloudSim) compare(stream string, record contract.Record) checkpointResult {
	var data struct {
		Tables []struct {
			Table string `json:"table"`
			Rows  int64  `json:"rows"`
		} `json:"tables"`
	}
	if err := json.Unmarshal(record.Data, &data); err != nil {
		s.t.Fatal(err)
	}
	result := checkpointResult{stream: stream, compared: s.complete && stream == contract.StreamLive}
	for _, table := range data.Tables {
		result.tables = append(result.tables, table.Table)
		var count int64
		for key, value := range s.records {
			if key.recordType == table.Table && value.epoch == s.epoch && !value.deleted {
				count++
			}
		}
		if count != table.Rows {
			result.mismatch = append(result.mismatch, fmt.Sprintf("%s: el punto de venta %d, la nube %d", table.Table,
				table.Rows, count))
		}
	}
	return result
}

// drain manda lo pendiente de los dos flujos a la nube simulada, en orden, y lo confirma. Devuelve cuántos lotes mandó.
func drain(t *testing.T, e *Engine, sim *cloudSim) int {
	t.Helper()
	ctx := context.Background()
	sent := 0
	for _, stream := range []string{contract.StreamLive, contract.StreamHistory} {
		for {
			batch, err := e.Pending(ctx, stream)
			if err != nil {
				t.Fatal(err)
			}
			if batch == nil {
				break
			}
			var positions []int64
			if err := e.pool.QueryRow(ctx, "SELECT outbox_positions FROM app.cloud_batches WHERE id = $1", batch.ID).Scan(
				&positions); err != nil {
				t.Fatal(err)
			}
			sim.apply(batch, positions)
			if err := e.Accepted(ctx, batch); err != nil {
				t.Fatal(err)
			}
			sent++
		}
	}
	return sent
}

// cycle es un ciclo del trabajo de envío: live primero, después un lote de la carga inicial.
func cycle(t *testing.T, e *Engine, sim *cloudSim, startup bool) int {
	t.Helper()
	ctx := context.Background()
	if _, err := e.CheckEpoch(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := e.BuildLive(ctx, "servidor-de-prueba", startup); err != nil {
		t.Fatal(err)
	}
	sent := drain(t, e, sim)
	if _, err := e.BuildHistory(ctx); err != nil {
		t.Fatal(err)
	}
	return sent + drain(t, e, sim)
}

// settle corre ciclos hasta que la carga terminó y ya no sale nada.
func settle(t *testing.T, e *Engine, sim *cloudSim) {
	t.Helper()
	for round := 0; ; round++ {
		if round > 100000 {
			t.Fatal("el envío no termina")
		}
		sent := cycle(t, e, sim, false)
		state, err := e.State(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if sent == 0 && state.History.Complete && !state.CheckpointAfterHistory {
			return
		}
	}
}

// databaseRecords lee, en una sola instantánea, todos los registros de los tipos que copian una tabla.
func databaseRecords(t *testing.T, pool *pgxpool.Pool) map[simKey]string {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	out := map[simKey]string{}
	for _, rt := range contract.TableRecordTypes() {
		var after contract.Cursor
		for {
			page, err := rt.ReadPage(ctx, tx, contract.OrderPrimaryKey, after, 1000)
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range page.Rows {
				out[simKey{rt.Name, row.ID}] = string(row.Data)
			}
			if page.Done {
				break
			}
			after = page.Next
		}
	}
	return out
}

// compareWithDatabase exige que lo que la nube simulada tiene vigente y sin borrar de los tipos que copian una tabla
// sea exactamente el contenido de la base: los mismos registros con el mismo contenido.
func compareWithDatabase(t *testing.T, pool *pgxpool.Pool, sim *cloudSim) {
	t.Helper()
	want := databaseRecords(t, pool)
	sim.mu.Lock()
	defer sim.mu.Unlock()
	lost, stale, extra := 0, 0, 0
	for key, data := range want {
		got, found := sim.records[key]
		switch {
		case !found || got.deleted || got.epoch != sim.epoch:
			lost++
			if lost <= 5 {
				t.Errorf("la nube no tiene %s %s", key.recordType, key.id)
			}
		case got.data != data:
			stale++
			if stale <= 5 {
				t.Errorf("la nube tiene otro contenido de %s %s:\nnube  %s\nbase  %s", key.recordType, key.id, got.data, data)
			}
		}
	}
	for key, got := range sim.records {
		rt := contract.LookupRecordType(key.recordType)
		if rt == nil || !rt.CopiesTable() || got.deleted || got.epoch != sim.epoch {
			continue
		}
		if _, found := want[key]; !found {
			extra++
			if extra <= 5 {
				t.Errorf("la nube tiene %s %s, que ya no está en la base", key.recordType, key.id)
			}
		}
	}
	if lost+stale+extra > 0 {
		t.Fatalf("perdidos %d, con otro contenido %d, de más %d (de %d registros en la base)", lost, stale, extra, len(want))
	}
}
