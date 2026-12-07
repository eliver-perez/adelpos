package contract

// Los tipos de registro del contrato (secciones 9 y 10), leídos de la copia embebida de record-types.json.
// scripts/sync-metadata.mjs la copia byte por byte desde contracts/nube/v1/schemas/ (go:embed no lee fuera de
// backend/), y embed_test.go comprueba que siga igual a la del contrato.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed record-types.json
var recordTypesJSON []byte

// Kind es el tipo de una columna, con el nombre que usa record-types.json (el de PostgreSQL).
type Kind string

// Tipos de columna. Los doce primeros son tipos de PostgreSQL de las tablas de AD-EL POS; los dos últimos solo
// aparecen en los registros que arma el punto de venta (open_accounts y ledger_checkpoint).
const (
	// KindUUID viaja como texto, en minúsculas.
	KindUUID Kind = "uuid"
	// KindText viaja como texto.
	KindText Kind = "text"
	// KindInteger viaja como número entero JSON, de −2^31 a 2^31 − 1.
	KindInteger Kind = "integer"
	// KindBigint viaja como número entero JSON, de −(2^53 − 1) a 2^53 − 1.
	KindBigint Kind = "bigint"
	// KindSmallint viaja como número entero JSON, de −32768 a 32767.
	KindSmallint Kind = "smallint"
	// KindNumeric viaja como texto decimal exacto, con la precisión y la escala de su columna.
	KindNumeric Kind = "numeric"
	// KindBoolean viaja como true o false.
	KindBoolean Kind = "boolean"
	// KindTimestamp (timestamp with time zone) viaja como instante en UTC terminado en «Z».
	KindTimestamp Kind = "timestamptz"
	// KindDate viaja como «AAAA-MM-DD».
	KindDate Kind = "date"
	// KindTime (time without time zone) viaja como «hh:mm:ss».
	KindTime Kind = "time"
	// KindJSON (jsonb) viaja como el valor JSON tal cual.
	KindJSON Kind = "jsonb"
	// KindTextArray (text[]) viaja como lista de textos.
	KindTextArray Kind = "text[]"
	// KindObjectList es una lista de objetos, cada uno con los campos de Column.Fields.
	KindObjectList Kind = "object_list"
	// KindDecimalMap es un objeto cuyos valores son textos decimales exactos (las sumas de un corte de control).
	KindDecimalMap Kind = "decimal_map"
)

// Formas de la regla del identificador de un tipo (IDRule.Kind).
const (
	// IDFixed: el «id» es siempre el mismo texto (IDRule.Value).
	IDFixed = "fixed"
	// IDColumns: el «id» es el valor de una columna, o los de varias unidos con «:».
	IDColumns = "columns"
	// IDUUID: el «id» es un UUID propio del registro, que no está en «data» (ledger_checkpoint).
	IDUUID = "uuid"
)

// Formas de la lista de columnas de un tipo respecto a su tabla (RecordType.ColumnsRule).
const (
	// ColumnsAll: todas las columnas de la tabla.
	ColumnsAll = "all"
	// ColumnsAllExcept: todas, salvo las de Excluded.
	ColumnsAllExcept = "all_except"
	// ColumnsOnly: solo las listadas en el contrato.
	ColumnsOnly = "only"
	// ColumnsContract: el tipo no copia una tabla; sus campos los define el contrato.
	ColumnsContract = "contract"
)

// Los tres tipos que arma el punto de venta (contrato, sección 10). No copian una tabla.
const (
	// TypeUnitCancellation es una unidad cancelada; su «id» es el de la unidad.
	TypeUnitCancellation = "unit_cancellation"
	// TypeOpenAccounts es la foto de las cuentas abiertas; su «id» es siempre OpenAccountsID.
	TypeOpenAccounts = "open_accounts"
	// TypeLedgerCheckpoint es un corte de control; su «id» es un UUID propio.
	TypeLedgerCheckpoint = "ledger_checkpoint"
)

// OpenAccountsID es el «id» fijo de open_accounts: cada foto reemplaza a la anterior.
const OpenAccountsID = "current"

// Column describe una columna de un tipo de registro.
type Column struct {
	// Name es el nombre de la columna, el mismo que en la tabla de AD-EL POS.
	Name string
	// Kind es su tipo.
	Kind Kind
	// Precision y Scale son los de numeric(Precision, Scale). Solo aplican a KindNumeric.
	Precision int
	Scale     int
	// Nullable dice si admite null. Una columna que no lo admite es obligatoria.
	Nullable bool
	// Fields son los campos de cada objeto de la lista. Solo aplica a KindObjectList.
	Fields []Column
}

// IDRule dice cuál es el «id» de los registros de un tipo.
type IDRule struct {
	// Kind es IDFixed, IDColumns o IDUUID.
	Kind string
	// Value es el identificador fijo (IDFixed).
	Value string
	// Columns son las columnas que forman el identificador, en orden (IDColumns). Sus valores se unen con «:».
	Columns []string
}

// RecordType describe un tipo de registro del contrato.
type RecordType struct {
	// Name es el nombre del tipo: el de su tabla de AD-EL POS, sin «app.».
	Name string
	// Group es el grupo del contrato: configuration, catalog, operation, inventory, legacy o assembled.
	Group string
	// Table es la tabla de AD-EL POS que copia (en el esquema app), o vacío en los tres que arma el punto de venta.
	Table string
	// Mutable es verdadero si el tipo «cambia» y falso si «solo se agrega» (contrato, sección 8.5).
	Mutable bool
	// ID es la regla de su identificador.
	ID IDRule
	// Migrations son las migraciones de AD-EL POS que definen su tabla.
	Migrations []string
	// ColumnsRule dice cómo se escogieron sus columnas: ColumnsAll, ColumnsAllExcept, ColumnsOnly o ColumnsContract.
	ColumnsRule string
	// Excluded son las columnas de su tabla que no viajan nunca (contrato, sección 8.6).
	Excluded []string
	// Columns son las columnas que viajan en «data», en el orden del contrato. Es la lista blanca del serializador.
	Columns []Column

	// byName ubica cada columna por su nombre, y excluded marca las excluidas. Se llenan al cargar el paquete.
	byName   map[string]*Column
	excluded map[string]bool
	// query son las consultas del tipo, armadas una sola vez (serializer.go). Nil en los tipos que no copian una
	// tabla.
	query *tableQuery
}

// Column busca una columna del tipo por su nombre. Devuelve nil si no es una de las que viajan.
func (recordType *RecordType) Column(name string) *Column {
	return recordType.byName[name]
}

// IsExcluded dice si una columna de la tabla está en la lista de excluidas del tipo.
func (recordType *RecordType) IsExcluded(name string) bool {
	return recordType.excluded[name]
}

// CopiesTable dice si el tipo copia una tabla de AD-EL POS (los 52 de la sección 9). Los tres de la sección 10 no.
func (recordType *RecordType) CopiesTable() bool {
	return recordType.Table != ""
}

// ColumnNames devuelve los nombres de las columnas que viajan, en el orden del contrato.
func (recordType *RecordType) ColumnNames() []string {
	names := make([]string, len(recordType.Columns))
	for position := range recordType.Columns {
		names[position] = recordType.Columns[position].Name
	}
	return names
}

// recordTypes son todos los tipos, en el orden del contrato, y recordTypesByName los ubica por su nombre.
var (
	recordTypes       []*RecordType
	recordTypesByName map[string]*RecordType
	forbiddenExact    []string
	forbiddenContains []string
)

// RecordTypes devuelve todos los tipos de registro del contrato (55), en el orden del contrato.
func RecordTypes() []*RecordType {
	return append([]*RecordType(nil), recordTypes...)
}

// TableRecordTypes devuelve los tipos que copian una tabla de AD-EL POS (52), en el orden del contrato.
func TableRecordTypes() []*RecordType {
	var result []*RecordType
	for _, recordType := range recordTypes {
		if recordType.CopiesTable() {
			result = append(result, recordType)
		}
	}
	return result
}

// LookupRecordType busca un tipo por su nombre. Devuelve nil si el contrato no lo conoce.
func LookupRecordType(name string) *RecordType {
	return recordTypesByName[name]
}

// ForbiddenColumn dice si un nombre de columna está prohibido en «data», en cualquier tipo (contrato, sección 9.2):
// contraseñas, PIN, hashes de secretos, llaves y tokens. Se compara sin distinguir mayúsculas.
func ForbiddenColumn(name string) bool {
	lower := strings.ToLower(name)
	for _, exact := range forbiddenExact {
		if lower == exact {
			return true
		}
	}
	for _, fragment := range forbiddenContains {
		if strings.Contains(lower, fragment) {
			return true
		}
	}
	return false
}

// Forma de record-types.json, solo con lo que usa el paquete.
type recordTypesFile struct {
	ContractVersion  string `json:"contract_version"`
	ForbiddenColumns struct {
		Exact    []string `json:"exact"`
		Contains []string `json:"contains"`
	} `json:"forbidden_columns"`
	Types []struct {
		Name    string  `json:"name"`
		Group   string  `json:"group"`
		Table   *string `json:"table"`
		Mutable bool    `json:"mutable"`
		ID      struct {
			Kind    string   `json:"kind"`
			Value   string   `json:"value"`
			Columns []string `json:"columns"`
		} `json:"id"`
		Migrations  []string     `json:"migrations"`
		ColumnsRule string       `json:"columns_rule"`
		Excluded    []string     `json:"excluded"`
		Columns     []fileColumn `json:"columns"`
	} `json:"types"`
}

type fileColumn struct {
	Name      string       `json:"name"`
	Type      string       `json:"type"`
	Precision int          `json:"precision"`
	Scale     int          `json:"scale"`
	Nullable  bool         `json:"nullable"`
	Fields    []fileColumn `json:"fields"`
}

func init() {
	if err := loadRecordTypes(recordTypesJSON); err != nil {
		// La copia embebida es parte del programa: si no se puede leer, el binario está mal armado.
		panic("contract: record-types.json embebido inválido: " + err.Error())
	}
}

// loadRecordTypes lee record-types.json, comprueba su forma y arma los índices y las consultas de cada tipo.
func loadRecordTypes(raw []byte) error {
	var file recordTypesFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return err
	}
	if file.ContractVersion != ContractVersion {
		return fmt.Errorf("contract_version %q, se esperaba %q", file.ContractVersion, ContractVersion)
	}
	if len(file.ForbiddenColumns.Exact) == 0 || len(file.ForbiddenColumns.Contains) == 0 {
		return fmt.Errorf("faltan las columnas prohibidas")
	}
	forbiddenExact = file.ForbiddenColumns.Exact
	forbiddenContains = file.ForbiddenColumns.Contains
	recordTypes = nil
	recordTypesByName = map[string]*RecordType{}
	for _, item := range file.Types {
		recordType := &RecordType{
			Name:        item.Name,
			Group:       item.Group,
			Mutable:     item.Mutable,
			ID:          IDRule{Kind: item.ID.Kind, Value: item.ID.Value, Columns: item.ID.Columns},
			Migrations:  item.Migrations,
			ColumnsRule: item.ColumnsRule,
			Excluded:    item.Excluded,
		}
		if item.Table != nil {
			recordType.Table = *item.Table
		}
		columns, err := convertColumns(item.Columns)
		if err != nil {
			return fmt.Errorf("%s: %w", item.Name, err)
		}
		recordType.Columns = columns
		if err := indexRecordType(recordType); err != nil {
			return fmt.Errorf("%s: %w", item.Name, err)
		}
		if recordTypesByName[recordType.Name] != nil {
			return fmt.Errorf("el tipo %s está repetido", recordType.Name)
		}
		recordTypes = append(recordTypes, recordType)
		recordTypesByName[recordType.Name] = recordType
	}
	for _, recordType := range recordTypes {
		if recordType.CopiesTable() {
			query, err := buildTableQuery(recordType)
			if err != nil {
				return fmt.Errorf("%s: %w", recordType.Name, err)
			}
			recordType.query = query
		}
	}
	return nil
}

// convertColumns pasa las columnas del archivo a Column y comprueba que cada tipo sea uno de los conocidos.
func convertColumns(items []fileColumn) ([]Column, error) {
	columns := make([]Column, len(items))
	for position, item := range items {
		column := Column{
			Name:      item.Name,
			Kind:      Kind(item.Type),
			Precision: item.Precision,
			Scale:     item.Scale,
			Nullable:  item.Nullable,
		}
		switch column.Kind {
		case KindUUID, KindText, KindInteger, KindBigint, KindSmallint, KindBoolean, KindTimestamp, KindDate,
			KindTime, KindJSON, KindTextArray, KindDecimalMap:
		case KindNumeric:
			if column.Precision < 1 || column.Scale < 0 || column.Scale > column.Precision {
				return nil, fmt.Errorf("la columna %s no tiene una precisión y escala válidas", item.Name)
			}
		case KindObjectList:
			fields, err := convertColumns(item.Fields)
			if err != nil {
				return nil, err
			}
			if len(fields) == 0 {
				return nil, fmt.Errorf("la lista %s no tiene campos", item.Name)
			}
			column.Fields = fields
		default:
			return nil, fmt.Errorf("la columna %s tiene un tipo desconocido %q", item.Name, item.Type)
		}
		if !validIdentifier(column.Name) {
			return nil, fmt.Errorf("el nombre de columna %q no es válido", item.Name)
		}
		columns[position] = column
	}
	return columns, nil
}

// indexRecordType arma los índices del tipo y comprueba que su regla de identificador y sus listas sean coherentes:
// ninguna columna repetida, ninguna excluida que también viaje, ninguna columna prohibida entre las que viajan.
func indexRecordType(recordType *RecordType) error {
	recordType.byName = make(map[string]*Column, len(recordType.Columns))
	for position := range recordType.Columns {
		column := &recordType.Columns[position]
		if recordType.byName[column.Name] != nil {
			return fmt.Errorf("la columna %s está repetida", column.Name)
		}
		if ForbiddenColumn(column.Name) {
			return fmt.Errorf("la columna %s está prohibida y no puede viajar", column.Name)
		}
		recordType.byName[column.Name] = column
	}
	recordType.excluded = make(map[string]bool, len(recordType.Excluded))
	for _, name := range recordType.Excluded {
		if recordType.byName[name] != nil {
			return fmt.Errorf("la columna %s está en las que viajan y en las excluidas", name)
		}
		recordType.excluded[name] = true
	}
	switch recordType.ID.Kind {
	case IDFixed:
		if !ValidRecordID(recordType.ID.Value) {
			return fmt.Errorf("el identificador fijo %q no es válido", recordType.ID.Value)
		}
	case IDUUID:
	case IDColumns:
		if len(recordType.ID.Columns) == 0 {
			return fmt.Errorf("la regla del identificador no tiene columnas")
		}
		for _, name := range recordType.ID.Columns {
			column := recordType.byName[name]
			if column == nil || column.Nullable {
				return fmt.Errorf("la columna %s del identificador no viaja o admite null", name)
			}
			switch column.Kind {
			case KindUUID, KindText, KindInteger, KindBigint, KindSmallint:
			default:
				return fmt.Errorf("la columna %s del identificador no es uuid, texto ni entero", name)
			}
		}
	default:
		return fmt.Errorf("regla de identificador desconocida %q", recordType.ID.Kind)
	}
	if recordType.Table != "" && !validIdentifier(recordType.Table) {
		return fmt.Errorf("el nombre de tabla %q no es válido", recordType.Table)
	}
	if !ValidRecordTypeName(recordType.Name) {
		return fmt.Errorf("el nombre del tipo no es válido")
	}
	return nil
}

// validIdentifier dice si un nombre de tabla o de columna es un identificador simple de PostgreSQL: minúsculas,
// dígitos y guiones bajos, empezando con una letra. El serializador los escribe entre comillas dobles; con esta
// regla, ningún nombre del archivo puede alterar una consulta.
func validIdentifier(name string) bool {
	if name == "" || len(name) > 63 || name[0] < 'a' || name[0] > 'z' {
		return false
	}
	for position := 0; position < len(name); position++ {
		char := name[position]
		if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '_' {
			return false
		}
	}
	return true
}
