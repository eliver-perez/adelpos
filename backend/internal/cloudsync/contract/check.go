package contract

// La revisión del contenido de un registro, como la hace la nube (contrato, secciones 8.5, 8.6 y 9.2): las mismas
// reglas y los mismos motivos de cuarentena que la referencia del contrato. AD-EL POS la usa para comprobar en sus
// pruebas que lo que arma el serializador es válido y para que el envío pueda registrar un registro que la nube
// mandaría a cuarentena. Nunca descarta ni corrige nada: solo dice qué haría la nube.

import (
	"bytes"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Motivos por los que la nube manda un registro a cuarentena (sección 8.6).
const (
	ProblemDataMissing       = "data_missing"
	ProblemForbiddenColumn   = "forbidden_column"
	ProblemMissingColumn     = "missing_column"
	ProblemInvalidValue      = "invalid_value"
	ProblemIDMismatch        = "id_mismatch"
	ProblemAppendOnlyVersion = "append_only_version"
	ProblemAppendOnlyDeleted = "append_only_deleted"
	ProblemUnsafeJSON        = "unsafe_json"
)

// RecordProblem dice por qué un registro iría a cuarentena.
type RecordProblem struct {
	// Code es uno de los motivos Problem….
	Code string
	// Column es la columna con el problema, si aplica. En listas: «accounts[3].total».
	Column string
	// Message explica el problema, en español.
	Message string
}

// Checked es el resultado de revisar un registro.
type Checked struct {
	// Type es el tipo del registro, o nil si el contrato no lo conoce.
	Type *RecordType
	// Problem es el motivo de cuarentena, o nil si el registro es válido.
	Problem *RecordProblem
	// Canonical es «data» en su forma canónica (claves ordenadas, sin las columnas en null, decimales completos e
	// instantes normalizados): dos registros con el mismo contenido dan los mismos bytes. Nil si hay un problema o
	// si el registro está borrado.
	Canonical []byte
	// Dropped son las columnas excluidas del tipo que «data» traía, en orden alfabético: la nube las descarta y
	// las cuenta en «records.excluded_columns_dropped». Con el serializador de AD-EL POS siempre es nil.
	Dropped []string
}

// maxDepth es el máximo de niveles de objetos y listas dentro de «data», contando a «data».
const maxDepth = 32

// CheckRecord revisa un registro como lo hace la nube y devuelve su contenido canónico:
//
//   - un tipo que solo se agrega no admite «deleted: true» ni una «version» distinta de 1;
//   - un registro borrado no necesita «data»; su «id» se revisa con la regla del tipo;
//   - las columnas prohibidas van primero (sección 9.2); después se quitan las excluidas del tipo (Dropped);
//   - cada columna conocida se valida con su tipo, las obligatorias deben venir y el «id» debe coincidir;
//   - las columnas y los tipos desconocidos se aceptan, revisando solo que no traigan contenido que no se guarda.
func CheckRecord(record *Record) Checked {
	recordType := LookupRecordType(record.Type)
	checked := Checked{Type: recordType}

	if recordType != nil && !recordType.Mutable {
		if record.Deleted {
			checked.Problem = &RecordProblem{
				Code:    ProblemAppendOnlyDeleted,
				Message: "el tipo «" + record.Type + "» solo se agrega: no admite deleted: true",
			}
			return checked
		}
		if record.Version != 1 {
			checked.Problem = &RecordProblem{
				Code:    ProblemAppendOnlyVersion,
				Message: "el tipo «" + record.Type + "» solo se agrega: su version debe ser 1",
			}
			return checked
		}
	}

	if record.Deleted {
		if recordType != nil {
			checked.Problem = recordType.checkIDFormat(record.ID)
		}
		return checked
	}

	if record.Data == nil {
		checked.Problem = &RecordProblem{Code: ProblemDataMissing, Message: "el registro no trae data"}
		return checked
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(record.Data, &fields); err != nil || fields == nil {
		checked.Problem = &RecordProblem{Code: ProblemInvalidValue, Message: "data debe ser un objeto"}
		return checked
	}
	// En orden alfabético: si hay varias columnas prohibidas, siempre se señala la misma.
	for _, name := range sortedKeys(fields) {
		if ForbiddenColumn(name) {
			checked.Problem = &RecordProblem{
				Code:    ProblemForbiddenColumn,
				Column:  name,
				Message: "la columna «" + name + "» está prohibida: nunca se envían contraseñas, PIN, llaves ni secretos",
			}
			return checked
		}
	}

	var columns []Column
	var index map[string]*Column
	if recordType != nil {
		columns = recordType.Columns
		index = recordType.byName
		checked.Dropped = recordType.excludedIn(fields)
		for _, name := range checked.Dropped {
			delete(fields, name)
		}
	}
	canonical, problem := checkObject(nil, columns, index, fields, "", 1)
	if problem != nil {
		checked.Problem = problem
		return checked
	}
	if recordType != nil {
		if problem := recordType.checkID(record.ID, fields); problem != nil {
			checked.Problem = problem
			return checked
		}
	}
	checked.Canonical = canonical
	return checked
}

// excludedIn devuelve, en orden alfabético, las columnas excluidas del tipo que trae «data» (solo las claves de primer
// nivel, con cualquier valor, también null).
func (recordType *RecordType) excludedIn(fields map[string]json.RawMessage) []string {
	var found []string
	for name := range fields {
		if recordType.excluded[name] {
			found = append(found, name)
		}
	}
	sort.Strings(found)
	return found
}

// checkIDFormat revisa el «id» de un registro borrado, que no trae «data» contra la cual compararlo.
func (recordType *RecordType) checkIDFormat(id string) *RecordProblem {
	switch recordType.ID.Kind {
	case IDFixed:
		if id != recordType.ID.Value {
			return idProblem(recordType, id)
		}
	case IDUUID:
		if !IsUUID(id) {
			return idProblem(recordType, id)
		}
	case IDColumns:
		if len(recordType.ID.Columns) == 1 {
			column := recordType.byName[recordType.ID.Columns[0]]
			if column != nil && column.Kind == KindUUID && !IsUUID(id) {
				return idProblem(recordType, id)
			}
		}
	}
	return nil
}

// checkID revisa que el «id» sea el que dice la regla de su tipo, calculado con los valores de «data».
func (recordType *RecordType) checkID(id string, fields map[string]json.RawMessage) *RecordProblem {
	switch recordType.ID.Kind {
	case IDFixed:
		if id != recordType.ID.Value {
			return idProblem(recordType, id)
		}
	case IDUUID:
		if !IsUUID(id) {
			return idProblem(recordType, id)
		}
	case IDColumns:
		parts := make([]string, 0, len(recordType.ID.Columns))
		for _, name := range recordType.ID.Columns {
			raw := fields[name]
			if text, ok := rawString(raw); ok {
				parts = append(parts, text)
			} else if number, ok := rawInteger(raw); ok {
				parts = append(parts, strconv.FormatInt(number, 10))
			} else {
				return idProblem(recordType, id)
			}
		}
		if id != strings.Join(parts, ":") {
			return idProblem(recordType, id)
		}
	}
	return nil
}

// idProblem arma el problema de un «id» que no cumple la regla de su tipo.
func idProblem(recordType *RecordType, id string) *RecordProblem {
	return &RecordProblem{
		Code:    ProblemIDMismatch,
		Column:  "id",
		Message: "el id «" + id + "» no cumple la regla del tipo «" + recordType.Name + "»",
	}
}

// checkObject valida un objeto contra una lista de columnas y agrega a dst su forma canónica. Sirve para «data» y
// para cada objeto de una lista (KindObjectList). prefix es la ruta del objeto («accounts[3].») y depth su nivel.
func checkObject(dst []byte, columns []Column, index map[string]*Column,
	fields map[string]json.RawMessage, prefix string, depth int) ([]byte, *RecordProblem) {
	for position := range columns {
		column := &columns[position]
		if column.Nullable {
			continue
		}
		raw, present := fields[column.Name]
		if !present || isJSONNull(raw) {
			return nil, &RecordProblem{
				Code:    ProblemMissingColumn,
				Column:  prefix + column.Name,
				Message: "falta la columna obligatoria «" + prefix + column.Name + "»",
			}
		}
	}

	dst = append(dst, '{')
	first := true
	for _, name := range sortedKeys(fields) {
		raw := fields[name]
		if isJSONNull(raw) {
			// Una columna en null vale lo mismo que una columna omitida.
			continue
		}
		if strings.IndexByte(name, 0) >= 0 {
			return nil, unsafeProblem(prefix+name, "el nombre de una clave trae el carácter nulo")
		}
		if !first {
			dst = append(dst, ',')
		}
		first = false
		dst = appendJSONString(dst, name)
		dst = append(dst, ':')
		var problem *RecordProblem
		if column := index[name]; column != nil {
			dst, problem = checkValue(dst, column, raw, prefix, depth)
		} else {
			dst, problem = appendCanonicalJSON(dst, raw, prefix+name, depth+1)
		}
		if problem != nil {
			return nil, problem
		}
	}
	return append(dst, '}'), nil
}

// checkValue valida el valor de una columna según su tipo y agrega a dst su forma canónica.
func checkValue(dst []byte, column *Column, raw json.RawMessage, prefix string, depth int) ([]byte, *RecordProblem) {
	path := prefix + column.Name
	switch column.Kind {
	case KindUUID:
		text, ok := rawString(raw)
		if !ok || !IsUUID(text) {
			return nil, invalidValue(path, "debe ser un UUID en minúsculas")
		}
		return appendJSONString(dst, text), nil

	case KindText:
		text, ok := rawString(raw)
		if !ok {
			return nil, invalidValue(path, "debe ser un texto")
		}
		if strings.IndexByte(text, 0) >= 0 {
			return nil, unsafeProblem(path, "el texto trae el carácter nulo")
		}
		return appendJSONString(dst, text), nil

	case KindInteger, KindSmallint, KindBigint:
		number, ok := rawInteger(raw)
		if !ok {
			return nil, invalidValue(path, "debe ser un número entero, sin punto decimal ni exponente")
		}
		if column.Kind == KindInteger && (number < -1<<31 || number > 1<<31-1) {
			return nil, invalidValue(path, "no cabe en una columna integer")
		}
		if column.Kind == KindSmallint && (number < -1<<15 || number > 1<<15-1) {
			return nil, invalidValue(path, "no cabe en una columna smallint")
		}
		return strconv.AppendInt(dst, number, 10), nil

	case KindNumeric:
		text, ok := rawString(raw)
		if !ok {
			return nil, invalidValue(path, "debe ser un texto decimal exacto, no un número JSON")
		}
		if !ValidDecimal(text, column.Precision, column.Scale) {
			return nil, invalidValue(path, "no es un decimal válido para numeric("+
				strconv.Itoa(column.Precision)+","+strconv.Itoa(column.Scale)+")")
		}
		return appendJSONString(dst, NormalizeDecimal(text, column.Scale)), nil

	case KindBoolean:
		switch string(raw) {
		case "true", "false":
			return append(dst, raw...), nil
		}
		return nil, invalidValue(path, "debe ser true o false")

	case KindTimestamp:
		text, ok := rawString(raw)
		if !ok {
			return nil, invalidValue(path, "debe ser un instante en texto")
		}
		instant, ok := ParseInstant(text)
		if !ok {
			return nil, invalidValue(path, "debe ser un instante RFC 3339 en UTC terminado en «Z»")
		}
		return appendJSONString(dst, instant.Format(time.RFC3339Nano)), nil

	case KindDate:
		text, ok := rawString(raw)
		if !ok || !ValidDate(text) {
			return nil, invalidValue(path, "debe ser una fecha AAAA-MM-DD")
		}
		return appendJSONString(dst, text), nil

	case KindTime:
		text, ok := rawString(raw)
		if !ok || !ValidTimeOfDay(text) {
			return nil, invalidValue(path, "debe ser una hora hh:mm:ss")
		}
		return appendJSONString(dst, text), nil

	case KindJSON:
		return appendCanonicalJSON(dst, raw, path, depth+1)

	case KindTextArray:
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, invalidValue(path, "debe ser una lista de textos")
		}
		dst = append(dst, '[')
		for position, item := range items {
			text, ok := rawString(item)
			if !ok {
				return nil, invalidValue(path, "debe ser una lista de textos")
			}
			if strings.IndexByte(text, 0) >= 0 {
				return nil, unsafeProblem(path, "un texto trae el carácter nulo")
			}
			if position > 0 {
				dst = append(dst, ',')
			}
			dst = appendJSONString(dst, text)
		}
		return append(dst, ']'), nil

	case KindObjectList:
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, invalidValue(path, "debe ser una lista de objetos")
		}
		index := make(map[string]*Column, len(column.Fields))
		for position := range column.Fields {
			index[column.Fields[position].Name] = &column.Fields[position]
		}
		dst = append(dst, '[')
		for position, item := range items {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(item, &fields); err != nil || fields == nil {
				return nil, invalidValue(path, "debe ser una lista de objetos")
			}
			if position > 0 {
				dst = append(dst, ',')
			}
			itemPrefix := path + "[" + strconv.Itoa(position) + "]."
			var problem *RecordProblem
			dst, problem = checkObject(dst, column.Fields, index, fields, itemPrefix, depth+2)
			if problem != nil {
				return nil, problem
			}
		}
		return append(dst, ']'), nil

	case KindDecimalMap:
		var entries map[string]json.RawMessage
		if err := json.Unmarshal(raw, &entries); err != nil || entries == nil {
			return nil, invalidValue(path, "debe ser un objeto con textos decimales")
		}
		dst = append(dst, '{')
		for position, name := range sortedKeys(entries) {
			text, ok := rawString(entries[name])
			// Una suma admite hasta 10 decimales (la mayor escala de AD-EL POS) y 30 enteros.
			if !ok || !ValidDecimal(text, 40, 10) {
				return nil, invalidValue(path+"."+name, "debe ser un texto decimal exacto")
			}
			if strings.IndexByte(name, 0) >= 0 {
				return nil, unsafeProblem(path, "el nombre de una clave trae el carácter nulo")
			}
			if position > 0 {
				dst = append(dst, ',')
			}
			dst = appendJSONString(dst, name)
			dst = append(dst, ':')
			dst = appendJSONString(dst, text)
		}
		return append(dst, '}'), nil
	}
	return nil, invalidValue(path, "tipo de columna desconocido")
}

func invalidValue(path string, message string) *RecordProblem {
	return &RecordProblem{Code: ProblemInvalidValue, Column: path, Message: "«" + path + "» " + message}
}

func unsafeProblem(path string, message string) *RecordProblem {
	return &RecordProblem{Code: ProblemUnsafeJSON, Column: path, Message: "«" + path + "»: " + message}
}

// appendCanonicalJSON agrega la forma canónica de un valor JSON cualquiera (jsonb, una columna desconocida o el
// «data» de un tipo desconocido): claves ordenadas y sin espacios. Rechaza el carácter nulo en un texto, más de 32
// niveles y los números desmedidos.
func appendCanonicalJSON(dst []byte, raw json.RawMessage, path string, depth int) ([]byte, *RecordProblem) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, invalidValue(path, "no es JSON válido")
	}
	return appendCanonicalValue(dst, value, path, depth)
}

func appendCanonicalValue(dst []byte, value any, path string, depth int) ([]byte, *RecordProblem) {
	if depth > maxDepth {
		return nil, unsafeProblem(path, "tiene más de 32 niveles")
	}
	switch typed := value.(type) {
	case nil:
		return append(dst, "null"...), nil
	case bool:
		return strconv.AppendBool(dst, typed), nil
	case json.Number:
		literal := typed.String()
		if !saneNumber(literal) {
			return nil, unsafeProblem(path, "trae un número desmedido")
		}
		return append(dst, literal...), nil
	case string:
		if strings.IndexByte(typed, 0) >= 0 {
			return nil, unsafeProblem(path, "un texto trae el carácter nulo")
		}
		return appendJSONString(dst, typed), nil
	case []any:
		dst = append(dst, '[')
		for position, item := range typed {
			if position > 0 {
				dst = append(dst, ',')
			}
			var problem *RecordProblem
			dst, problem = appendCanonicalValue(dst, item, path, depth+1)
			if problem != nil {
				return nil, problem
			}
		}
		return append(dst, ']'), nil
	case map[string]any:
		names := make([]string, 0, len(typed))
		for name := range typed {
			names = append(names, name)
		}
		sort.Strings(names)
		dst = append(dst, '{')
		for position, name := range names {
			if strings.IndexByte(name, 0) >= 0 {
				return nil, unsafeProblem(path, "el nombre de una clave trae el carácter nulo")
			}
			if position > 0 {
				dst = append(dst, ',')
			}
			dst = appendJSONString(dst, name)
			dst = append(dst, ':')
			var problem *RecordProblem
			dst, problem = appendCanonicalValue(dst, typed[name], path, depth+1)
			if problem != nil {
				return nil, problem
			}
		}
		return append(dst, '}'), nil
	}
	return nil, invalidValue(path, "no es JSON válido")
}

// saneNumber dice si un número dentro de un valor jsonb tiene un tamaño razonable: hasta 64 caracteres y un exponente
// de hasta 3 dígitos.
func saneNumber(literal string) bool {
	if len(literal) > 64 {
		return false
	}
	position := strings.IndexAny(literal, "eE")
	if position < 0 {
		return true
	}
	exponent := strings.TrimLeft(literal[position+1:], "+-")
	return len(exponent) <= 3
}

// sortedKeys devuelve las claves de un objeto en orden alfabético.
func sortedKeys(fields map[string]json.RawMessage) []string {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
