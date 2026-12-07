package contract

// El único código que escribe «data» (contrato, sección 2.4; guía 4.3, cambio C16). Lo usan el serializador de las
// tablas (serializer.go), con los valores que lee de PostgreSQL, y EncodeData, con los valores que arma el envío para
// los tres tipos propios (unit_cancellation, open_accounts y ledger_checkpoint). En los dos casos:
//
//   - «data» lleva exactamente las columnas de su tipo (Columns), en su orden, y ninguna otra: es la lista blanca;
//   - cada valor va con el formato de su columna: importes como texto decimal completo a la escala de la columna,
//     instantes en UTC con seis decimales y «Z», fechas «AAAA-MM-DD», horas «hh:mm:ss», jsonb tal cual (compacto);
//   - un valor se escribe tal como es: si la base guardara algo que el contrato no admite (un «NaN» o un instante
//     «infinity»), viaja así y la nube manda ese registro a cuarentena sin detener el envío (sección 8.6). Los
//     errores son solo del programa: una columna de más o de menos, o un valor de Go que no corresponde a la columna.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// verbatim es un texto que se escribe tal cual en una columna de instante o fecha, porque PostgreSQL guarda un valor
// que el contrato no admite (por ejemplo «infinity»). El registro irá a cuarentena en la nube.
type verbatim string

// EncodeData arma «data» de un registro de este tipo a partir de valores de Go, con los formatos del contrato. values
// debe traer **todas** las columnas del tipo y ninguna otra (nil para null). Por columna se admite:
//
//   - uuid y text: string (el uuid en minúsculas);
//   - integer, smallint y bigint: int, int16, int32 o int64;
//   - numeric: decimal.Decimal (se escribe a la escala de la columna, con StringFixed) o el texto decimal exacto;
//   - boolean: bool;
//   - timestamptz: time.Time (se escribe en UTC con seis decimales y «Z»);
//   - date: time.Time (su fecha) o el texto «AAAA-MM-DD»; time: el texto «hh:mm:ss»;
//   - jsonb: json.RawMessage o []byte con JSON válido (se compacta sin cambiar su contenido);
//   - text[]: []string;
//   - object_list (open_accounts.accounts, ledger_checkpoint.tables): []map[string]any, cada objeto con todos sus
//     campos y ninguno más;
//   - decimal_map (las sumas de un corte): map[string]string con textos decimales, o map[string]decimal.Decimal.
//
// También se admite un puntero a cualquiera de esos valores (nil es null). El resultado es determinista: los mismos
// valores dan siempre los mismos bytes.
func (recordType *RecordType) EncodeData(values map[string]any) (json.RawMessage, error) {
	data, err := encodeObject(nil, recordType.Columns, recordType.byName, values)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", recordType.Name, err)
	}
	return data, nil
}

// RecordID calcula el «id» de un registro con la regla de su tipo y los valores de EncodeData: el fijo, o los valores
// de sus columnas unidos con «:». En ledger_checkpoint (IDUUID) el «id» lo genera quien arma el corte: devuelve un
// error.
func (recordType *RecordType) RecordID(values map[string]any) (string, error) {
	switch recordType.ID.Kind {
	case IDFixed:
		return recordType.ID.Value, nil
	case IDColumns:
		parts := make([]string, len(recordType.ID.Columns))
		for position, name := range recordType.ID.Columns {
			part, err := idPart(recordType.byName[name], values[name])
			if err != nil {
				return "", fmt.Errorf("%s: %w", recordType.Name, err)
			}
			parts[position] = part
		}
		id := strings.Join(parts, ":")
		if !ValidRecordID(id) {
			return "", fmt.Errorf("%s: el id %q no cumple el formato del contrato", recordType.Name, id)
		}
		return id, nil
	}
	return "", fmt.Errorf("%s: el id es un UUID propio del registro; lo da quien lo arma", recordType.Name)
}

// idPart es el texto de una columna del identificador: el uuid o el texto tal cual, el entero en decimal.
func idPart(column *Column, value any) (string, error) {
	value = dereference(value)
	switch typed := value.(type) {
	case string:
		if typed == "" {
			return "", fmt.Errorf("la columna %s del id está vacía", column.Name)
		}
		return typed, nil
	case int:
		return strconv.FormatInt(int64(typed), 10), nil
	case int16:
		return strconv.FormatInt(int64(typed), 10), nil
	case int32:
		return strconv.FormatInt(int64(typed), 10), nil
	case int64:
		return strconv.FormatInt(typed, 10), nil
	case nil:
		return "", fmt.Errorf("la columna %s del id viene en null", column.Name)
	}
	return "", fmt.Errorf("la columna %s del id tiene un valor de tipo %T", column.Name, value)
}

// encodeObject agrega a dst un objeto con exactamente las columnas de la lista, en su orden.
func encodeObject(dst []byte, columns []Column, index map[string]*Column, values map[string]any) ([]byte, error) {
	if len(values) != len(columns) {
		for name := range values {
			if index[name] == nil {
				return nil, fmt.Errorf("la columna %q no viaja en este registro", name)
			}
		}
	}
	dst = append(dst, '{')
	for position := range columns {
		column := &columns[position]
		value, present := values[column.Name]
		if !present {
			return nil, fmt.Errorf("falta la columna %s (nil para null)", column.Name)
		}
		if position > 0 {
			dst = append(dst, ',')
		}
		dst = appendJSONString(dst, column.Name)
		dst = append(dst, ':')
		var err error
		dst, err = appendValue(dst, column, value)
		if err != nil {
			return nil, err
		}
	}
	return append(dst, '}'), nil
}

// appendValue agrega a dst el valor de una columna con el formato de su tipo (sección 2.4).
func appendValue(dst []byte, column *Column, value any) ([]byte, error) {
	value = dereference(value)
	if value == nil {
		return append(dst, "null"...), nil
	}
	switch column.Kind {
	case KindUUID, KindText:
		if text, ok := value.(string); ok {
			return appendJSONString(dst, text), nil
		}

	case KindInteger, KindSmallint, KindBigint:
		switch typed := value.(type) {
		case int:
			return strconv.AppendInt(dst, int64(typed), 10), nil
		case int16:
			return strconv.AppendInt(dst, int64(typed), 10), nil
		case int32:
			return strconv.AppendInt(dst, int64(typed), 10), nil
		case int64:
			return strconv.AppendInt(dst, typed, 10), nil
		}

	case KindNumeric:
		switch typed := value.(type) {
		case decimal.Decimal:
			return appendJSONString(dst, typed.StringFixed(int32(column.Scale))), nil
		case string:
			return appendJSONString(dst, completeDecimal(typed, column.Precision, column.Scale)), nil
		}

	case KindBoolean:
		if flag, ok := value.(bool); ok {
			return strconv.AppendBool(dst, flag), nil
		}

	case KindTimestamp:
		switch typed := value.(type) {
		case time.Time:
			return appendJSONString(dst, FormatInstant(typed)), nil
		case verbatim:
			return appendJSONString(dst, string(typed)), nil
		}

	case KindDate:
		switch typed := value.(type) {
		case time.Time:
			return appendJSONString(dst, typed.Format(dateLayout)), nil
		case string:
			return appendJSONString(dst, typed), nil
		case verbatim:
			return appendJSONString(dst, string(typed)), nil
		}

	case KindTime:
		if text, ok := value.(string); ok {
			return appendJSONString(dst, text), nil
		}

	case KindJSON:
		var raw []byte
		switch typed := value.(type) {
		case json.RawMessage:
			raw = typed
		case []byte:
			raw = typed
		}
		if raw != nil {
			return appendCompactJSON(dst, column.Name, raw)
		}

	case KindTextArray:
		switch typed := value.(type) {
		case []string:
			dst = append(dst, '[')
			for position, text := range typed {
				if position > 0 {
					dst = append(dst, ',')
				}
				dst = appendJSONString(dst, text)
			}
			return append(dst, ']'), nil
		case []*string:
			dst = append(dst, '[')
			for position, text := range typed {
				if position > 0 {
					dst = append(dst, ',')
				}
				if text == nil {
					dst = append(dst, "null"...)
				} else {
					dst = appendJSONString(dst, *text)
				}
			}
			return append(dst, ']'), nil
		}

	case KindObjectList:
		if items, ok := value.([]map[string]any); ok {
			index := make(map[string]*Column, len(column.Fields))
			for position := range column.Fields {
				index[column.Fields[position].Name] = &column.Fields[position]
			}
			dst = append(dst, '[')
			for position, item := range items {
				if position > 0 {
					dst = append(dst, ',')
				}
				var err error
				dst, err = encodeObject(dst, column.Fields, index, item)
				if err != nil {
					return nil, fmt.Errorf("%s[%d]: %w", column.Name, position, err)
				}
			}
			return append(dst, ']'), nil
		}

	case KindDecimalMap:
		return appendDecimalMap(dst, column.Name, value)
	}
	return nil, fmt.Errorf("la columna %s (%s) no admite un valor de tipo %T", column.Name, column.Kind, value)
}

// completeDecimal escribe un decimal leído como texto con todos los decimales de su columna («12.5» → «12.50»). Un
// texto que no es un decimal válido para la columna (por ejemplo «NaN») se deja tal cual: la nube lo pondrá en
// cuarentena.
func completeDecimal(text string, precision int, scale int) string {
	if !ValidDecimal(text, precision, scale) {
		return text
	}
	return NormalizeDecimal(text, scale)
}

// appendCompactJSON agrega un valor JSON sin espacios, sin cambiar sus claves, su orden ni sus números.
func appendCompactJSON(dst []byte, name string, raw []byte) ([]byte, error) {
	var compacted bytes.Buffer
	compacted.Grow(len(raw))
	if err := json.Compact(&compacted, raw); err != nil {
		return nil, fmt.Errorf("la columna %s no trae JSON válido", name)
	}
	return append(dst, compacted.Bytes()...), nil
}

// appendDecimalMap agrega un objeto de sumas, con las claves en orden alfabético.
func appendDecimalMap(dst []byte, name string, value any) ([]byte, error) {
	entries := map[string]string{}
	switch typed := value.(type) {
	case map[string]string:
		for key, text := range typed {
			entries[key] = text
		}
	case map[string]decimal.Decimal:
		for key, amount := range typed {
			entries[key] = amount.String()
		}
	default:
		return nil, fmt.Errorf("la columna %s (decimal_map) no admite un valor de tipo %T", name, value)
	}
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	dst = append(dst, '{')
	for position, key := range keys {
		if position > 0 {
			dst = append(dst, ',')
		}
		dst = appendJSONString(dst, key)
		dst = append(dst, ':')
		dst = appendJSONString(dst, entries[key])
	}
	return append(dst, '}'), nil
}

// dereference quita un puntero a los valores admitidos: un puntero nil es null.
func dereference(value any) any {
	switch typed := value.(type) {
	case *string:
		if typed == nil {
			return nil
		}
		return *typed
	case *int64:
		if typed == nil {
			return nil
		}
		return *typed
	case *int32:
		if typed == nil {
			return nil
		}
		return *typed
	case *int:
		if typed == nil {
			return nil
		}
		return *typed
	case *bool:
		if typed == nil {
			return nil
		}
		return *typed
	case *time.Time:
		if typed == nil {
			return nil
		}
		return *typed
	case *decimal.Decimal:
		if typed == nil {
			return nil
		}
		return *typed
	case json.RawMessage:
		if typed == nil {
			return nil
		}
		return typed
	case []byte:
		if typed == nil {
			return nil
		}
		return typed
	}
	return value
}

// errNoQuery se devuelve al leer de la base un tipo que no copia una tabla.
var errNoQuery = errors.New("el tipo no copia una tabla de AD-EL POS")
