package records

// ledger_checkpoint (contrato §12, guía §11): el corte de control. Dice, por tabla, cuántos renglones tiene AD-EL POS y
// cuánto suman algunas columnas; la nube calcula lo mismo con lo que recibió y avisa si no coincide.
//
//   - Se calcula en la instantánea de tx, la misma con que se arma el envío en que viaja, sin ningún candado: refleja
//     exactamente lo enviado hasta ese punto. Dónde va dentro del lote (después de los registros de esa instantánea, al
//     final del último lote) lo decide el motor.
//   - Cuenta y suma todos los renglones de cada tabla, no solo los nuevos, y solo los que viajan: users y roles sin la
//     identidad reservada de soporte (users.support, roles.reserved), como el serializador del contrato.
//   - Las sumas van como texto decimal exacto: la suma de PostgreSQL en numeric, escrita con ::text (sin exponente ni
//     redondeo); una tabla vacía suma "0".
//   - Las cuatro tablas de dinero llevan las sumas que sugiere el contrato (guía §11): sales_recognitions net y tax con
//     max_sequence (el mayor «sequence» del libro; 0 si está vacío, como lo calcula la nube), payments amount y tip,
//     payment_refunds amount y cash_movements net_amount (decisión N1-D-D5).
//   - Las demás tablas que pida el motor (el conteo de comprobación de la carga por partes, regla 5 de la candidata 2)
//     van sin sumas. Una tabla legacy_* con lote se cuenta solo en su lote vigente (status 'completed'): es contra lo
//     que la nube la compara (§12.4). unit_cancellation se cuenta con sus unidades canceladas.
//
// El corte del historial anterior (LegacyCheckpoint) viaja al final del último lote de la carga inicial, por
// «history»: legacy_sales_recognitions (net, tax) y legacy_payments (amount) del lote vigente, con su batch_id.

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// ledgerCheckpointType es el tipo del contrato.
var ledgerCheckpointType = mustRecordType(contract.TypeLedgerCheckpoint)

// checkpointTable es una tabla de un corte: su tipo, las columnas que se suman y si lleva max_sequence.
type checkpointTable struct {
	Type        string
	Sums        []string
	MaxSequence bool
}

// moneyTables son las cuatro tablas de dinero del corte, con las sumas que sugiere el contrato (guía §11).
var moneyTables = []checkpointTable{
	{Type: "sales_recognitions", Sums: []string{"net", "tax"}, MaxSequence: true},
	{Type: "payments", Sums: []string{"amount", "tip"}},
	{Type: "payment_refunds", Sums: []string{"amount"}},
	{Type: "cash_movements", Sums: []string{"net_amount"}},
}

// legacyTables son las tablas del corte del historial anterior.
var legacyTables = []checkpointTable{
	{Type: "legacy_sales_recognitions", Sums: []string{"net", "tax"}},
	{Type: "legacy_payments", Sums: []string{"amount"}},
}

// travelFilters son los renglones que nunca viajan (contrato §9.4): el corte no los cuenta. Es la misma regla que el
// serializador del contrato (contract/serializer.go, travelFilters); la prueba de integración compara los dos.
var travelFilters = map[string]string{
	"users": `NOT t."support"`,
	"roles": `NOT t."reserved"`,
}

// currentLegacyBatch es la condición de las filas del lote vigente del historial anterior (a lo más uno: el índice
// legacy_import_batches_current_idx). Las de un lote reemplazado no cuentan (contrato §11.5 y §12.4).
const currentLegacyBatch = `t."batch_id" IN (SELECT b.id FROM app.legacy_import_batches b WHERE b.status='completed')`

func init() {
	// Las tablas de los cortes deben existir en el contrato con sus columnas numéricas: si no, la nube no compararía
	// (not_compared por unknown_table o unknown_column).
	for _, table := range append(append([]checkpointTable{}, moneyTables...), legacyTables...) {
		recordType := contract.LookupRecordType(table.Type)
		if recordType == nil || !recordType.CopiesTable() {
			panic("records: el corte nombra una tabla que el contrato no copia: " + table.Type)
		}
		columns := append([]string{}, table.Sums...)
		if table.MaxSequence {
			columns = append(columns, "sequence")
		}
		for _, name := range columns {
			column := recordType.Column(name)
			if column == nil || (column.Kind != contract.KindNumeric && column.Kind != contract.KindBigint) {
				panic("records: la columna " + table.Type + "." + name + " no es numérica en el contrato")
			}
		}
	}
}

// Checkpoint arma un ledger_checkpoint (versión 1) en la instantánea de tx: las cuatro tablas de dinero con sus sumas
// y max_sequence y, después, el conteo sin sumas de cada tipo de countTypes (en ese orden; los repetidos y las tablas de
// dinero, una vez). Su «id» es un UUID nuevo. Un tipo que el contrato no conoce, o que no se puede contar
// (open_accounts, ledger_checkpoint), es un error del programa.
func Checkpoint(ctx context.Context, tx pgx.Tx, takenAt time.Time, countTypes []string) (contract.Record, error) {
	tables := make([]map[string]any, 0, len(moneyTables)+len(countTypes))
	seen := map[string]bool{}
	for _, table := range moneyTables {
		entry, err := measureTable(ctx, tx, table, "")
		if err != nil {
			return contract.Record{}, err
		}
		tables = append(tables, entry)
		seen[table.Type] = true
	}
	for _, name := range countTypes {
		if seen[name] {
			continue
		}
		seen[name] = true
		entry, err := countTable(ctx, tx, name)
		if err != nil {
			return contract.Record{}, err
		}
		tables = append(tables, entry)
	}
	return checkpointRecord(takenAt, tables)
}

// LegacyCheckpoint arma el corte del historial anterior (contrato §12.3: viaja por «history», al final del último lote
// de la carga inicial): legacy_sales_recognitions y legacy_payments del lote vigente, con su batch_id para que la nube
// compare exactamente las filas de ese lote. ok=false si no hay un lote vigente (no se importó historial).
func LegacyCheckpoint(ctx context.Context, tx pgx.Tx, takenAt time.Time) (contract.Record, bool, error) {
	var batchID string
	err := tx.QueryRow(ctx, `SELECT id::text FROM app.legacy_import_batches WHERE status='completed'`).Scan(&batchID)
	if errors.Is(err, pgx.ErrNoRows) {
		return contract.Record{}, false, nil
	}
	if err != nil {
		return contract.Record{}, false, err
	}
	tables := make([]map[string]any, 0, len(legacyTables))
	for _, table := range legacyTables {
		entry, err := measureTable(ctx, tx, table, batchID)
		if err != nil {
			return contract.Record{}, false, err
		}
		tables = append(tables, entry)
	}
	record, err := checkpointRecord(takenAt, tables)
	if err != nil {
		return contract.Record{}, false, err
	}
	return record, true, nil
}

// measureTable cuenta y suma una tabla del corte. Con batchID, solo las filas de ese lote del historial.
func measureTable(ctx context.Context, tx pgx.Tx, table checkpointTable, batchID string) (map[string]any, error) {
	recordType := contract.LookupRecordType(table.Type)
	expressions := []string{"count(*)"}
	for _, name := range table.Sums {
		expressions = append(expressions, `coalesce(sum(t."`+name+`"),0)::text`)
	}
	if table.MaxSequence {
		expressions = append(expressions, `coalesce(max(t."sequence"),0)`)
	}
	statement := `SELECT ` + strings.Join(expressions, ",") + ` FROM app."` + recordType.Table + `" t`
	var arguments []any
	if batchID != "" {
		statement += ` WHERE t."batch_id"=$1::uuid`
		arguments = append(arguments, batchID)
	}
	var rows int64
	sums := make([]string, len(table.Sums))
	var maxSequence int64
	targets := []any{&rows}
	for position := range sums {
		targets = append(targets, &sums[position])
	}
	if table.MaxSequence {
		targets = append(targets, &maxSequence)
	}
	if err := tx.QueryRow(ctx, statement, arguments...).Scan(targets...); err != nil {
		return nil, fmt.Errorf("corte de control de %s: %w", table.Type, err)
	}
	sumsByColumn := make(map[string]string, len(table.Sums))
	for position, name := range table.Sums {
		sumsByColumn[name] = sums[position]
	}
	entry := map[string]any{
		"table":        table.Type,
		"rows":         rows,
		"sums":         sumsByColumn,
		"max_sequence": nil,
		"batch_id":     nil,
	}
	if table.MaxSequence {
		entry["max_sequence"] = maxSequence
	}
	if batchID != "" {
		entry["batch_id"] = batchID
	}
	return entry, nil
}

// countTable cuenta los renglones de un tipo que viajan, sin sumas.
func countTable(ctx context.Context, tx pgx.Tx, name string) (map[string]any, error) {
	recordType := contract.LookupRecordType(name)
	if recordType == nil {
		return nil, fmt.Errorf("corte de control: el contrato no conoce el tipo %q", name)
	}
	var rows int64
	switch {
	case name == contract.TypeUnitCancellation:
		count, err := CountUnitCancellations(ctx, tx)
		if err != nil {
			return nil, fmt.Errorf("corte de control de %s: %w", name, err)
		}
		rows = count
	case recordType.CopiesTable():
		condition := "true"
		if filter, found := travelFilters[recordType.Table]; found {
			condition = filter
		} else if recordType.Group == "legacy" && recordType.Column("batch_id") != nil {
			condition = currentLegacyBatch
		}
		statement := `SELECT count(*) FROM app."` + recordType.Table + `" t WHERE ` + condition
		if err := tx.QueryRow(ctx, statement).Scan(&rows); err != nil {
			return nil, fmt.Errorf("corte de control de %s: %w", name, err)
		}
	default:
		return nil, fmt.Errorf("corte de control: el tipo %s no se cuenta", name)
	}
	return map[string]any{
		"table":        name,
		"rows":         rows,
		"sums":         map[string]string{},
		"max_sequence": nil,
		"batch_id":     nil,
	}, nil
}

// checkpointRecord arma el registro con un UUID nuevo como «id».
func checkpointRecord(takenAt time.Time, tables []map[string]any) (contract.Record, error) {
	data, err := ledgerCheckpointType.EncodeData(map[string]any{"taken_at": takenAt, "tables": tables})
	if err != nil {
		return contract.Record{}, err
	}
	id, err := newUUID()
	if err != nil {
		return contract.Record{}, err
	}
	return contract.Record{Type: contract.TypeLedgerCheckpoint, ID: id, Version: 1, Data: data}, nil
}

// newUUID genera un UUID versión 4 en minúsculas.
func newUUID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("corte de control: no se pudo generar su id: %w", err)
	}
	raw[6] = raw[6]&0x0f | 0x40
	raw[8] = raw[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16]), nil
}
