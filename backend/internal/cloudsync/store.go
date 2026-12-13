package cloudsync

// El estado propio del trabajo de envío (las columnas de la sección «Fase E» de la 0033, de la sección «Fase A» de la
// 0034 y, aparte, de la sección «Fase B» de la 0035 en app.cloud_state): la última respuesta de la nube, el último error, la pausa con su motivo y la espera
// creciente, lo que dejó de enviarse, lo último que dijo la nube, la entrega de la licencia y el último corte de
// control comparado (etapa N2, N2-D3). El resto de la fila (la vinculación, la época, las secuencias, la carga inicial y
// la «Última sincronización», last_accepted_at) es del motor. Vive en la base, como el del motor: al restaurar un
// respaldo vuelve el de entonces.

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// syncState son las columnas de la sección «Fase E».
type syncState struct {
	// LastContactAt es la última respuesta 200 de la nube a cualquier llamada. La «Última sincronización» (el último lote
	// con 200) es last_accepted_at del motor (EngineState.LastAcceptedAt), que la escribe al confirmar el lote.
	LastContactAt *time.Time
	// LastError es el último error de la nube o del envío: su código, el texto que mandó la nube (ya para mostrarse) y
	// cuándo pasó.
	LastErrorCode    string
	LastErrorMessage string
	LastErrorAt      *time.Time
	// PausedUntil y PauseReason: el envío espera hasta esa hora (espera creciente, Retry-After, una hora con
	// cloud_inactive o account_suspended). RetryAttempts cuenta las fallas seguidas de la espera creciente.
	PausedUntil   *time.Time
	PauseReason   string
	RetryAttempts int
	// StoppedCode: dejó de enviar del todo (installation_not_linked, installation_unlinked o epoch_superseded) hasta
	// que alguien actúe (vincular otra vez, desconectar o soporte).
	StoppedCode string
	// LiveStoppedCode y HistoryStoppedCode: ese flujo está detenido (sequence_conflict o batch_id_conflict) hasta una
	// época nueva; StoppedEpoch es la época en que se detuvo (con otra, ya no aplica, la empiece quien la empiece).
	LiveStoppedCode    string
	HistoryStoppedCode string
	StoppedEpoch       string
	// Cloud es el objeto «cloud» de la última respuesta (contrato 15.3), tal como llegó; ClockWarning, su «clock.warning»;
	// QuarantinedRecords, data.quarantined_records.
	Cloud              json.RawMessage
	ClockWarning       bool
	QuarantinedRecords int64
	// LicenseDeliveredSHA256 es la licencia que la nube ya tiene (entregada al vincular o con un 200 de PUT /license); la
	// licencia vigente se entrega cuando es otra. LicenseRejected* es la última que la nube rechazó (license_rejected):
	// esa no se vuelve a intentar.
	LicenseDeliveredSHA256 string
	LicenseRejectedSHA256  string
	LicenseRejectedReason  string
	// CheckpointID, CheckpointResult, CheckpointAt y CheckpointEpoch son el último corte de control que la nube comparó
	// (etapa N2, N2-D3; contrato 8.7 y 12.4): su id, «match» o «mismatch», cuándo llegó el resultado y la época del lote
	// que lo trajo. Van juntos (los cuatro vacíos: ninguno todavía). La regla está en noteCheckpoints (worker.go);
	// vincular y desconectar los vacían.
	CheckpointID     string
	CheckpointResult string
	CheckpointAt     *time.Time
	CheckpointEpoch  string
}

// autoCheckState son las columnas de la sección «Fase B» de la 0035 (etapa N3, N3-D8): lo que dijo la última consulta
// de fondo de la conexión automática. Tiene su propia lectura y escritura: Save (que vincular y desconectar llaman con
// el estado desde cero) no la toca.
type autoCheckState struct {
	// LicenseSHA256 es la licencia que presentó esa consulta (vacío: ninguna todavía). Con la misma licencia no se vuelve
	// a consultar en el fondo («una vez por revisión»).
	LicenseSHA256 string
	// Ready: la nube respondió «ready». Vincular lo apaga.
	Ready bool
	// At es cuándo se hizo (nil sin LicenseSHA256).
	At *time.Time
}

// stateStore guarda syncState y autoCheckState. El de PostgreSQL es pgStore; las pruebas sin base usan uno en memoria.
type stateStore interface {
	Load(ctx context.Context) (syncState, error)
	Save(ctx context.Context, state syncState) error
	LoadAutoCheck(ctx context.Context) (autoCheckState, error)
	SaveAutoCheck(ctx context.Context, state autoCheckState) error
}

// pgStore lee y escribe las columnas de la «Fase E» (0033) y de la «Fase A» (0034) en la única fila de app.cloud_state,
// con el pool propio del envío. Nunca toma un candado consultivo ni toca otra tabla.
type pgStore struct {
	pool *pgxpool.Pool
}

// storeTimeout limita cada lectura o escritura del estado; storeLockTimeout, la espera de la fila de cloud_state.
const (
	storeTimeout     = 10 * time.Second
	storeLockTimeout = "5s"
)

func (store pgStore) Load(ctx context.Context) (syncState, error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	var state syncState
	var cloud []byte
	err := store.pool.QueryRow(ctx, `SELECT last_contact_at, coalesce(last_error_code,''),
            coalesce(last_error_message,''), last_error_at, paused_until, coalesce(pause_reason,''), retry_attempts,
            coalesce(stopped_code,''), coalesce(live_stopped_code,''), coalesce(history_stopped_code,''),
            coalesce(streams_stopped_epoch,''), cloud_status,
            clock_warning, quarantined_records, coalesce(license_delivered_sha256,''),
            coalesce(license_rejected_sha256,''), coalesce(license_rejected_reason,''),
            coalesce(compared_checkpoint_id::text,''), coalesce(compared_checkpoint_result,''), compared_checkpoint_at,
            coalesce(compared_checkpoint_epoch,'')
        FROM app.cloud_state`).Scan(&state.LastContactAt, &state.LastErrorCode,
		&state.LastErrorMessage, &state.LastErrorAt, &state.PausedUntil, &state.PauseReason, &state.RetryAttempts,
		&state.StoppedCode, &state.LiveStoppedCode, &state.HistoryStoppedCode, &state.StoppedEpoch, &cloud, &state.ClockWarning,
		&state.QuarantinedRecords, &state.LicenseDeliveredSHA256, &state.LicenseRejectedSHA256, &state.LicenseRejectedReason,
		&state.CheckpointID, &state.CheckpointResult, &state.CheckpointAt, &state.CheckpointEpoch)
	if errors.Is(err, pgx.ErrNoRows) {
		return state, errors.New("falta la fila del estado de la nube")
	}
	if len(cloud) > 0 {
		state.Cloud = json.RawMessage(cloud)
	}
	return state, err
}

func (store pgStore) Save(ctx context.Context, state syncState) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	var cloud any
	if len(state.Cloud) > 0 {
		cloud = string(state.Cloud)
	}
	// Una transacción corta, sin ningún candado consultivo y con lock_timeout: la fila de cloud_state también la toma la
	// importación del historial (que cambia la semilla y después pide los candados de la operación), y esta escritura
	// nunca debe esperarla más de unos segundos.
	tx, err := store.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '"+storeLockTimeout+"'"); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE app.cloud_state SET last_contact_at=$1,
            last_error_code=NULLIF($2,''), last_error_message=NULLIF($3,''), last_error_at=$4, paused_until=$5,
            pause_reason=NULLIF($6,''), retry_attempts=$7, stopped_code=NULLIF($8,''), live_stopped_code=NULLIF($9,''),
            history_stopped_code=NULLIF($10,''), streams_stopped_epoch=NULLIF($11,''), cloud_status=$12::jsonb,
            clock_warning=$13, quarantined_records=$14, license_delivered_sha256=NULLIF($15,''),
            license_rejected_sha256=NULLIF($16,''), license_rejected_reason=NULLIF($17,''),
            compared_checkpoint_id=NULLIF($18,'')::uuid, compared_checkpoint_result=NULLIF($19,''),
            compared_checkpoint_at=$20, compared_checkpoint_epoch=NULLIF($21,''), updated_at=now()`,
		state.LastContactAt, state.LastErrorCode, truncate(state.LastErrorMessage, 500),
		state.LastErrorAt, state.PausedUntil, state.PauseReason, state.RetryAttempts, state.StoppedCode,
		state.LiveStoppedCode, state.HistoryStoppedCode, state.StoppedEpoch, cloud, state.ClockWarning,
		state.QuarantinedRecords, state.LicenseDeliveredSHA256, state.LicenseRejectedSHA256, state.LicenseRejectedReason,
		state.CheckpointID, state.CheckpointResult, state.CheckpointAt, state.CheckpointEpoch)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// LoadAutoCheck lee las columnas de la consulta de fondo (sección «Fase B» de la 0035).
func (store pgStore) LoadAutoCheck(ctx context.Context) (autoCheckState, error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	var state autoCheckState
	err := store.pool.QueryRow(ctx, `SELECT coalesce(auto_check_license_sha256,''), auto_check_ready, auto_check_at
        FROM app.cloud_state`).Scan(&state.LicenseSHA256, &state.Ready, &state.At)
	if errors.Is(err, pgx.ErrNoRows) {
		return state, errors.New("falta la fila del estado de la nube")
	}
	return state, err
}

// SaveAutoCheck escribe solo las columnas de la consulta de fondo, como Save: una transacción corta del pool propio, con
// lock_timeout y sin ningún candado consultivo.
func (store pgStore) SaveAutoCheck(ctx context.Context, state autoCheckState) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	tx, err := store.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '"+storeLockTimeout+"'"); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE app.cloud_state SET auto_check_license_sha256=NULLIF($1,''), auto_check_ready=$2,
            auto_check_at=$3, updated_at=now()`, state.LicenseSHA256, state.Ready, state.At); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// truncate corta un texto a un máximo de caracteres (el mensaje de la nube se guarda para mostrarlo).
func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}

// --- El candado del envío (N1-D1) --------------------------------------------------------------------------------------

// SendLock es el candado consultivo del envío: solo lo toma el trabajo de envío, de sesión, solo y sin esperar, para
// que dos servidores que compartan la base nunca envíen a la vez (usarían las mismas secuencias). Nadie más lo pide y
// ninguna venta lo toca.
const SendLock int64 = 7820148312

// locker toma el candado del envío por un ciclo. El de PostgreSQL es pgLocker; las pruebas sin base usan uno en memoria.
type locker interface {
	// TryLock lo intenta sin esperar: acquired falso si otro lo tiene. release lo suelta.
	TryLock(ctx context.Context) (release func(), acquired bool, err error)
}

// pgLocker toma 7820148312 con pg_try_advisory_lock de sesión en una conexión del pool propio, que retiene mientras
// dura el ciclo. Al soltarlo, si pg_advisory_unlock falla, cierra esa conexión: el candado de sesión nunca queda tomado
// en una conexión que vuelve al pool.
type pgLocker struct {
	pool *pgxpool.Pool
}

func (locker pgLocker) TryLock(ctx context.Context) (func(), bool, error) {
	acquireCtx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	connection, err := locker.pool.Acquire(acquireCtx)
	if err != nil {
		return nil, false, err
	}
	var acquired bool
	if err := connection.QueryRow(acquireCtx, "SELECT pg_try_advisory_lock($1)", SendLock).Scan(&acquired); err != nil {
		closeConnection(connection)
		return nil, false, err
	}
	if !acquired {
		connection.Release()
		return nil, false, nil
	}
	release := func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), storeTimeout)
		defer cancel()
		var released bool
		err := connection.QueryRow(unlockCtx, "SELECT pg_advisory_unlock($1)", SendLock).Scan(&released)
		if err != nil || !released {
			closeConnection(connection)
			return
		}
		connection.Release()
	}
	return release, true, nil
}

// closeConnection cierra la conexión (y con ella cualquier candado de sesión) en lugar de devolverla al pool.
func closeConnection(connection *pgxpool.Conn) {
	raw := connection.Hijack()
	closeCtx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	_ = raw.Close(closeCtx)
}

// --- El pool propio ----------------------------------------------------------------------------------------------------

// poolConnections son las conexiones del pool propio del envío (guía 2: dos bastan): una para el candado del ciclo y una
// para el trabajo.
const poolConnections = 2

// OpenPool abre el pool propio del envío a partir del de las peticiones (shared), del que copia la configuración, como
// licensing.OpenPoolProbe (L2-D18): el envío nunca le quita una conexión a una venta. El pool de las peticiones no cambia.
// Se cierra al apagar, después de esperar al trabajo.
func OpenPool(shared *pgxpool.Pool) (*pgxpool.Pool, error) {
	config := shared.Config()
	config.MaxConns = poolConnections
	config.MinConns = 0
	config.MinIdleConns = 0
	return pgxpool.NewWithConfig(context.Background(), config)
}
