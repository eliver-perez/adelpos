//go:build integration

package database

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// checkStageN1PhaseG: la sección «Fase G» de la 0033 agrega al estado el recorrido por partes de live (la instantánea
// objetivo y la última posición armada), vacío después de la subida, que solo acepta las dos juntas y una posición que no
// es negativa.
func checkStageN1PhaseG(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var empty bool
	if err := pool.QueryRow(ctx, `SELECT live_target_snapshot IS NULL AND live_target_after IS NULL
        FROM app.cloud_state`).Scan(&empty); err != nil || !empty {
		t.Fatalf("columnas de la Fase G en el estado: %v %v", empty, err)
	}
	for name, statement := range map[string]string{
		"una instantánea sin posición": "UPDATE app.cloud_state SET live_target_snapshot = pg_current_snapshot()",
		"una posición sin instantánea": "UPDATE app.cloud_state SET live_target_after = 5",
		"una posición negativa":        "UPDATE app.cloud_state SET live_target_snapshot = pg_current_snapshot(), live_target_after = -1",
	} {
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("cloud_state acepta %s", name)
		}
	}
	var saved bool
	if err := pool.QueryRow(ctx, `UPDATE app.cloud_state SET live_target_snapshot = pg_current_snapshot(),
            live_target_after = 0
        RETURNING live_target_snapshot IS NOT NULL AND live_target_after = 0`).Scan(&saved); err != nil || !saved {
		t.Fatalf("un recorrido válido: %v %v", saved, err)
	}
	if _, err := pool.Exec(ctx, "UPDATE app.cloud_state SET live_target_snapshot = NULL, live_target_after = NULL"); err != nil {
		t.Fatal(err)
	}
}
