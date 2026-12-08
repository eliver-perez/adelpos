package contract

// El serializador único de las tablas (guía 4.3, cambio C16; especificación de la etapa N1, §2.2). Lee los registros
// de los 52 tipos que copian una tabla de AD-EL POS y arma su «data» con values.go. Dos lecturas:
//
//   - ReadByID: los registros de una lista de «id», para el envío «live» (los renglones de la tabla de salida, leídos
//     en la misma instantánea del envío);
//   - ReadPage: una página en el orden de la llave primaria (o de «sequence» en los dos libros de ventas), para la
//     carga inicial por partes: WHERE (llave) > (última) ORDER BY llave LIMIT n, con las llaves compuestas como fila.
//
// Las dos corren en la transacción que les da quien llama (la del envío es REPEATABLE READ READ ONLY, sin candados).
//
// Lista blanca: cada consulta nombra **solo** las columnas de Columns, una por una, entre comillas dobles. Nunca
// «SELECT *», to_jsonb ni row_to_json (dan números JSON en los importes y «+00:00» en los instantes, sección 2.4). Una
// columna excluida o prohibida no se lee nunca, así que no puede viajar por descuido. Las únicas columnas fuera de la
// lista que aparecen en una consulta son las de la llave (para el orden y la posición de la página, que no entran en
// «data») y las dos marcas de la identidad reservada de soporte (users.support y roles.reserved), que solo filtran:
// esa identidad no viaja nunca (contrato, sección 9.4).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Querier es lo que el serializador necesita de la base: pgx.Tx (la transacción del envío), *pgxpool.Pool o *pgx.Conn.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Row es un registro leído de una tabla y ya serializado. Version y Deleted los pone quien arma el lote (Record).
type Row struct {
	// Type es el nombre del tipo de registro.
	Type string
	// ID es el «id» según la regla del tipo.
	ID string
	// Data es el objeto con exactamente las columnas del tipo, en su orden, con los formatos del contrato.
	Data json.RawMessage
}

// Record convierte la fila en un registro de lote con la versión dada (sin borrar).
func (row Row) Record(version int64) Record {
	return Record{Type: row.Type, ID: row.ID, Version: version, Data: row.Data}
}

// Lookup es el resultado de ReadByID.
type Lookup struct {
	// Rows son los registros que existen en la instantánea y viajan, en el orden de los «id» pedidos.
	Rows []Row
	// Missing son los «id» pedidos sin renglón en la instantánea: se borraron. En un tipo que cambia viajan con
	// «deleted: true»; un tipo que solo se agrega nunca se borra.
	Missing []string
	// Withheld son los «id» que existen pero nunca viajan: la identidad reservada de soporte (users.support y
	// roles.reserved). No se envían ni como borrados.
	Withheld []string
}

// PageOrder es el orden en que ReadPage recorre una tabla.
type PageOrder int

const (
	// OrderPrimaryKey recorre la tabla por su llave primaria. Es el orden de las 27 tablas que cambian en la carga
	// inicial (guía, sección 5): nunca por ctid.
	OrderPrimaryKey PageOrder = iota
	// OrderSequence recorre por «sequence», la llave única de los libros de ventas (sales_recognitions y
	// legacy_sales_recognitions).
	OrderSequence
)

// Cursor es la posición de la última fila leída: el valor de cada columna de la llave, como texto. Nil o vacío es el
// principio de la tabla. Se puede guardar (por ejemplo, como text[]) y usar en otra transacción.
type Cursor []string

// Page es una página de ReadPage.
type Page struct {
	// Rows son los registros de la página, en el orden de la llave.
	Rows []Row
	// Next es la posición de la última fila de la página (la de entrada si la página vino vacía): la siguiente
	// página empieza después de ella.
	Next Cursor
	// Done es verdadero si la página trajo menos filas que el límite: no hay más en esta instantánea.
	Done bool
}

// ErrInvalidRecordID se devuelve cuando ReadByID recibe un «id» que no cumple la regla de su tipo: ningún renglón de
// la tabla podría tenerlo, así que es un error del programa (no un registro borrado).
var ErrInvalidRecordID = errors.New("el id no cumple la regla de su tipo")

// keyColumn es una columna de una llave, con su tipo de PostgreSQL para convertir el texto de un Cursor o de un «id».
type keyColumn struct {
	name    string
	sqlType string
}

// tableQuery son las consultas de un tipo, armadas una sola vez al cargar el paquete.
type tableQuery struct {
	// relation es la tabla, ya escrita: app."nombre".
	relation string
	// selectList son las expresiones de las columnas que viajan, en el orden de Columns.
	selectList string
	// travel es la expresión que dice si un renglón viaja (true salvo en users y roles).
	travel string
	// idColumns son las columnas del «id» (vacío en un tipo con «id» fijo).
	idColumns []keyColumn
	// primaryKey es la llave primaria; sequence, la llave única «sequence» (solo en los libros de ventas).
	primaryKey []keyColumn
	sequence   []keyColumn
}

// travelFilters son las marcas de los renglones que nunca viajan (contrato, sección 9.4).
var travelFilters = map[string]string{
	"users": `NOT t."support"`,
	"roles": `NOT t."reserved"`,
}

// singletonKey es la llave de las tablas de una sola fila (establishment, inventory_settings y payment_settings, con
// «id» fijo): la columna booleana «singleton», que su CHECK obliga a ser true.
var singletonKey = []keyColumn{{name: "singleton", sqlType: "boolean"}}

// primaryKeyOverrides son las tablas cuya llave primaria no son las columnas de su «id». La prueba de integración
// compara todas las llaves con pg_index.
var primaryKeyOverrides = map[string][]keyColumn{
	"legacy_sales_recognitions": {{name: "sequence", sqlType: "bigint"}},
}

// sequenceOrdered son los tipos con una llave única «sequence» (los libros de ventas).
var sequenceOrdered = map[string]bool{
	"sales_recognitions":        true,
	"legacy_sales_recognitions": true,
}

// buildTableQuery arma las consultas de un tipo que copia una tabla.
func buildTableQuery(recordType *RecordType) (*tableQuery, error) {
	query := &tableQuery{relation: `app."` + recordType.Table + `"`, travel: "true"}
	if filter, found := travelFilters[recordType.Table]; found {
		query.travel = filter
	}
	expressions := make([]string, len(recordType.Columns))
	for position := range recordType.Columns {
		column := &recordType.Columns[position]
		expression, err := columnExpression(column)
		if err != nil {
			return nil, err
		}
		expressions[position] = expression
	}
	query.selectList = strings.Join(expressions, ", ")

	switch recordType.ID.Kind {
	case IDFixed:
		query.primaryKey = singletonKey
	case IDColumns:
		for _, name := range recordType.ID.Columns {
			sqlType, err := keyType(recordType.byName[name])
			if err != nil {
				return nil, err
			}
			query.idColumns = append(query.idColumns, keyColumn{name: name, sqlType: sqlType})
		}
		query.primaryKey = query.idColumns
	default:
		return nil, fmt.Errorf("un tipo con id %q no puede copiar una tabla", recordType.ID.Kind)
	}
	if override, found := primaryKeyOverrides[recordType.Table]; found {
		query.primaryKey = override
	}
	if sequenceOrdered[recordType.Table] {
		column := recordType.byName["sequence"]
		if column == nil || column.Kind != KindBigint {
			return nil, fmt.Errorf("el libro no tiene una columna sequence bigint")
		}
		query.sequence = []keyColumn{{name: "sequence", sqlType: "bigint"}}
	}
	return query, nil
}

// columnExpression es la expresión con que se lee una columna. Los uuid y los importes se leen como texto: el texto
// de un uuid es siempre minúsculas con guiones, y el de un numeric(p,s) trae siempre sus s decimales, sin exponente y
// sin signo en el cero (guía 4.3). Lo demás se lee con su tipo y values.go le da formato.
func columnExpression(column *Column) (string, error) {
	quoted := `t."` + column.Name + `"`
	switch column.Kind {
	case KindUUID, KindNumeric:
		return quoted + "::text", nil
	case KindText, KindInteger, KindSmallint, KindBigint, KindBoolean, KindTimestamp, KindDate, KindTime, KindJSON,
		KindTextArray:
		return quoted, nil
	}
	return "", fmt.Errorf("la columna %s (%s) no existe en una tabla", column.Name, column.Kind)
}

// keyType es el tipo de PostgreSQL de una columna de llave.
func keyType(column *Column) (string, error) {
	switch column.Kind {
	case KindUUID:
		return "uuid", nil
	case KindText:
		return "text", nil
	case KindInteger:
		return "integer", nil
	case KindBigint:
		return "bigint", nil
	case KindSmallint:
		return "smallint", nil
	}
	return "", fmt.Errorf("la columna %s no puede ser parte de una llave", column.Name)
}

// SupportsOrder dice si ReadPage admite ese orden en el tipo: la llave primaria en todos los que copian una tabla;
// «sequence» solo en sales_recognitions y legacy_sales_recognitions.
func (recordType *RecordType) SupportsOrder(order PageOrder) bool {
	_, err := recordType.pageKey(order)
	return err == nil
}

// PageKeyColumns son las columnas de la llave de ese orden, en el orden de un Cursor.
func (recordType *RecordType) PageKeyColumns(order PageOrder) ([]string, error) {
	key, err := recordType.pageKey(order)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(key))
	for position := range key {
		names[position] = key[position].name
	}
	return names, nil
}

func (recordType *RecordType) pageKey(order PageOrder) ([]keyColumn, error) {
	if recordType.query == nil {
		return nil, errNoQuery
	}
	switch order {
	case OrderPrimaryKey:
		return recordType.query.primaryKey, nil
	case OrderSequence:
		if recordType.query.sequence != nil {
			return recordType.query.sequence, nil
		}
	}
	return nil, fmt.Errorf("%s no se puede leer en ese orden", recordType.Name)
}

// ReadPage lee una página de la tabla del tipo en el orden pedido, después de la posición after (nil: desde el
// principio), con hasta limit registros. En users y roles se salta la identidad reservada de soporte.
func (recordType *RecordType) ReadPage(ctx context.Context, querier Querier, order PageOrder, after Cursor, limit int) (Page, error) {
	if recordType.query == nil {
		return Page{}, errNoQuery
	}
	return recordType.readPage(ctx, querier, recordType.query.relation, order, after, limit)
}

// readPage es ReadPage sobre otra relación con las mismas columnas (las pruebas la usan con una tabla temporal).
func (recordType *RecordType) readPage(ctx context.Context, querier Querier, relation string, order PageOrder, after Cursor, limit int) (Page, error) {
	key, err := recordType.pageKey(order)
	if err != nil {
		return Page{}, err
	}
	if limit < 1 {
		return Page{}, errors.New("el límite de una página debe ser al menos 1")
	}
	if len(after) != 0 && len(after) != len(key) {
		return Page{}, fmt.Errorf("%s: la posición tiene %d valores y la llave %d columnas", recordType.Name, len(after), len(key))
	}
	sql, args := recordType.pageStatement(relation, key, after, limit)
	rows, err := querier.Query(ctx, sql, args...)
	if err != nil {
		return Page{}, fmt.Errorf("%s: %w", recordType.Name, err)
	}
	defer rows.Close()
	page := Page{Next: after}
	scanner := newRowScanner(recordType, len(key))
	for rows.Next() {
		row, travels, cursor, err := scanner.scan(rows)
		if err != nil {
			return Page{}, err
		}
		if !travels {
			// El filtro de la consulta ya los quita: esto solo protege contra una consulta mal armada.
			return Page{}, fmt.Errorf("%s: la página trajo un renglón que no viaja", recordType.Name)
		}
		page.Rows = append(page.Rows, row)
		page.Next = cursor
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("%s: %w", recordType.Name, err)
	}
	page.Done = len(page.Rows) < limit
	return page, nil
}

// ReadByID lee los registros de una lista de «id» del tipo (los repetidos cuentan una vez). Los que existen y viajan
// vuelven en Rows; los que no existen, en Missing; los de la identidad reservada de soporte, en Withheld. Un «id»
// que no cumple la regla del tipo es un error (ErrInvalidRecordID).
func (recordType *RecordType) ReadByID(ctx context.Context, querier Querier, ids []string) (Lookup, error) {
	if recordType.query == nil {
		return Lookup{}, errNoQuery
	}
	return recordType.readByID(ctx, querier, recordType.query.relation, ids)
}

// readByID es ReadByID sobre otra relación con las mismas columnas (las pruebas la usan con una tabla temporal).
func (recordType *RecordType) readByID(ctx context.Context, querier Querier, relation string, ids []string) (Lookup, error) {
	unique := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	parts := make([][]string, len(recordType.query.idColumns))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		split, err := recordType.splitID(id)
		if err != nil {
			return Lookup{}, err
		}
		seen[id] = true
		unique = append(unique, id)
		for position := range split {
			parts[position] = append(parts[position], split[position])
		}
	}
	if len(unique) == 0 {
		return Lookup{}, nil
	}

	sql, args := recordType.lookupStatement(relation, parts)
	rows, err := querier.Query(ctx, sql, args...)
	if err != nil {
		return Lookup{}, fmt.Errorf("%s: %w", recordType.Name, err)
	}
	defer rows.Close()
	found := make(map[string]Row, len(unique))
	withheld := make(map[string]bool)
	scanner := newRowScanner(recordType, 0)
	for rows.Next() {
		row, travels, _, err := scanner.scan(rows)
		if err != nil {
			return Lookup{}, err
		}
		if !seen[row.ID] {
			// Solo pasa en una tabla de una fila con «id» fijo cuando no se pidió ese «id».
			continue
		}
		if travels {
			found[row.ID] = row
		} else {
			withheld[row.ID] = true
		}
	}
	if err := rows.Err(); err != nil {
		return Lookup{}, fmt.Errorf("%s: %w", recordType.Name, err)
	}
	var lookup Lookup
	for _, id := range unique {
		switch {
		case withheld[id]:
			lookup.Withheld = append(lookup.Withheld, id)
		case found[id].Data != nil:
			lookup.Rows = append(lookup.Rows, found[id])
		default:
			lookup.Missing = append(lookup.Missing, id)
		}
	}
	return lookup, nil
}

// pageStatement arma la consulta de una página: las columnas que viajan, la marca de si el renglón viaja y el texto
// de la llave; los renglones después de after en el orden de la llave (comparada como fila), hasta limit.
func (recordType *RecordType) pageStatement(relation string, key []keyColumn, after Cursor, limit int) (string, []any) {
	keyNames := make([]string, len(key))
	keyText := make([]string, len(key))
	for position := range key {
		keyNames[position] = `t."` + key[position].name + `"`
		keyText[position] = keyNames[position] + "::text"
	}
	var sql strings.Builder
	sql.WriteString("SELECT ")
	sql.WriteString(recordType.query.selectList)
	sql.WriteString(", ")
	sql.WriteString(recordType.query.travel)
	sql.WriteString(", ")
	sql.WriteString(strings.Join(keyText, ", "))
	sql.WriteString(" FROM ")
	sql.WriteString(relation)
	sql.WriteString(" AS t WHERE ")
	sql.WriteString(recordType.query.travel)
	args := make([]any, 0, len(key)+1)
	if len(after) != 0 {
		placeholders := make([]string, len(key))
		for position := range key {
			args = append(args, after[position])
			placeholders[position] = "$" + strconv.Itoa(len(args)) + "::text::" + key[position].sqlType
		}
		sql.WriteString(" AND (" + strings.Join(keyNames, ", ") + ") > (" + strings.Join(placeholders, ", ") + ")")
	}
	args = append(args, limit)
	sql.WriteString(" ORDER BY " + strings.Join(keyNames, ", "))
	sql.WriteString(" LIMIT $" + strconv.Itoa(len(args)))
	return sql.String(), args
}

// lookupStatement arma la consulta por «id»: las columnas que viajan y la marca de si el renglón viaja, de los
// renglones cuyas columnas del «id» están en parts (una lista de textos por columna, convertidos a su tipo). Un tipo
// con «id» fijo es una tabla de una sola fila: se lee sin filtro.
func (recordType *RecordType) lookupStatement(relation string, parts [][]string) (string, []any) {
	var sql strings.Builder
	sql.WriteString("SELECT ")
	sql.WriteString(recordType.query.selectList)
	sql.WriteString(", ")
	sql.WriteString(recordType.query.travel)
	sql.WriteString(" FROM ")
	sql.WriteString(relation)
	sql.WriteString(" AS t")
	args := make([]any, 0, len(parts))
	if len(recordType.query.idColumns) > 0 {
		columns := make([]string, len(recordType.query.idColumns))
		converted := make([]string, len(recordType.query.idColumns))
		arrays := make([]string, len(recordType.query.idColumns))
		aliases := make([]string, len(recordType.query.idColumns))
		for position, column := range recordType.query.idColumns {
			args = append(args, parts[position])
			alias := "c" + strconv.Itoa(position+1)
			columns[position] = `t."` + column.name + `"`
			converted[position] = "k." + alias + "::" + column.sqlType
			arrays[position] = "$" + strconv.Itoa(len(args)) + "::text[]"
			aliases[position] = alias
		}
		sql.WriteString(" WHERE (" + strings.Join(columns, ", ") + ") IN (SELECT " + strings.Join(converted, ", ") +
			" FROM unnest(" + strings.Join(arrays, ", ") + ") AS k(" + strings.Join(aliases, ", ") + "))")
	}
	return sql.String(), args
}

// splitID separa un «id» en los valores de las columnas de su regla y comprueba que cada uno tenga la forma de su
// columna, escrito como lo escribe el serializador (así un «id» que coincide con un renglón es exactamente el suyo).
func (recordType *RecordType) splitID(id string) ([]string, error) {
	invalid := fmt.Errorf("%w: %s %q", ErrInvalidRecordID, recordType.Name, id)
	if recordType.ID.Kind == IDFixed {
		if id != recordType.ID.Value {
			return nil, invalid
		}
		return nil, nil
	}
	if !ValidRecordID(id) {
		return nil, invalid
	}
	columns := recordType.query.idColumns
	split := strings.SplitN(id, ":", len(columns))
	if len(split) != len(columns) {
		return nil, invalid
	}
	for position, column := range columns {
		part := split[position]
		switch column.sqlType {
		case "uuid":
			if !IsUUID(part) {
				return nil, invalid
			}
		case "integer", "bigint", "smallint":
			number, err := strconv.ParseInt(part, 10, 64)
			if err != nil || strconv.FormatInt(number, 10) != part {
				return nil, invalid
			}
		case "text":
			if part == "" {
				return nil, invalid
			}
		}
	}
	return split, nil
}

// rowScanner lee los renglones de una consulta del serializador: las columnas que viajan, la marca de si el renglón
// viaja y, en las páginas, el texto de las columnas de la llave.
type rowScanner struct {
	recordType *RecordType
	holders    []valueHolder
	travels    bool
	keys       []pgtype.Text
	targets    []any
}

func newRowScanner(recordType *RecordType, keyColumns int) *rowScanner {
	scanner := &rowScanner{
		recordType: recordType,
		holders:    make([]valueHolder, len(recordType.Columns)),
		keys:       make([]pgtype.Text, keyColumns),
	}
	scanner.targets = make([]any, 0, len(recordType.Columns)+1+keyColumns)
	for position := range recordType.Columns {
		scanner.holders[position] = newValueHolder(recordType.Columns[position].Kind)
		scanner.targets = append(scanner.targets, scanner.holders[position].target())
	}
	scanner.targets = append(scanner.targets, &scanner.travels)
	for position := range scanner.keys {
		scanner.targets = append(scanner.targets, &scanner.keys[position])
	}
	return scanner
}

// scan lee un renglón y lo serializa.
func (scanner *rowScanner) scan(rows pgx.Rows) (Row, bool, Cursor, error) {
	recordType := scanner.recordType
	if err := rows.Scan(scanner.targets...); err != nil {
		return Row{}, false, nil, fmt.Errorf("%s: %w", recordType.Name, err)
	}
	values := make(map[string]any, len(recordType.Columns))
	for position := range recordType.Columns {
		values[recordType.Columns[position].Name] = scanner.holders[position].value()
	}
	row, err := recordType.rowFromValues(values)
	if err != nil {
		return Row{}, false, nil, err
	}
	var cursor Cursor
	if len(scanner.keys) > 0 {
		cursor = make(Cursor, len(scanner.keys))
		for position := range scanner.keys {
			if !scanner.keys[position].Valid {
				return Row{}, false, nil, fmt.Errorf("%s: la llave de un renglón viene en null", recordType.Name)
			}
			cursor[position] = scanner.keys[position].String
		}
	}
	return row, scanner.travels, cursor, nil
}

// rowFromValues arma la fila serializada (id y «data») con los valores de las columnas que viajan. Solo pide a
// values las columnas de Columns: cualquier otra que traiga (una excluida o una prohibida) nunca se lee.
func (recordType *RecordType) rowFromValues(values map[string]any) (Row, error) {
	selected := make(map[string]any, len(recordType.Columns))
	for position := range recordType.Columns {
		name := recordType.Columns[position].Name
		value, present := values[name]
		if !present {
			return Row{}, fmt.Errorf("%s: falta la columna %s", recordType.Name, name)
		}
		selected[name] = value
	}
	id, err := recordType.RecordID(selected)
	if err != nil {
		return Row{}, err
	}
	data, err := recordType.EncodeData(selected)
	if err != nil {
		return Row{}, err
	}
	return Row{Type: recordType.Name, ID: id, Data: data}, nil
}

// valueHolder es el destino de pgx para una columna y su conversión al valor que entiende values.go.
type valueHolder interface {
	target() any
	value() any
}

func newValueHolder(kind Kind) valueHolder {
	switch kind {
	case KindInteger, KindSmallint, KindBigint:
		return &integerHolder{}
	case KindBoolean:
		return &booleanHolder{}
	case KindTimestamp:
		return &instantHolder{}
	case KindDate:
		return &dateHolder{}
	case KindTime:
		return &timeHolder{}
	case KindJSON:
		return &jsonHolder{}
	case KindTextArray:
		return &textArrayHolder{}
	}
	// uuid y numeric (leídos con ::text) y text.
	return &textHolder{}
}

type textHolder struct{ field pgtype.Text }

func (holder *textHolder) target() any { return &holder.field }

func (holder *textHolder) value() any {
	if !holder.field.Valid {
		return nil
	}
	return holder.field.String
}

type integerHolder struct{ field pgtype.Int8 }

func (holder *integerHolder) target() any { return &holder.field }

func (holder *integerHolder) value() any {
	if !holder.field.Valid {
		return nil
	}
	return holder.field.Int64
}

type booleanHolder struct{ field pgtype.Bool }

func (holder *booleanHolder) target() any { return &holder.field }

func (holder *booleanHolder) value() any {
	if !holder.field.Valid {
		return nil
	}
	return holder.field.Bool
}

// instantHolder lee un timestamptz. pgx lo entrega en la zona del proceso; FormatInstant lo escribe en UTC.
type instantHolder struct{ field pgtype.Timestamptz }

func (holder *instantHolder) target() any { return &holder.field }

func (holder *instantHolder) value() any {
	switch {
	case !holder.field.Valid:
		return nil
	case holder.field.InfinityModifier == pgtype.Infinity:
		return verbatim("infinity")
	case holder.field.InfinityModifier == pgtype.NegativeInfinity:
		return verbatim("-infinity")
	}
	return holder.field.Time
}

// dateHolder lee un date: pgx lo entrega a medianoche en UTC.
type dateHolder struct{ field pgtype.Date }

func (holder *dateHolder) target() any { return &holder.field }

func (holder *dateHolder) value() any {
	switch {
	case !holder.field.Valid:
		return nil
	case holder.field.InfinityModifier == pgtype.Infinity:
		return verbatim("infinity")
	case holder.field.InfinityModifier == pgtype.NegativeInfinity:
		return verbatim("-infinity")
	}
	return holder.field.Time.UTC().Format(dateLayout)
}

// timeHolder lee un time sin zona: «hh:mm:ss», sin la fracción de segundo que el contrato no admite.
type timeHolder struct{ field pgtype.Time }

func (holder *timeHolder) target() any { return &holder.field }

func (holder *timeHolder) value() any {
	if !holder.field.Valid {
		return nil
	}
	seconds := holder.field.Microseconds / int64(time.Second/time.Microsecond)
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}

// jsonHolder lee un jsonb como su texto JSON.
type jsonHolder struct{ field []byte }

func (holder *jsonHolder) target() any { return &holder.field }

func (holder *jsonHolder) value() any {
	if holder.field == nil {
		return nil
	}
	return json.RawMessage(append([]byte(nil), holder.field...))
}

// textArrayHolder lee un text[]: un elemento NULL viaja como null (la nube lo pondría en cuarentena).
type textArrayHolder struct{ field pgtype.Array[pgtype.Text] }

func (holder *textArrayHolder) target() any { return &holder.field }

func (holder *textArrayHolder) value() any {
	if !holder.field.Valid {
		return nil
	}
	items := make([]*string, len(holder.field.Elements))
	for position := range holder.field.Elements {
		if holder.field.Elements[position].Valid {
			text := holder.field.Elements[position].String
			items[position] = &text
		}
	}
	return items
}
