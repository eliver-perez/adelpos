// Package engine es el motor del envío a ADEL POS Cloud (etapa N1, Fase C): el estado y la época, la lectura de la
// tabla de salida por diferencia de instantáneas (flujo «live»), la carga inicial por partes (flujo «history») y la
// cola de lotes. No llama a la red ni firma (eso es del trabajo de envío, internal/cloudsync): arma los lotes, los
// guarda con su cuerpo exacto y los saca de la cola con su 200.
//
// Reglas que cumple todo el paquete (guía 4.2, 5 y 6; especificación §4):
//
//   - **Ningún candado.** No toma ninguno de los candados consultivos de AD-EL POS (7820148301–7820148311) ni el del
//     envío (7820148312, que toma el trabajo). Lee en transacciones REPEATABLE READ READ ONLY, que nunca esperan a
//     una escritura ni la hacen esperar, y escribe solo sus tablas (app.cloud_*), en transacciones cortas con un
//     tiempo de espera de candados acotado (lockTimeout): si algo las detiene, se deshacen y el ciclo siguiente lo
//     vuelve a intentar. Una venta solo toca app.cloud_outbox (el INSERT de su disparador), y el motor nunca
//     modifica un renglón de salida que una transacción abierta pueda estar escribiendo: solo borra los que su
//     instantánea ve confirmados.
//   - **Una conexión a la vez.** Ninguna operación abre una segunda transacción mientras otra sigue abierta: con el
//     pool propio de dos conexiones del trabajo (una la ocupa su candado de sesión) siempre alcanza.
//   - **Nada se pierde si el programa se detiene.** Lo leído y lo armado se guarda junto, en una sola transacción, con
//     la instantánea o la posición de la carga que le corresponde; si se detiene antes, el siguiente ciclo vuelve a
//     leer desde la misma instantánea o la misma posición. Antes de guardar se comprueba que el estado no cambió
//     desde la lectura (la época, la instantánea anterior, la secuencia y la posición de la carga): si cambió (una
//     época nueva, vincular, desvincular), lo armado se descarta sin guardar.
//   - **La época se comprueba en la misma instantánea del armado.** La semilla se lee en la instantánea con que se
//     leen los registros: un lote nunca sale con la época anterior y datos de una importación del historial que ya
//     cambió la semilla.
//   - **La memoria y la transacción de un armado tienen tope.** Un armado live arma a lo más liveRows renglones de
//     salida y liveBytes de registros: una diferencia mayor (después de una pausa larga del envío) se recorre por
//     partes (live.go; decisión N1-GF1-D1). La carga inicial arma un lote a la vez.
package engine

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/product"
)

// Records es lo que el motor necesita de los registros que arma el punto de venta (internal/cloudsync/records, Fase
// D): unit_cancellation, open_accounts, ledger_checkpoint y cuándo toca cada corte. Todas las funciones leen con la
// transacción que reciben (la del envío, REPEATABLE READ READ ONLY), sin candados ni escrituras.
type Records interface {
	// UnitCancellations arma un unit_cancellation por cada unidad cancelada de la lista; una unidad que no existe o
	// no está cancelada no produce registro.
	UnitCancellations(ctx context.Context, tx pgx.Tx, unitIDs []string) ([]contract.Record, error)
	// UnitCancellationPage lee las unidades canceladas por su llave (id > after, en orden), hasta limit, y devuelve
	// la última llave leída ("" si no hubo).
	UnitCancellationPage(ctx context.Context, tx pgx.Tx, after string, limit int) ([]contract.Record, string, error)
	// CountUnitCancellations cuenta las unidades canceladas.
	CountUnitCancellations(ctx context.Context, tx pgx.Tx) (int64, error)
	// OpenAccounts arma la foto de las cuentas abiertas (sin versión) y una huella que no depende de takenAt.
	OpenAccounts(ctx context.Context, tx pgx.Tx, takenAt time.Time) (contract.Record, string, error)
	// Checkpoint arma un ledger_checkpoint: las cuatro tablas de dinero más el conteo de cada tipo de countTypes.
	Checkpoint(ctx context.Context, tx pgx.Tx, takenAt time.Time, countTypes []string) (contract.Record, error)
	// LegacyCheckpoint arma el corte del historial anterior; ok=false si no hay historial.
	LegacyCheckpoint(ctx context.Context, tx pgx.Tx, takenAt time.Time) (contract.Record, bool, error)
	// DailyCheckpointDue dice si toca el corte diario.
	DailyCheckpointDue(ctx context.Context, tx pgx.Tx, serverID string, lastAt, now time.Time) (bool, error)
	// StartupCheckpointDue dice si toca el corte de arranque (el último tiene más de 24 horas).
	StartupCheckpointDue(lastAt, now time.Time) bool
}

// Options configura el motor.
type Options struct {
	// AppVersion es la versión del servidor que va en cada sobre (vacía: la de product.Read()).
	AppVersion string
	// Now es el reloj (nil: time.Now). Da created_at de los lotes, taken_at de las fotos y los cortes, y las horas
	// del estado.
	Now func() time.Time
	// Logger recibe los avisos del motor (nil: slog.Default()).
	Logger *slog.Logger
	// Records son los registros propios (nil: el paquete internal/cloudsync/records). Las pruebas ponen uno propio.
	Records Records
}

// LinkInfo es la vinculación que devolvió la nube al vincular (contrato 5.6).
type LinkInfo struct {
	LinkID      string
	BranchName  string
	AccountName string
	LinkedAt    time.Time
}

// Batch es un lote de la cola, tal como se guardó: su cuerpo se reenvía idéntico en cada intento.
type Batch struct {
	// ID es el renglón de la cola (app.cloud_batches.id).
	ID int64
	// Stream es contract.StreamLive o contract.StreamHistory.
	Stream   string
	Sequence int64
	BatchID  string
	Epoch    string
	// Body es el JSON exacto, sin comprimir.
	Body        []byte
	RecordCount int
	// Complete es verdadero en el lote history con complete: true.
	Complete bool
}

// Límites de los lotes (contrato 16.1).
const (
	// maxBatchBytes es el tamaño máximo del cuerpo sin comprimir de un lote de más de un registro: el límite del
	// contrato para el cuerpo tal como viaja. Así el lote cabe aunque se mandara sin gzip, y un 413 solo puede venir
	// de un límite menor en el camino (decisión N1-C-D4).
	maxBatchBytes = contract.MaxBatchBodyBytes
	// envelopeReserve es lo que se reserva para el sobre (todo menos los registros) al calcular el tamaño.
	envelopeReserve = 1024
	// recordOverhead es lo que ocupa un registro además de su tipo, su id y su data: {"type":"","id":"",
	// "version":N,"deleted":true,"data":} y la coma.
	recordOverhead = 64
	// lockTimeout es lo más que una transacción del motor espera un candado de fila o de tabla.
	lockTimeout = "5s"
	// serializationRetries son los reintentos de la transacción que fija S0 si choca con otra (40001).
	serializationRetries = 3
	// liveRowsPerBuild y liveBytesPerBuild son el tope de un armado live: 20 000 renglones de salida y 8 MiB de
	// registros (dos lotes llenos). liveStepRows son los renglones cuyos registros se leen de una vez.
	liveRowsPerBuild  = 20000
	liveBytesPerBuild = 8 << 20
	liveStepRows      = 1000
)

// limits son los límites del armado. Las pruebas los bajan para tener muchas páginas y muchos lotes con pocos datos.
type limits struct {
	// maxRecords es el máximo de registros de un lote.
	maxRecords int
	// maxBytes es el máximo del cuerpo sin comprimir de un lote de más de un registro.
	maxBytes int
	// historyRecords es el máximo de registros de datos de un lote history: deja lugar al corte del historial.
	historyRecords int
	// pagesPerTransaction es el máximo de páginas sin ningún registro (filas omitidas del historial anterior) que lee
	// una transacción de la carga inicial.
	pagesPerTransaction int
	// liveRows es el máximo de renglones de salida que arma un armado live, y liveBytes, el máximo de bytes de sus
	// registros (recordSize): una diferencia mayor se recorre por partes (decisión N1-GF1-D1). Acotan la memoria y la
	// transacción de un armado aunque la tabla de salida haya crecido sin tope durante una pausa larga.
	liveRows  int
	liveBytes int
	// liveStep son los renglones de salida cuyos registros se leen de una vez (y el máximo de «id» por consulta): lo
	// más que un armado puede pasar de liveBytes.
	liveStep int
}

func defaultLimits() limits {
	return limits{
		maxRecords:          contract.MaxRecordsPerBatch,
		maxBytes:            maxBatchBytes,
		historyRecords:      contract.MaxRecordsPerBatch - 1,
		pagesPerTransaction: 50,
		liveRows:            liveRowsPerBuild,
		liveBytes:           liveBytesPerBuild,
		liveStep:            liveStepRows,
	}
}

// Engine es el motor del envío. Sus métodos se pueden llamar desde varias rutinas: los que escriben se ordenan entre
// sí dentro del proceso, y entre procesos los ordena la comprobación del estado antes de guardar.
type Engine struct {
	pool          *pgxpool.Pool
	appVersion    string
	schemaVersion int64
	now           func() time.Time
	logger        *slog.Logger
	records       Records
	limits        limits

	// mu ordena las operaciones que escriben (armar, confirmar, dividir, vincular, épocas).
	mu sync.Mutex
	// startup es el corte de arranque pendiente de evaluarse: BuildLive(startup=true) lo pide y se evalúa en el
	// primer armado que de verdad se guarda.
	startup bool
	// rowSize es el tamaño medio de un registro de cada fuente de la carga inicial, para pedir páginas que quepan.
	rowSize map[string]int
}

// New crea el motor sobre el pool propio del envío.
func New(pool *pgxpool.Pool, options Options) *Engine {
	meta := product.Read()
	engine := &Engine{
		pool:          pool,
		appVersion:    options.AppVersion,
		schemaVersion: int64(meta.SchemaVersion),
		now:           options.Now,
		logger:        options.Logger,
		records:       options.Records,
		limits:        defaultLimits(),
		rowSize:       map[string]int{},
	}
	if engine.appVersion == "" {
		engine.appVersion = meta.Version
	}
	if engine.now == nil {
		engine.now = time.Now
	}
	if engine.logger == nil {
		engine.logger = slog.Default()
	}
	if engine.records == nil {
		engine.records = defaultRecords
	}
	return engine
}

// clock es la hora del motor, en UTC y con la precisión de PostgreSQL (microsegundos), para que lo guardado y lo
// enviado coincidan.
func (e *Engine) clock() time.Time {
	return e.now().UTC().Truncate(time.Microsecond)
}

// readTx corre fn en una transacción REPEATABLE READ READ ONLY: la instantánea del envío. No espera ni hace esperar a
// ninguna escritura.
func (e *Engine) readTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := e.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '"+lockTimeout+"'"); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// writeTx corre fn en una transacción corta READ COMMITTED que solo escribe las tablas del envío, con el tiempo de
// espera de candados acotado.
func (e *Engine) writeTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := e.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '"+lockTimeout+"'"); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// isSerializationFailure dice si una transacción REPEATABLE READ chocó con otra (40001) o hubo un interbloqueo.
func isSerializationFailure(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && (pgErr.Code == "40001" || pgErr.Code == "40P01")
}

// newUUID genera un UUID versión 4 en minúsculas (el batch_id de un lote).
func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// recordSize es lo que ocupa un registro dentro del cuerpo de un lote (el tipo y el id nunca llevan caracteres que
// se escapen: contrato 8.5).
func recordSize(record *contract.Record) int {
	return len(record.Type) + len(record.ID) + len(record.Data) + recordOverhead
}

// encodeBatch arma el cuerpo de un lote con un batch_id nuevo y comprueba su tamaño.
func (e *Engine) encodeBatch(stream string, sequence int64, epoch string, createdAt time.Time, history *contract.History,
	records []contract.Record) (string, []byte, error) {
	batchID := newUUID()
	body, err := contract.EncodeBatch(contract.Batch{
		BatchID:          batchID,
		DataEpoch:        epoch,
		Stream:           stream,
		Sequence:         sequence,
		CreatedAt:        createdAt,
		AppVersion:       e.appVersion,
		POSSchemaVersion: e.schemaVersion,
		History:          history,
		Records:          records,
	})
	if err != nil {
		return "", nil, err
	}
	if (len(records) > 1 && len(body) > e.limits.maxBytes) || len(body) > contract.MaxDecompressedBatchBytes {
		return "", nil, fmt.Errorf("el lote %s %d mide %d bytes con %d registros", stream, sequence, len(body), len(records))
	}
	return batchID, body, nil
}
