package contract

// El sobre de un lote (contrato, sección 8.1) y su codificación. El cuerpo de un lote se arma una sola vez, se guarda
// y se reenvía idéntico (sección 8.4): EncodeBatch es determinista y, antes de devolver el cuerpo, lo revisa con las
// mismas reglas con que la nube revisa el sobre (ParseBatch). Así AD-EL POS nunca guarda ni envía un lote que la nube
// rechazaría completo con «422 invalid_batch».

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
	"unicode/utf8"
)

// Límites del contrato (sección 16.1) y valores fijos del sobre.
const (
	// MaxRecordsPerBatch es el máximo de registros de un lote; el mínimo es 1.
	MaxRecordsPerBatch = 5000
	// MaxBatchBodyBytes es el tamaño máximo del cuerpo de un lote tal como viaja (comprimido o no): 4 MiB.
	MaxBatchBodyBytes = 4 << 20
	// MaxDecompressedBatchBytes es el tamaño máximo de un lote ya descomprimido: 32 MiB.
	MaxDecompressedBatchBytes = 32 << 20
	// MaxRequestBodyBytes es el tamaño máximo del cuerpo de cualquier otra petición: 64 KiB.
	MaxRequestBodyBytes = 64 << 10
	// MaxLicenseJWSBytes es el tamaño máximo de «license_jws»: 16 KiB.
	MaxLicenseJWSBytes = 16 << 10
	// MaxSafeInteger es 2^53 − 1, el mayor entero que cualquier programa lee de JSON sin perder exactitud: el máximo
	// de «sequence», de «version» y de las columnas bigint.
	MaxSafeInteger = 1<<53 - 1
	// StreamLive es el flujo de los cambios posteriores a la carga inicial.
	StreamLive = "live"
	// StreamHistory es el flujo de la carga inicial.
	StreamHistory = "history"
)

// Batch es un lote: su sobre y sus registros.
type Batch struct {
	// SchemaVersion es la versión del formato: SchemaVersion («1.0»). EncodeBatch la pone si viene vacía.
	SchemaVersion string
	// BatchID es el UUID (en minúsculas) que el punto de venta le da al lote al armarlo.
	BatchID string
	// DataEpoch es la época de la base: de 1 a 128 caracteres de [A-Za-z0-9._:-].
	DataEpoch string
	// Stream es StreamLive o StreamHistory.
	Stream string
	// Sequence es el número del lote dentro de su vinculación, su época y su flujo. Empieza en 1.
	Sequence int64
	// CreatedAt es la hora en que el punto de venta armó el lote.
	CreatedAt time.Time
	// AppVersion es la versión de AD-EL POS (product.Read().Version).
	AppVersion string
	// POSSchemaVersion es el número de esquema de la base de AD-EL POS (product.Read().SchemaVersion).
	POSSchemaVersion int64
	// History es el avance de la carga inicial: obligatorio en StreamHistory y nil en StreamLive.
	History *History
	// Records son los registros, de 1 a MaxRecordsPerBatch, en el orden en que se aplican.
	Records []Record
}

// History es el avance de la carga inicial que viaja en cada lote del flujo «history» (sección 8.2).
type History struct {
	// TotalRecords es el total de registros que el punto de venta calcula que va a mandar en la carga inicial.
	TotalRecords int64
	// SentRecords son los registros mandados hasta este lote, incluido.
	SentRecords int64
	// Complete es verdadero solo en el último lote de la carga inicial.
	Complete bool
}

// Record es un registro de un lote (sección 8.5).
type Record struct {
	// Type es el nombre del tipo de registro.
	Type string
	// ID es el identificador del registro según la regla de su tipo (Row.ID).
	ID string
	// Version es 1 en los tipos que solo se agregan y en la carga inicial; en «live», en los tipos que cambian, la
	// posición de su renglón de salida más 1.
	Version int64
	// Deleted marca un registro borrado: viaja sin Data. Solo en los tipos que cambian.
	Deleted bool
	// Data es el objeto con las columnas, tal como lo arma el serializador (Row.Data o EncodeData). Nil si Deleted.
	Data json.RawMessage
}

// EnvelopeError describe por qué el sobre de un lote no es válido. Field usa los nombres de la nube («sequence»,
// «history.complete», «records[12].id»), los mismos de «details.field» en su respuesta.
type EnvelopeError struct {
	Field   string
	Problem string
}

// Error implementa la interfaz error.
func (problem *EnvelopeError) Error() string {
	return fmt.Sprintf("lote inválido: %s: %s", problem.Field, problem.Problem)
}

// EncodeBatch arma el cuerpo JSON de un lote, sin comprimir. Es determinista: el mismo lote da siempre los mismos
// bytes. Los campos van en el orden del contrato; «history» va en null en «live»; «deleted» va solo cuando es true y
// «data» solo cuando no está borrado.
//
// Antes de devolver el cuerpo lo revisa con ParseBatch, las reglas del sobre de la nube: si algo no las cumple
// devuelve un *EnvelopeError y ningún cuerpo, para que el lote nunca se guarde ni se envíe. También rechaza, como
// error del programa, un registro borrado con «data», uno sin borrar sin «data» y un «data» que no es un objeto JSON.
// No revisa el contenido de «data» (eso es CheckRecord: un registro con contenido inválido va a cuarentena en la nube,
// pero no rechaza el lote).
func EncodeBatch(batch Batch) ([]byte, error) {
	schemaVersion := batch.SchemaVersion
	if schemaVersion == "" {
		schemaVersion = SchemaVersion
	}
	for position := range batch.Records {
		record := &batch.Records[position]
		field := "records[" + strconv.Itoa(position) + "].data"
		switch {
		case record.Deleted && record.Data != nil:
			return nil, &EnvelopeError{Field: field, Problem: "un registro borrado viaja sin data"}
		case !record.Deleted && record.Data == nil:
			return nil, &EnvelopeError{Field: field, Problem: "un registro que no está borrado necesita data"}
		case record.Data != nil && (!json.Valid(record.Data) || !isJSONObject(record.Data)):
			return nil, &EnvelopeError{Field: field, Problem: "data debe ser un objeto JSON"}
		}
	}

	body := make([]byte, 0, 256+estimatedRecordsSize(batch.Records))
	body = append(body, `{"schema_version":`...)
	body = appendJSONString(body, schemaVersion)
	body = append(body, `,"batch_id":`...)
	body = appendJSONString(body, batch.BatchID)
	body = append(body, `,"data_epoch":`...)
	body = appendJSONString(body, batch.DataEpoch)
	body = append(body, `,"stream":`...)
	body = appendJSONString(body, batch.Stream)
	body = append(body, `,"sequence":`...)
	body = strconv.AppendInt(body, batch.Sequence, 10)
	body = append(body, `,"created_at":`...)
	body = appendJSONString(body, FormatInstant(batch.CreatedAt))
	body = append(body, `,"app_version":`...)
	body = appendJSONString(body, batch.AppVersion)
	body = append(body, `,"pos_schema_version":`...)
	body = strconv.AppendInt(body, batch.POSSchemaVersion, 10)
	body = append(body, `,"history":`...)
	if batch.History == nil {
		body = append(body, "null"...)
	} else {
		body = append(body, `{"total_records":`...)
		body = strconv.AppendInt(body, batch.History.TotalRecords, 10)
		body = append(body, `,"sent_records":`...)
		body = strconv.AppendInt(body, batch.History.SentRecords, 10)
		body = append(body, `,"complete":`...)
		body = strconv.AppendBool(body, batch.History.Complete)
		body = append(body, '}')
	}
	body = append(body, `,"records":[`...)
	for position := range batch.Records {
		if position > 0 {
			body = append(body, ',')
		}
		body = appendRecord(body, &batch.Records[position])
	}
	body = append(body, "]}"...)

	if _, problem := ParseBatch(body); problem != nil {
		return nil, problem
	}
	return body, nil
}

// appendRecord agrega un registro a un lote: {"type","id","version"[,"deleted":true][,"data"]}.
func appendRecord(dst []byte, record *Record) []byte {
	dst = append(dst, `{"type":`...)
	dst = appendJSONString(dst, record.Type)
	dst = append(dst, `,"id":`...)
	dst = appendJSONString(dst, record.ID)
	dst = append(dst, `,"version":`...)
	dst = strconv.AppendInt(dst, record.Version, 10)
	if record.Deleted {
		dst = append(dst, `,"deleted":true`...)
	}
	if record.Data != nil {
		dst = append(dst, `,"data":`...)
		dst = append(dst, record.Data...)
	}
	return append(dst, '}')
}

// estimatedRecordsSize calcula de antemano el tamaño de los registros, para reservar el cuerpo de una sola vez.
func estimatedRecordsSize(records []Record) int {
	total := 0
	for position := range records {
		total += len(records[position].Data) + len(records[position].ID) + len(records[position].Type) + 48
	}
	return total
}

// isJSONObject dice si un valor JSON ya válido es un objeto.
func isJSONObject(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && trimmed[0] == '{'
}

// ParseBatch lee el cuerpo de un lote, ya descomprimido, y valida su sobre con las reglas de la nube (sección 8.1 y la
// referencia del contrato): un objeto JSON en UTF-8; campos desconocidos ignorados; nombres que distinguen mayúsculas.
// No valida el contenido de «data» (CheckRecord). Devuelve el lote leído o el primer problema, con el campo que lo
// tiene.
func ParseBatch(body []byte) (*Batch, *EnvelopeError) {
	if !utf8.Valid(body) {
		return nil, &EnvelopeError{Field: "(cuerpo)", Problem: "no es UTF-8 válido"}
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil || fields == nil {
		return nil, &EnvelopeError{Field: "(cuerpo)", Problem: "no es un objeto JSON válido"}
	}
	batch := &Batch{}
	var problem *EnvelopeError

	if batch.SchemaVersion, problem = envelopeText(fields, "schema_version"); problem != nil {
		return nil, problem
	}
	if !validSchemaVersion(batch.SchemaVersion) {
		return nil, &EnvelopeError{Field: "schema_version", Problem: "debe ser «1.0» (se acepta cualquier «1.x»)"}
	}
	if batch.BatchID, problem = envelopeText(fields, "batch_id"); problem != nil {
		return nil, problem
	}
	if !IsUUID(batch.BatchID) {
		return nil, &EnvelopeError{Field: "batch_id", Problem: "debe ser un UUID en minúsculas"}
	}
	if batch.DataEpoch, problem = envelopeText(fields, "data_epoch"); problem != nil {
		return nil, problem
	}
	if !ValidDataEpoch(batch.DataEpoch) {
		return nil, &EnvelopeError{Field: "data_epoch", Problem: "debe tener de 1 a 128 caracteres de [A-Za-z0-9._:-]"}
	}
	if batch.Stream, problem = envelopeText(fields, "stream"); problem != nil {
		return nil, problem
	}
	if batch.Stream != StreamLive && batch.Stream != StreamHistory {
		return nil, &EnvelopeError{Field: "stream", Problem: "debe ser «live» o «history»"}
	}
	if batch.Sequence, problem = envelopeInteger(fields, "sequence", 1, MaxSafeInteger); problem != nil {
		return nil, problem
	}
	createdAt, problem := envelopeText(fields, "created_at")
	if problem != nil {
		return nil, problem
	}
	instant, ok := ParseInstant(createdAt)
	if !ok {
		return nil, &EnvelopeError{Field: "created_at", Problem: "debe ser un instante RFC 3339 en UTC terminado en «Z»"}
	}
	batch.CreatedAt = instant
	if batch.AppVersion, problem = envelopeText(fields, "app_version"); problem != nil {
		return nil, problem
	}
	if !ValidAppVersion(batch.AppVersion) {
		return nil, &EnvelopeError{Field: "app_version", Problem: "debe tener de 1 a 100 caracteres, sin caracteres de control"}
	}
	if batch.POSSchemaVersion, problem = envelopeInteger(fields, "pos_schema_version", 1, 1<<31-1); problem != nil {
		return nil, problem
	}
	if batch.History, problem = parseHistory(fields["history"], batch.Stream); problem != nil {
		return nil, problem
	}

	rawRecords, present := fields["records"]
	if !present {
		return nil, &EnvelopeError{Field: "records", Problem: "falta el campo"}
	}
	var items []json.RawMessage
	if err := json.Unmarshal(rawRecords, &items); err != nil || isJSONNull(rawRecords) {
		return nil, &EnvelopeError{Field: "records", Problem: "debe ser una lista"}
	}
	if len(items) < 1 || len(items) > MaxRecordsPerBatch {
		return nil, &EnvelopeError{Field: "records", Problem: "debe traer de 1 a 5000 registros"}
	}
	batch.Records = make([]Record, len(items))
	for position, item := range items {
		if problem := parseRecord(item, &batch.Records[position]); problem != nil {
			problem.Field = "records[" + strconv.Itoa(position) + "]" + problem.Field
			return nil, problem
		}
	}
	return batch, nil
}

// parseHistory valida «history» según el flujo: obligatorio en «history»; ausente o null en «live».
func parseHistory(raw json.RawMessage, stream string) (*History, *EnvelopeError) {
	absent := raw == nil || isJSONNull(raw)
	if stream == StreamLive {
		if !absent {
			return nil, &EnvelopeError{Field: "history", Problem: "debe ser null en el flujo «live»"}
		}
		return nil, nil
	}
	if absent {
		return nil, &EnvelopeError{Field: "history", Problem: "es obligatorio en el flujo «history»"}
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return nil, &EnvelopeError{Field: "history", Problem: "debe ser un objeto"}
	}
	history := &History{}
	var problem *EnvelopeError
	if history.TotalRecords, problem = envelopeInteger(fields, "total_records", 0, MaxSafeInteger); problem != nil {
		problem.Field = "history." + problem.Field
		return nil, problem
	}
	if history.SentRecords, problem = envelopeInteger(fields, "sent_records", 0, MaxSafeInteger); problem != nil {
		problem.Field = "history." + problem.Field
		return nil, problem
	}
	complete, present := fields["complete"]
	switch {
	case !present:
		return nil, &EnvelopeError{Field: "history.complete", Problem: "falta el campo"}
	case string(complete) == "true":
		history.Complete = true
	case string(complete) == "false":
		history.Complete = false
	default:
		return nil, &EnvelopeError{Field: "history.complete", Problem: "debe ser true o false"}
	}
	return history, nil
}

// parseRecord valida la envoltura de un registro: «type», «id», «version», «deleted» y que «data», si viene, sea un
// objeto. Field es relativo al registro («.version»); ParseBatch le antepone «records[n]».
func parseRecord(raw json.RawMessage, record *Record) *EnvelopeError {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return &EnvelopeError{Field: "", Problem: "debe ser un objeto"}
	}
	var problem *EnvelopeError
	if record.Type, problem = envelopeText(fields, "type"); problem != nil {
		problem.Field = "." + problem.Field
		return problem
	}
	if !ValidRecordTypeName(record.Type) {
		return &EnvelopeError{Field: ".type", Problem: "debe tener de 1 a 64 caracteres de [a-z0-9_] y empezar con una letra"}
	}
	if record.ID, problem = envelopeText(fields, "id"); problem != nil {
		problem.Field = "." + problem.Field
		return problem
	}
	if !ValidRecordID(record.ID) {
		return &EnvelopeError{Field: ".id", Problem: "debe tener de 1 a 200 caracteres de [A-Za-z0-9._:-]"}
	}
	if record.Version, problem = envelopeInteger(fields, "version", 1, MaxSafeInteger); problem != nil {
		problem.Field = "." + problem.Field
		return problem
	}
	if deleted, present := fields["deleted"]; present {
		switch string(deleted) {
		case "true":
			record.Deleted = true
		case "false":
			record.Deleted = false
		default:
			return &EnvelopeError{Field: ".deleted", Problem: "debe ser true o false"}
		}
	}
	if data, present := fields["data"]; present && !isJSONNull(data) {
		if len(data) == 0 || data[0] != '{' {
			return &EnvelopeError{Field: ".data", Problem: "debe ser un objeto"}
		}
		record.Data = data
	}
	return nil
}

// envelopeText lee un campo obligatorio de texto.
func envelopeText(fields map[string]json.RawMessage, name string) (string, *EnvelopeError) {
	raw, present := fields[name]
	if !present {
		return "", &EnvelopeError{Field: name, Problem: "falta el campo"}
	}
	text, ok := rawString(raw)
	if !ok {
		return "", &EnvelopeError{Field: name, Problem: "debe ser un texto"}
	}
	return text, nil
}

// envelopeInteger lee un campo obligatorio entero dentro de un intervalo, escrito sin punto decimal ni exponente.
func envelopeInteger(fields map[string]json.RawMessage, name string, minimum int64, maximum int64) (int64, *EnvelopeError) {
	raw, present := fields[name]
	if !present {
		return 0, &EnvelopeError{Field: name, Problem: "falta el campo"}
	}
	value, ok := rawInteger(raw)
	if !ok || value < minimum || value > maximum {
		return 0, &EnvelopeError{Field: name, Problem: fmt.Sprintf("debe ser un entero de %d a %d", minimum, maximum)}
	}
	return value, nil
}

// validSchemaVersion dice si un texto es «1.» seguido de un entero sin ceros a la izquierda (de hasta 4 dígitos).
func validSchemaVersion(text string) bool {
	if len(text) < 3 || text[:2] != "1." {
		return false
	}
	minor := text[2:]
	return onlyDigits(minor) && (len(minor) == 1 || minor[0] != '0') && len(minor) <= 4
}

// ValidDataEpoch dice si un texto sirve como época: de 1 a 128 caracteres de [A-Za-z0-9._:-].
func ValidDataEpoch(text string) bool {
	return len(text) >= 1 && len(text) <= 128 && onlyIDChars(text)
}

// ValidRecordID dice si un texto sirve como «id» de un registro: de 1 a 200 caracteres de [A-Za-z0-9._:-].
func ValidRecordID(text string) bool {
	return len(text) >= 1 && len(text) <= 200 && onlyIDChars(text)
}

// ValidRecordTypeName dice si un texto tiene forma de nombre de tipo: una minúscula seguida de hasta 63 minúsculas,
// dígitos o guiones bajos.
func ValidRecordTypeName(text string) bool {
	if len(text) < 1 || len(text) > 64 || text[0] < 'a' || text[0] > 'z' {
		return false
	}
	for position := 1; position < len(text); position++ {
		char := text[position]
		if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '_' {
			return false
		}
	}
	return true
}

// ValidAppVersion dice si un texto sirve como «app_version»: de 1 a 100 caracteres, sin caracteres de control.
func ValidAppVersion(text string) bool {
	count := 0
	for _, char := range text {
		if char < 0x20 || char == 0x7f {
			return false
		}
		count++
	}
	return count >= 1 && count <= 100
}

// onlyIDChars dice si todos los caracteres de un texto son de [A-Za-z0-9._:-].
func onlyIDChars(text string) bool {
	for position := 0; position < len(text); position++ {
		char := text[position]
		switch {
		case char >= 'A' && char <= 'Z', char >= 'a' && char <= 'z', char >= '0' && char <= '9':
		case char == '.', char == '_', char == ':', char == '-':
		default:
			return false
		}
	}
	return true
}

// isJSONNull dice si un valor JSON sin interpretar es null.
func isJSONNull(raw json.RawMessage) bool {
	return string(bytes.TrimSpace(raw)) == "null"
}

// rawString decodifica un valor JSON que debe ser un texto.
func rawString(raw json.RawMessage) (string, bool) {
	if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return "", false
	}
	inner := raw[1 : len(raw)-1]
	if bytes.IndexByte(inner, '\\') < 0 {
		if !utf8.Valid(inner) {
			return "", false
		}
		return string(inner), true
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return "", false
	}
	return text, true
}

// rawInteger decodifica un valor JSON que debe ser un entero sin punto decimal ni exponente, entre −(2^53 − 1) y
// 2^53 − 1.
func rawInteger(raw json.RawMessage) (int64, bool) {
	text := string(raw)
	digits := text
	if len(digits) > 0 && digits[0] == '-' {
		digits = digits[1:]
	}
	if !onlyDigits(digits) || len(digits) > 16 || (len(digits) > 1 && digits[0] == '0') {
		return 0, false
	}
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil || value > MaxSafeInteger || value < -MaxSafeInteger {
		return 0, false
	}
	return value, true
}
