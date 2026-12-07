// Package epoch calcula la época de la base para el envío a ADEL POS Cloud (guía 6; contrato 11.2) y la renueva a
// propósito. Es pequeño y neutral (solo pgx) para que lo usen el motor del envío y la importación del historial sin
// ciclos.
//
// La época es md5(semilla ‖ ':' ‖ OID de la base ‖ ':' ‖ system_identifier del clúster) con forma de UUID: la receta
// del catálogo (catalog.Epoch, catalog/sync.go) con la semilla propia de app.cloud_state en lugar de
// app.catalog_epoch, que no se toca (cambiarla haría que todas las terminales descargaran el catálogo otra vez).
//
//   - Restaurar un respaldo crea la base de nuevo (otro OID): la época cambia sola.
//   - Reinstalar PostgreSQL crea otro clúster (otro system_identifier): también.
//   - Una semilla nueva (RenewSeed) la cambia a propósito: la importación del historial, sequence_gap sin los lotes que
//     faltan o sequence_conflict por indicación de soporte.
//   - Restaurar la carpeta de datos completa no la cambia (el mismo OID, clúster y semilla): la nube responde
//     sequence_conflict y soporte indica empezar una época nueva.
//
// Ninguna de las dos funciones toma candados: Compute solo lee y RenewSeed actualiza la fila única del estado dentro de
// la transacción que recibe.
package epoch

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// Querier es lo que Compute necesita de la base: pgx.Tx, *pgxpool.Pool o *pgx.Conn.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// computeSQL es la receta de catalog.Epoch con la semilla del estado del envío.
const computeSQL = `SELECT md5(s.seed::text || ':' || d.oid::text || ':' || c.system_identifier::text)::uuid::text
    FROM app.cloud_state s
    CROSS JOIN pg_database d
    CROSS JOIN pg_control_system() c
    WHERE d.datname = current_database()`

// Compute calcula la época: md5(semilla ‖ ':' ‖ OID de la base ‖ ':' ‖ system_identifier), con forma de UUID (36
// caracteres en minúsculas con guiones, que cumplen la forma de data_epoch del contrato). Dentro de una transacción
// REPEATABLE READ la semilla es la de su instantánea: la época que corresponde a los datos que esa transacción ve.
func Compute(ctx context.Context, q Querier) (string, error) {
	var value string
	if err := q.QueryRow(ctx, computeSQL).Scan(&value); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errors.New("falta la fila del estado del envío a la nube (app.cloud_state)")
		}
		return "", err
	}
	return value, nil
}

// RenewSeed pone una semilla nueva (una época nueva a propósito) en la transacción que recibe. La importación del
// historial la llama en su propia transacción, esté o no vinculada la instalación (sugerencia 5): el historial nuevo y
// la época nueva se ven juntos o no se ven, y si la importación se deshace la semilla vuelve a la de antes.
func RenewSeed(ctx context.Context, tx pgx.Tx) error {
	tag, err := tx.Exec(ctx, "UPDATE app.cloud_state SET seed = gen_random_uuid(), updated_at = now()")
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("falta la fila del estado del envío a la nube (app.cloud_state)")
	}
	return nil
}
