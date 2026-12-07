//go:build integration

package records_test

// open_accounts, ledger_checkpoint y la hora del corte diario contra PostgreSQL con la API real (etapa N1, Fase D):
//   - la foto de las cuentas abiertas coincide con «En curso» (totales, lugar, «Reabiertas» y «Pagadas sin entregar») y
//     con lo que ve el cajero (payments/accounts/{id}); su huella cambia solo si cambia algo de la foto;
//   - el corte cuadra con conteos y sumas hechos a mano, cuenta lo que viaja (sin la identidad de soporte, igual que
//     el serializador del contrato) y se arma en la instantánea de su transacción;
//   - el corte del historial anterior cuenta solo el lote vigente;
//   - el corte diario lee la hora de inicio del día y la zona del restaurante.

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
	"local/ad-el-pos/server/internal/catalog"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/records"
)

// openAccount es un elemento de open_accounts.accounts.
type openAccount struct {
	AccountID        string  `json:"account_id"`
	Folio            int64   `json:"folio"`
	Mode             string  `json:"mode"`
	Origin           string  `json:"origin"`
	Name             string  `json:"name"`
	CustomerName     string  `json:"customer_name"`
	Phone            string  `json:"phone"`
	TableID          *string `json:"table_id"`
	TableName        *string `json:"table_name"`
	TableUnionID     *string `json:"table_union_id"`
	TableUnionName   *string `json:"table_union_name"`
	AreaID           *string `json:"area_id"`
	AreaName         *string `json:"area_name"`
	AssignedUserID   string  `json:"assigned_user_id"`
	OpenedAt         string  `json:"opened_at"`
	Reopened         bool    `json:"reopened"`
	PaidNotDelivered bool    `json:"paid_not_delivered"`
	Units            int     `json:"units"`
	Total            string  `json:"total"`
	Paid             string  `json:"paid"`
	Balance          string  `json:"balance"`
}

type openAccountsData struct {
	TakenAt  string        `json:"taken_at"`
	Accounts []openAccount `json:"accounts"`
}

// photo arma open_accounts en su propia transacción y lo revisa como la nube.
func (fixture *recordsFixture) photo(t *testing.T, takenAt time.Time) (contract.Record, openAccountsData, string) {
	t.Helper()
	var record contract.Record
	var fingerprint string
	fixture.readOnly(t, func(tx pgx.Tx) {
		var err error
		record, fingerprint, err = records.OpenAccounts(fixture.ctx, tx, takenAt)
		if err != nil {
			t.Fatal(err)
		}
	})
	if record.Type != contract.TypeOpenAccounts || record.ID != contract.OpenAccountsID || record.Version != 0 || record.Deleted {
		t.Fatalf("open_accounts mal formado: %+v", record)
	}
	if len(fingerprint) != 64 {
		t.Fatalf("huella inválida: %q", fingerprint)
	}
	checked := record
	checked.Version = 1
	expectValid(t, checked)
	var data openAccountsData
	if err := json.Unmarshal(record.Data, &data); err != nil {
		t.Fatal(err)
	}
	if data.TakenAt != contract.FormatInstant(takenAt) {
		t.Fatalf("taken_at %s, se esperaba %s", data.TakenAt, contract.FormatInstant(takenAt))
	}
	return record, data, fingerprint
}

func TestStageN1OpenAccountsAndCheckpoint(t *testing.T) {
	fixture := newRecordsFixture(t)
	start := time.Date(2026, 12, 7, 20, 0, 0, 123456000, time.UTC)

	// Sin cuentas abiertas, «accounts» va vacía (no null).
	empty, emptyData, _ := fixture.photo(t, start)
	if emptyData.Accounts == nil || len(emptyData.Accounts) != 0 || !strings.Contains(string(empty.Data), `"accounts":[]`) {
		t.Fatalf("sin cuentas abiertas: %s", empty.Data)
	}

	// Abonada: dos hamburguesas (240) en la Mesa 1 con 100 pagados.
	paidPart := fixture.account(t, "Abonada N1", "Mesa 1", nil, line(fixture.burger, 2))
	fixture.pay(t, paidPart.Account.ID, "partial", "100")
	// En una unión: dos refrescos en la Mesa 3, unida con la 4.
	joined := fixture.account(t, "Unida N1", "Mesa 3", nil, line(fixture.soda, 2))
	union := fixture.join(t, "Mesa 3", "Mesa 4")
	// Para llevar, pagada completa y sin entregar: sigue abierta.
	undelivered := fixture.account(t, "Para llevar pagada N1", "", map[string]any{"customer_name": "Cliente N1",
		"phone": "8181818181"}, line(fixture.burger, 1))
	fixture.pay(t, undelivered.Account.ID, "total", "")
	// Reabierta: se cobra completa (se cierra y se reconoce la venta) y una devolución la deja con saldo.
	reopened := fixture.account(t, "Reabierta N1", "Mesa 5", nil, line(fixture.burger, 1))
	payment := fixture.pay(t, reopened.Account.ID, "total", "")
	fixture.refund(t, reopened.Account.ID, payment, "20")
	// Cerrada: no aparece en la foto.
	closed := fixture.account(t, "Cerrada N1", "Mesa 6", nil, line(fixture.soda, 1))
	fixture.pay(t, closed.Account.ID, "total", "")
	// Para llevar sin cobro, con variante.
	pending := fixture.account(t, "Para llevar N1", "", nil, fixture.doubleBurgers(2))

	for _, check := range []struct {
		accountID string
		state     string
	}{{undelivered.Account.ID, "open"}, {reopened.Account.ID, "open"}, {closed.Account.ID, "closed"}} {
		if state := fixture.scalar(t, "SELECT state FROM app.restaurant_accounts WHERE id=$1", check.accountID); state != check.state {
			t.Fatalf("la cuenta de prueba %s quedó %s, se esperaba %s", check.accountID, state, check.state)
		}
	}

	first, data, fingerprint := fixture.photo(t, start)
	t.Run("la foto coincide con «En curso» y con lo que ve el cajero", func(t *testing.T) {
		folios := []int64{}
		byFolio := map[string]openAccount{}
		for _, account := range data.Accounts {
			folios = append(folios, account.Folio)
			byFolio[fmt.Sprint(account.Folio)] = account
		}
		want := []int64{paidPart.Account.Folio, joined.Account.Folio, undelivered.Account.Folio, reopened.Account.Folio,
			pending.Account.Folio}
		if !slices.Equal(folios, want) {
			t.Fatalf("cuentas de la foto %v, se esperaban %v (por apertura)", folios, want)
		}
		rows := fixture.reportRows(t, "sales.in_progress", "")
		if len(rows) != len(data.Accounts) {
			t.Fatalf("«En curso» tiene %d cuentas y la foto %d", len(rows), len(data.Accounts))
		}
		money := func(value any) string {
			return decimal.RequireFromString(text(value)).StringFixed(2)
		}
		for _, row := range rows {
			account, found := byFolio[text(row["folio"])]
			if !found {
				t.Fatalf("la cuenta %v de «En curso» no está en la foto", row["folio"])
			}
			place := account.Origin
			if account.Mode == "dine_in" {
				place = "Sin mesa"
				if account.TableName != nil {
					place = *account.TableName
				}
			}
			if account.TableUnionName != nil {
				place = *account.TableUnionName
			}
			openedAt, err := time.Parse(time.RFC3339Nano, text(row["opened_at"]))
			if err != nil {
				t.Fatal(err)
			}
			pairs := map[string][2]string{
				"cuenta":   {account.Name, text(row["account"])},
				"lugar":    {place, text(row["place"])},
				"unidades": {fmt.Sprint(account.Units), text(row["units"])},
				"total":    {account.Total, money(row["total"])},
				"pagado":   {account.Paid, money(row["paid"])},
				"saldo":    {account.Balance, money(row["balance"])},
				"apertura": {account.OpenedAt[:19], openedAt.UTC().Format("2006-01-02T15:04:05")},
			}
			finance := fixture.finance(t, account.AccountID)
			pairs["total del cajero"] = [2]string{account.Total, finance.Total}
			pairs["pagado del cajero"] = [2]string{account.Paid, finance.Paid}
			pairs["saldo del cajero"] = [2]string{account.Balance, finance.Balance}
			for field, pair := range pairs {
				if pair[0] != pair[1] {
					t.Errorf("folio %d: %s = %q en la foto y %q en AD-EL POS", account.Folio, field, pair[0], pair[1])
				}
			}
		}
		for state, flag := range map[string]func(openAccount) bool{
			"reopened":         func(account openAccount) bool { return account.Reopened },
			"paid_undelivered": func(account openAccount) bool { return account.PaidNotDelivered },
		} {
			expected, got := []string{}, []string{}
			for _, account := range data.Accounts {
				if flag(account) {
					expected = append(expected, fmt.Sprint(account.Folio))
				}
			}
			for _, row := range fixture.reportRows(t, "sales.in_progress", "state="+state) {
				got = append(got, text(row["folio"]))
			}
			sort.Strings(expected)
			sort.Strings(got)
			if !slices.Equal(expected, got) || len(got) != 1 {
				t.Errorf("filtro %s: la foto dice %v y «En curso» %v", state, expected, got)
			}
		}
		if !byFolio[fmt.Sprint(reopened.Account.Folio)].Reopened ||
			!byFolio[fmt.Sprint(undelivered.Account.Folio)].PaidNotDelivered {
			t.Error("la reabierta y la pagada sin entregar debían marcarse")
		}
		adminID := fixture.scalar(t, "SELECT id::text FROM app.users WHERE username='admin'")
		unionAccount := byFolio[fmt.Sprint(joined.Account.Folio)]
		takeaway := byFolio[fmt.Sprint(undelivered.Account.Folio)]
		checks := map[string][2]string{
			"mesa de la unión":      {show(unionAccount.TableID), fixture.tables["Mesa 3"].ID},
			"nombre de la mesa":     {show(unionAccount.TableName), "Mesa 3"},
			"id de la unión":        {show(unionAccount.TableUnionID), union.ID},
			"nombre de la unión":    {show(unionAccount.TableUnionName), "Mesa 3 + 4"},
			"área":                  {show(unionAccount.AreaID) + " " + show(unionAccount.AreaName), fixture.area.ID + " Salón N1"},
			"mesero":                {unionAccount.AssignedUserID, adminID},
			"para llevar sin mesa":  {show(takeaway.TableID) + show(takeaway.AreaID) + show(takeaway.TableUnionID), "NULLNULLNULL"},
			"cliente":               {takeaway.CustomerName + " " + takeaway.Phone, "Cliente N1 8181818181"},
			"modo y origen":         {takeaway.Mode + " " + takeaway.Origin, "takeaway Ventanilla"},
			"saldo de la pagada":    {takeaway.Balance, "0.00"},
			"mesa sin unión":        {show(byFolio[fmt.Sprint(paidPart.Account.Folio)].TableUnionID), "NULL"},
			"cliente vacío en mesa": {byFolio[fmt.Sprint(paidPart.Account.Folio)].CustomerName, ""},
		}
		for field, pair := range checks {
			if pair[0] != pair[1] {
				t.Errorf("%s: %q, se esperaba %q", field, pair[0], pair[1])
			}
		}
	})

	t.Run("la huella cambia solo si cambia la foto", func(t *testing.T) {
		later, _, same := fixture.photo(t, start.Add(time.Hour))
		if same != fingerprint || string(later.Data) == string(first.Data) {
			t.Fatal("otra hora de la foto no cambia la huella, pero sí «taken_at»")
		}
		// Un cambio fuera de las cuentas abiertas (un producto nuevo, una cuenta cerrada que se consulta) no la cambia.
		fixture.call(t, fixture.admin, "POST", "catalog/products", catalog.Product{
			Metadata: catalog.Metadata{Name: "Agua N1", Active: true}, CategoryID: fixture.drinks.ID, Code: "AGUA-N1",
			Kind: "product", BasePrice: "20",
		}, 200)
		fixture.finance(t, closed.Account.ID)
		if _, _, again := fixture.photo(t, start); again != fingerprint {
			t.Fatal("la huella cambió sin que cambiara ninguna cuenta abierta")
		}
		// Un abono cambia lo pagado; cobrar el resto saca la cuenta de la foto.
		fixture.pay(t, paidPart.Account.ID, "partial", "10")
		_, paidData, afterPayment := fixture.photo(t, start)
		if afterPayment == fingerprint || paidData.Accounts[0].Paid != "110.00" || paidData.Accounts[0].Balance != "130.00" {
			t.Fatalf("un abono debía cambiar la huella y lo pagado: %+v", paidData.Accounts[0])
		}
		fixture.pay(t, paidPart.Account.ID, "total", "")
		_, closedData, afterClose := fixture.photo(t, start)
		if afterClose == afterPayment || len(closedData.Accounts) != len(data.Accounts)-1 {
			t.Fatal("al cerrarse una cuenta la foto debía cambiar")
		}
	})

	// Una unidad cancelada para el conteo de unit_cancellation.
	sodas := activeLine(t, fixture.refresh(t, joined.Account.ID), fixture.soda.ID)
	fixture.cancelUnits(t, joined.Account.ID, sodas.VersionID, 1, "Refresco de más N1")

	countTypes := []string{"users", "roles", "restaurant_accounts", "unit_cancellation", "payments",
		"legacy_sales_recognitions", "users", "legacy_import_batches"}
	t.Run("el corte cuadra con conteos y sumas hechos a mano", func(t *testing.T) {
		takenAt := start.Add(2 * time.Hour)
		var record contract.Record
		fixture.readOnly(t, func(tx pgx.Tx) {
			var err error
			record, err = records.Checkpoint(fixture.ctx, tx, takenAt, countTypes)
			if err != nil {
				t.Fatal(err)
			}
			for _, wrong := range [][]string{{"open_accounts"}, {"ledger_checkpoint"}, {"no_existe"}} {
				if _, err := records.Checkpoint(fixture.ctx, tx, takenAt, wrong); err == nil {
					t.Fatalf("contar %v debía ser un error", wrong)
				}
			}
		})
		tables := decodeCheckpoint(t, record, takenAt)
		names := []string{}
		for _, table := range tables {
			names = append(names, table.Table)
		}
		wantNames := []string{"sales_recognitions", "payments", "payment_refunds", "cash_movements", "users", "roles",
			"restaurant_accounts", "unit_cancellation", "legacy_sales_recognitions", "legacy_import_batches"}
		if !slices.Equal(names, wantNames) {
			t.Fatalf("tablas del corte %v, se esperaban %v", names, wantNames)
		}
		byName := map[string]checkpointEntry{}
		for _, table := range tables {
			byName[table.Table] = table
		}
		expectMoney(t, fixture, byName["sales_recognitions"], "sales_recognitions", []string{"net", "tax"})
		expectMoney(t, fixture, byName["payments"], "payments", []string{"amount", "tip"})
		expectMoney(t, fixture, byName["payment_refunds"], "payment_refunds", []string{"amount"})
		expectMoney(t, fixture, byName["cash_movements"], "cash_movements", []string{"net_amount"})
		var maxSequence int64
		if err := fixture.pool.QueryRow(fixture.ctx, "SELECT max(sequence) FROM app.sales_recognitions").Scan(&maxSequence); err != nil {
			t.Fatal(err)
		}
		if entry := byName["sales_recognitions"]; entry.MaxSequence == nil || *entry.MaxSequence != maxSequence || maxSequence == 0 {
			t.Fatalf("max_sequence %v, se esperaba %d", entry.MaxSequence, maxSequence)
		}
		for _, name := range []string{"payments", "payment_refunds", "cash_movements"} {
			if byName[name].MaxSequence != nil || byName[name].BatchID != nil || byName[name].Rows == 0 {
				t.Fatalf("%s: %+v", name, byName[name])
			}
		}
		// El conteo de comprobación: lo que viaja según el serializador del contrato (users y roles sin la identidad
		// de soporte), sin sumas.
		for _, name := range []string{"users", "roles", "restaurant_accounts"} {
			traveling := travelingRows(t, fixture, name)
			entry := byName[name]
			if entry.Rows != traveling || len(entry.Sums) != 0 || entry.MaxSequence != nil || entry.BatchID != nil {
				t.Fatalf("%s: el corte cuenta %d y viajan %d (%+v)", name, entry.Rows, traveling, entry)
			}
		}
		allUsers := fixture.scalar(t, "SELECT count(*)::text FROM app.users")
		if fmt.Sprint(byName["users"].Rows+1) != allUsers || fixture.scalar(t, "SELECT count(*)::text FROM app.users WHERE support") != "1" {
			t.Fatalf("el corte debía contar todos los usuarios salvo el de soporte: %d de %s", byName["users"].Rows, allUsers)
		}
		if byName["unit_cancellation"].Rows != 1 || byName["legacy_sales_recognitions"].Rows != 0 ||
			byName["legacy_import_batches"].Rows != 0 {
			t.Fatalf("conteos: %+v", byName)
		}
	})

	t.Run("el corte es de la instantánea de su transacción", func(t *testing.T) {
		tx, err := fixture.pool.BeginTx(fixture.ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(context.Background())
		before, err := records.Checkpoint(fixture.ctx, tx, start, nil)
		if err != nil {
			t.Fatal(err)
		}
		cancelledBefore, err := records.CountUnitCancellations(fixture.ctx, tx)
		if err != nil {
			t.Fatal(err)
		}
		// Otra terminal cobra y cancela mientras tanto.
		fixture.pay(t, pending.Account.ID, "partial", "50")
		fixture.cancelUnits(t, joined.Account.ID, sodas.VersionID, 1, "Otro refresco de más N1")
		same, err := records.Checkpoint(fixture.ctx, tx, start, nil)
		if err != nil {
			t.Fatal(err)
		}
		cancelledSame, err := records.CountUnitCancellations(fixture.ctx, tx)
		if err != nil {
			t.Fatal(err)
		}
		newest := fixture.cancelledUnits(t, joined.Account.ID)
		invisible, err := records.UnitCancellations(fixture.ctx, tx, newest)
		if err != nil {
			t.Fatal(err)
		}
		if err := tx.Rollback(fixture.ctx); err != nil {
			t.Fatal(err)
		}
		beforeTables, sameTables := decodeCheckpoint(t, before, start), decodeCheckpoint(t, same, start)
		if !slices.EqualFunc(beforeTables, sameTables, equalEntries) || cancelledSame != cancelledBefore || len(invisible) != 1 {
			t.Fatalf("dentro de la misma transacción el corte y los registros no debían ver lo nuevo: %v %v, %d %d, %d",
				beforeTables, sameTables, cancelledBefore, cancelledSame, len(invisible))
		}
		var after contract.Record
		fixture.readOnly(t, func(tx pgx.Tx) {
			after, err = records.Checkpoint(fixture.ctx, tx, start, nil)
			if err != nil {
				t.Fatal(err)
			}
		})
		if decodeCheckpoint(t, after, start)[1].Rows != beforeTables[1].Rows+1 || before.ID == same.ID {
			t.Fatal("una transacción nueva ve el pago nuevo, y cada corte tiene su propio id")
		}
	})

	t.Run("el corte del historial anterior cuenta solo el lote vigente", func(t *testing.T) {
		fixture.readOnly(t, func(tx pgx.Tx) {
			if _, ok, err := records.LegacyCheckpoint(fixture.ctx, tx, start); err != nil || ok {
				t.Fatalf("sin historial no hay corte: %v %v", ok, err)
			}
		})
		replaced := fixture.legacyBatch(t, "", []string{"100.0000", "50.5000"}, []string{"150.5000"})
		current := fixture.legacyBatch(t, replaced, []string{"10.1234", "20.0001", "30.0000"}, []string{"40.0000", "20.1235"})
		var record contract.Record
		var counts contract.Record
		fixture.readOnly(t, func(tx pgx.Tx) {
			var ok bool
			var err error
			record, ok, err = records.LegacyCheckpoint(fixture.ctx, tx, start)
			if err != nil || !ok {
				t.Fatalf("con historial hay corte: %v %v", ok, err)
			}
			counts, err = records.Checkpoint(fixture.ctx, tx, start, countTypes)
			if err != nil {
				t.Fatal(err)
			}
		})
		tables := decodeCheckpoint(t, record, start)
		if len(tables) != 2 || tables[0].Table != "legacy_sales_recognitions" || tables[1].Table != "legacy_payments" {
			t.Fatalf("tablas del corte del historial: %+v", tables)
		}
		for _, table := range tables {
			if table.BatchID == nil || *table.BatchID != current || table.MaxSequence != nil {
				t.Fatalf("%s: el corte debía limitarse al lote vigente %s: %+v", table.Table, current, table)
			}
		}
		expectLegacy := func(entry checkpointEntry, rows int64, sums map[string]string) {
			t.Helper()
			if entry.Rows != rows || len(entry.Sums) != len(sums) {
				t.Fatalf("%s: %+v, se esperaban %d renglones y %v", entry.Table, entry, rows, sums)
			}
			for column, want := range sums {
				if !decimal.RequireFromString(entry.Sums[column]).Equal(decimal.RequireFromString(want)) {
					t.Fatalf("%s.%s suma %s, se esperaba %s", entry.Table, column, entry.Sums[column], want)
				}
			}
		}
		// Hecho a mano: net 10.1234 + 20.0001 + 30.0000; tax es el 16 % incluido de cada uno, redondeado a 4 decimales.
		expectLegacy(tables[0], 3, map[string]string{"net": "60.1235", "tax": fixture.scalar(t,
			"SELECT sum(tax)::text FROM app.legacy_sales_recognitions WHERE batch_id=$1", current)})
		expectLegacy(tables[1], 2, map[string]string{"amount": "60.1235"})
		byName := map[string]checkpointEntry{}
		for _, table := range decodeCheckpoint(t, counts, start) {
			byName[table.Table] = table
		}
		if byName["legacy_sales_recognitions"].Rows != 3 || byName["legacy_import_batches"].Rows != 2 {
			t.Fatalf("el conteo del historial es el del lote vigente (y los dos lotes): %+v", byName)
		}
	})

	t.Run("el corte diario con la hora y la zona del restaurante", func(t *testing.T) {
		const server = "3e6ee9fa-e996-47f9-8059-5e9ccf483e54" // 107 minutos de retraso.
		due := func(last, now time.Time) bool {
			t.Helper()
			var result bool
			fixture.readOnly(t, func(tx pgx.Tx) {
				var err error
				result, err = records.DailyCheckpointDue(fixture.ctx, tx, server, last, now)
				if err != nil {
					t.Fatal(err)
				}
			})
			return result
		}
		at := func(zone string, hour, minute int) time.Time {
			location, err := time.LoadLocation(zone)
			if err != nil {
				t.Fatal(err)
			}
			return time.Date(2026, 12, 7, hour, minute, 0, 0, location)
		}
		// Por omisión, inicio a las 05:00 en la zona del restaurante (America/Monterrey): el corte sale a las 06:47.
		yesterday := at("America/Monterrey", 7, 0).AddDate(0, 0, -1)
		if due(yesterday, at("America/Monterrey", 6, 46)) || !due(yesterday, at("America/Monterrey", 6, 47)) {
			t.Fatal("con inicio a las 05:00 el corte sale a las 06:47 de Monterrey")
		}
		fixture.exec(t, "UPDATE app.inventory_settings SET operating_day_cutoff='06:30'")
		fixture.exec(t, "UPDATE app.establishment SET timezone='America/Tijuana'")
		yesterday = at("America/Tijuana", 8, 20).AddDate(0, 0, -1)
		if due(yesterday, at("America/Tijuana", 8, 16)) || !due(yesterday, at("America/Tijuana", 8, 17)) {
			t.Fatal("con inicio a las 06:30 en Tijuana el corte sale a las 08:17 de Tijuana")
		}
		if !due(time.Time{}, at("America/Tijuana", 0, 0)) {
			t.Fatal("sin ningún corte, el diario toca")
		}
	})
}

// checkpointEntry es un elemento de ledger_checkpoint.tables.
type checkpointEntry struct {
	Table       string            `json:"table"`
	Rows        int64             `json:"rows"`
	Sums        map[string]string `json:"sums"`
	MaxSequence *int64            `json:"max_sequence"`
	BatchID     *string           `json:"batch_id"`
}

func equalEntries(first, second checkpointEntry) bool {
	if first.Table != second.Table || first.Rows != second.Rows || len(first.Sums) != len(second.Sums) {
		return false
	}
	for column, sum := range first.Sums {
		if second.Sums[column] != sum {
			return false
		}
	}
	return optional(first.MaxSequence) == optional(second.MaxSequence) && show(first.BatchID) == show(second.BatchID)
}

func optional(value *int64) string {
	if value == nil {
		return "NULL"
	}
	return fmt.Sprint(*value)
}

// decodeCheckpoint revisa un corte como la nube y devuelve sus tablas.
func decodeCheckpoint(t *testing.T, record contract.Record, takenAt time.Time) []checkpointEntry {
	t.Helper()
	expectValid(t, record)
	if record.Type != contract.TypeLedgerCheckpoint || record.Version != 1 || !contract.IsUUIDv4(record.ID) {
		t.Fatalf("corte mal formado: %+v", record)
	}
	var data struct {
		TakenAt string            `json:"taken_at"`
		Tables  []checkpointEntry `json:"tables"`
	}
	if err := json.Unmarshal(record.Data, &data); err != nil {
		t.Fatal(err)
	}
	if data.TakenAt != contract.FormatInstant(takenAt) {
		t.Fatalf("taken_at %s", data.TakenAt)
	}
	return data.Tables
}

// expectMoney compara una tabla del corte con el conteo y las sumas hechas en Go con los importes de cada renglón.
func expectMoney(t *testing.T, fixture *recordsFixture, entry checkpointEntry, table string, columns []string) {
	t.Helper()
	if len(entry.Sums) != len(columns) {
		t.Fatalf("%s: sumas %v, se esperaban las de %v", table, entry.Sums, columns)
	}
	for _, column := range columns {
		rows, err := fixture.pool.Query(fixture.ctx, `SELECT "`+column+`"::text FROM app."`+table+`"`)
		if err != nil {
			t.Fatal(err)
		}
		count, sum := int64(0), decimal.Zero
		for rows.Next() {
			var value string
			if err := rows.Scan(&value); err != nil {
				t.Fatal(err)
			}
			count++
			sum = sum.Add(decimal.RequireFromString(value))
		}
		rows.Close()
		if count != entry.Rows || count == 0 {
			t.Fatalf("%s: el corte cuenta %d renglones y hay %d", table, entry.Rows, count)
		}
		got, err := decimal.NewFromString(entry.Sums[column])
		if err != nil || !got.Equal(sum) || !contract.ValidDecimal(entry.Sums[column], 40, 10) {
			t.Fatalf("%s.%s: el corte suma %q y a mano da %s", table, column, entry.Sums[column], sum)
		}
	}
}

// travelingRows cuenta los renglones de un tipo que viajan, por páginas con el serializador del contrato.
func travelingRows(t *testing.T, fixture *recordsFixture, name string) int64 {
	t.Helper()
	recordType := contract.LookupRecordType(name)
	var count int64
	var after contract.Cursor
	for {
		page, err := recordType.ReadPage(fixture.ctx, fixture.pool, contract.OrderPrimaryKey, after, 3)
		if err != nil {
			t.Fatal(err)
		}
		count += int64(len(page.Rows))
		if page.Done {
			return count
		}
		after = page.Next
	}
}

func (fixture *recordsFixture) exec(t *testing.T, statement string, args ...any) {
	t.Helper()
	result, err := fixture.pool.Exec(fixture.ctx, statement, args...)
	if err != nil {
		t.Fatal(err)
	}
	if result.RowsAffected() != 1 {
		t.Fatalf("%s: %d renglones", statement, result.RowsAffected())
	}
}

// legacyBatch escribe un lote del historial anterior como lo dejaría la importación (en su transacción, con
// adel.legacy_import): renglones del libro con esos importes netos (16 % de impuesto incluido) y pagos. Con replaces,
// el lote nuevo reemplaza a ese y, a diferencia de la importación real (que borra las filas del reemplazado), sus filas
// se dejan: así se comprueba que el corte cuenta solo el lote vigente.
func (fixture *recordsFixture) legacyBatch(t *testing.T, replaces string, nets []string, amounts []string) string {
	t.Helper()
	tx, err := fixture.pool.Begin(fixture.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	batch := randomID()
	statements := []struct {
		sql  string
		args []any
	}{
		{"SELECT set_config('adel.legacy_import',$1,true)", []any{batch}},
		{`INSERT INTO app.legacy_import_batches(id,status,package_fingerprint,format_version,timezone,started_at)
            VALUES ($1,'importing',repeat('a',64),1,'America/Monterrey',now())`, []any{batch}},
	}
	for index, net := range nets {
		statements = append(statements, struct {
			sql  string
			args []any
		}{`INSERT INTO app.legacy_sales_recognitions(batch_id,entry_kind,legacy_sale_id,sale_folio,legacy_line_id,recognized_at,
                opened_at,mode,tax_rate,quantity,gross,discount,charge,net,base,tax)
            VALUES ($1,'line',$2,$3,$2,now(),now(),'dine_in',16,1,$4::numeric,0,0,$4::numeric,round($4::numeric/1.16,4),
                $4::numeric-round($4::numeric/1.16,4))`, []any{batch, index + 1, fmt.Sprint(index + 1), net}})
	}
	for index, amount := range amounts {
		statements = append(statements, struct {
			sql  string
			args []any
		}{`INSERT INTO app.legacy_payments(batch_id,legacy_id,legacy_sale_id,method,method_name,amount,paid_at,sale_status)
            VALUES ($1,$2,$2,'cash','Efectivo',$3::numeric,now(),'paid')`, []any{batch, index + 1, amount}})
	}
	if replaces != "" {
		statements = append(statements, struct {
			sql  string
			args []any
		}{`UPDATE app.legacy_import_batches SET status='replaced',replaced_at=now(),replaced_by=$2 WHERE id=$1`,
			[]any{replaces, batch}})
	}
	statements = append(statements, struct {
		sql  string
		args []any
	}{`UPDATE app.legacy_import_batches SET status='completed',completed_at=now(),validation='{}'::jsonb WHERE id=$1`,
		[]any{batch}})
	for _, statement := range statements {
		if _, err := tx.Exec(fixture.ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("%s: %v", statement.sql, err)
		}
	}
	if err := tx.Commit(fixture.ctx); err != nil {
		t.Fatal(err)
	}
	return batch
}
