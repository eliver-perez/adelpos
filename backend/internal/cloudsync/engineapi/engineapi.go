// Package engineapi es la interfaz del motor del envío a ADEL POS Cloud (internal/cloudsync/engine, Fase C) con las
// firmas que fijó el coordinador para las fases C, D y E de la etapa N1, y sus tipos. Vive aparte, sin depender de nada
// del envío, para que el trabajo de envío (internal/cloudsync) y el motor simulado de las pruebas
// (internal/cloudsync/cloudsynctest) la compartan sin ciclos. Conectar el motor real es un adaptador pequeño que traduce
// engine.State, engine.Batch y engine.LinkInfo a estos tipos (los campos son los mismos), o que el motor los use
// directamente.
package engineapi

import (
	"context"
	"time"
)

// Engine es el motor: el estado, la época, la lectura por diferencia de instantáneas, la carga inicial y la cola de
// lotes. No llama a la red ni firma: eso es del trabajo de envío (internal/cloudsync).
type Engine interface {
	// State es lo que necesitan el trabajo y las rutas.
	State(ctx context.Context) (State, error)
	// Link guarda la vinculación y la dirección, y empieza la primera época de esa vinculación: S0, vaciar la salida,
	// secuencias en 1 y la carga inicial desde cero. legacyComplete es data.legacy_batches_complete de la respuesta y
	// cloudEpoch, data.epoch (vacío si no viene): si la época calculada es esa (el mismo par vuelve a su sucursal y la
	// nube conserva sus secuencias), la época empieza con una semilla nueva en la misma operación (contrato 5.7), sin
	// ningún momento intermedio con la época de la nube y las secuencias en 1. newEpoch dice si fue así.
	Link(ctx context.Context, baseURL string, link LinkInfo, legacyComplete []string, cloudEpoch string) (newEpoch bool, err error)
	// Unlink borra la vinculación, descarta los lotes pendientes y vacía la salida.
	Unlink(ctx context.Context) error
	// SetLegacyComplete guarda data.legacy_batches_complete de la última respuesta (para la carga inicial).
	SetLegacyComplete(ctx context.Context, ids []string) error
	// CheckEpoch calcula la época y, si no es la guardada, empieza la nueva. Al arrancar y antes de armar lotes.
	CheckEpoch(ctx context.Context) (changed bool, err error)
	// NewEpoch empieza una época nueva a propósito (sequence_gap sin los lotes que faltan, o por indicación de soporte).
	NewEpoch(ctx context.Context, reason string) error
	// PurgeUnlinked vacía la tabla de salida mientras no hay vinculación (sugerencia 2).
	PurgeUnlinked(ctx context.Context) error
	// BuildLive, si no hay lotes live pendientes, arma los de la diferencia de instantáneas (con open_accounts y el
	// corte que toque). startup es el primer ciclo después de arrancar (el corte de arranque).
	BuildLive(ctx context.Context, serverID string, startup bool) (int, error)
	// BuildHistory, si la carga no terminó y no hay lote history pendiente, arma la siguiente página (verdadero si armó
	// un lote).
	BuildHistory(ctx context.Context) (bool, error)
	// Pending es el lote pendiente más antiguo de ese flujo en la época vigente (nil si no hay).
	Pending(ctx context.Context, stream string) (*Batch, error)
	// Accepted, con el 200: borra los renglones de salida del lote y el lote; si era complete, cierra la carga.
	Accepted(ctx context.Context, batch *Batch) error
	// Split divide un lote rechazado con payload_too_large en dos lotes nuevos con esa secuencia y la siguiente.
	Split(ctx context.Context, batch *Batch) error
}

// State es el estado del motor (engine.State).
type State struct {
	// Linked: hay una vinculación guardada; CloudURL es su dirección base (termina en /api/v1).
	Linked   bool
	CloudURL string
	Link     LinkInfo
	// Epoch es la época vigente (vacía hasta el primer cálculo).
	Epoch string
	// LiveNextSequence y HistoryNextSequence son la siguiente secuencia de cada flujo.
	LiveNextSequence    int64
	HistoryNextSequence int64
	// El avance de la carga inicial de la época: enviados, el total calculado y si ya se cerró (el 200 del lote con
	// complete: true). HistoryStarted dice que hay una carga en curso o terminada.
	HistoryStarted  bool
	HistorySent     int64
	HistoryTotal    int64
	HistoryComplete bool
	// PendingLive y PendingHistory son los lotes pendientes de cada flujo en la época vigente.
	PendingLive    int
	PendingHistory int
	// LastCheckpointAt es el último corte de control (cero si nunca).
	LastCheckpointAt time.Time
	// OldestTransactionAt es el inicio de la transacción abierta más vieja de la base que escribe (cero si no hay
	// ninguna): una transacción larga retrasa sus propios renglones de salida, y el estado lo avisa.
	OldestTransactionAt time.Time
	// LastAcceptedAt es el último 200 de un lote según el motor; OutboxRows, los renglones de la tabla de salida que
	// esperan; EpochStartedAt y EpochReason, cuándo y por qué empezó la época vigente.
	LastAcceptedAt time.Time
	OutboxRows     int64
	EpochStartedAt time.Time
	EpochReason    string
	// LiveBacklog: el motor recorre por partes una diferencia grande (después de una pausa larga); quedan cambios por
	// armar aunque no haya lotes live pendientes, así que el trabajo vuelve a armar en cuanto salen los de la parte.
	LiveBacklog bool
}

// LinkInfo es la vinculación que devolvió la nube (engine.LinkInfo).
type LinkInfo struct {
	LinkID      string
	BranchName  string
	AccountName string
	LinkedAt    time.Time
}

// Batch es un lote de la cola (engine.Batch).
type Batch struct {
	// ID es el renglón de la cola.
	ID int64
	// Stream es «live» o «history».
	Stream   string
	Sequence int64
	BatchID  string
	Epoch    string
	// Body es el JSON exacto, sin comprimir: se reenvía idéntico.
	Body        []byte
	RecordCount int
	// Complete: un lote history con complete: true.
	Complete bool
}
