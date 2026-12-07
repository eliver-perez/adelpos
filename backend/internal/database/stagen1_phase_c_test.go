//go:build integration

package database

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/epoch"
)

// checkStageN1PhaseC: la sección «Fase C» de la 0033 agrega al estado lo que guarda el motor del envío (los lotes
// completos del historial, la época vigente, el avance de la carga, el corte posterior a la carga, el último corte, la
// versión y la huella de open_accounts y el último 200) con sus valores iniciales, y a la cola un id propio, el número de
// registros y complete (solo en history). La época se calcula sobre la base actualizada con la semilla de la fila.
func checkStageN1PhaseC(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var initial bool
	if err := pool.QueryRow(ctx, `SELECT legacy_batches_complete = '{}' AND epoch_started_at IS NULL AND epoch_reason IS NULL
            AND history_total_records IS NULL AND history_multi_page = '{}' AND history_last_page_at IS NULL
            AND NOT checkpoint_after_history AND last_checkpoint_at IS NULL AND open_accounts_version = 0
            AND open_accounts_hash IS NULL AND last_accepted_at IS NULL
        FROM app.cloud_state`).Scan(&initial); err != nil || !initial {
		t.Fatalf("columnas de la Fase C en el estado: %v %v", initial, err)
	}
	for name, statement := range map[string]string{
		"un total negativo":            "UPDATE app.cloud_state SET history_total_records = -1",
		"una versión negativa":         "UPDATE app.cloud_state SET open_accounts_version = -1",
		"lotes completos nulos":        "UPDATE app.cloud_state SET legacy_batches_complete = NULL",
		"tipos en varias páginas nulo": "UPDATE app.cloud_state SET history_multi_page = NULL",
	} {
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("cloud_state acepta %s", name)
		}
	}
	const columns = "INSERT INTO app.cloud_batches(stream,sequence,batch_id,epoch,body,record_count,complete) "
	var id, count int64
	var complete bool
	if err := pool.QueryRow(ctx, columns+`VALUES ('history',1,'99999999-9999-4999-8999-000000000001','e1','\x7b7d',5000,true)
        RETURNING id, record_count, complete`).Scan(&id, &count, &complete); err != nil || id < 1 || count != 5000 || !complete {
		t.Fatalf("un lote history completo: %d %d %v %v", id, count, complete, err)
	}
	var defaults bool
	if err := pool.QueryRow(ctx, `INSERT INTO app.cloud_batches(stream,sequence,batch_id,epoch,body)
        VALUES ('live',1,'99999999-9999-4999-8999-000000000002','e1','\x7b7d')
        RETURNING id > $1 AND record_count = 0 AND NOT complete`, id).Scan(&defaults); err != nil || !defaults {
		t.Fatalf("los valores iniciales de un lote: %v %v", defaults, err)
	}
	for name, statement := range map[string]string{
		"más de 5000 registros": columns + `VALUES ('live',2,'99999999-9999-4999-8999-000000000003','e1','\x7b7d',5001,false)`,
		"complete en live":      columns + `VALUES ('live',3,'99999999-9999-4999-8999-000000000004','e1','\x7b7d',1,true)`,
		"un id propio":          `INSERT INTO app.cloud_batches(id,stream,sequence,batch_id,epoch,body) VALUES (7,'live',4,'99999999-9999-4999-8999-000000000005','e1','\x7b7d')`,
	} {
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("cloud_batches acepta %s", name)
		}
	}
	if _, err := pool.Exec(ctx, "DELETE FROM app.cloud_batches"); err != nil {
		t.Fatal(err)
	}
	value, err := epoch.Compute(ctx, pool)
	if err != nil || len(value) != 36 {
		t.Fatalf("la época después de la subida: %q %v", value, err)
	}
}
