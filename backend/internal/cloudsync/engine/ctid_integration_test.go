//go:build integration

package engine

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// La prueba del ctid de la respuesta a la candidata 2, ahora contra una tabla real que cambia (devices): mientras dura
// la carga inicial, entre una parte y otra se borran renglones de las páginas ya leídas y corre VACUUM (queda espacio
// libre en ellas), muchos renglones de las páginas sin leer cambian solo last_seen_at (una columna que no viaja: no
// deja renglón de salida, y su versión nueva cae en el espacio libre de una página ya leída), otros cambian una columna
// que viaja y entran terminales nuevas. La carga del motor, por llave primaria, no pierde ningún renglón (lo que existe
// al final llegó por history o por live); la misma tabla leída por rangos de ctid, con el mismo live, sí los pierde.
func TestKeyReadingSurvivesCtidMoves(t *testing.T) {
	pool := testDatabase(t)
	seed(t, pool)
	ctx := context.Background()
	const devices = 6000
	if _, err := pool.Exec(ctx, `INSERT INTO app.devices(name, secret_hash)
        SELECT 'Terminal de carga ' || g, 'hash-ctid-' || g FROM generate_series(1, $1) AS g`, devices); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "VACUUM ANALYZE app.devices"); err != nil {
		t.Fatal(err)
	}
	e := newEngine(t, &fakeRecords{})
	e.limits.historyRecords = 600
	e.limits.maxRecords = 1000
	sim := newCloudSim(t)
	link(t, e, nil)

	// El lector por ctid: rangos de páginas, cada uno en su propia transacción, hasta el final que tenga la tabla.
	ctidSeen := map[string]int{}
	nextPage := 0
	const pagesPerStep = 12
	ctidStep := func() bool {
		tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		var pages int
		if err := tx.QueryRow(ctx, "SELECT (pg_relation_size('app.devices') / current_setting('block_size')::int)::int").Scan(&pages); err != nil {
			t.Fatal(err)
		}
		if nextPage >= pages {
			return false
		}
		rows, err := tx.Query(ctx, "SELECT id::text FROM app.devices WHERE ctid >= $1::tid AND ctid < $2::tid",
			fmt.Sprintf("(%d,0)", nextPage), fmt.Sprintf("(%d,0)", nextPage+pagesPerStep))
		if err != nil {
			t.Fatal(err)
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range ids {
			ctidSeen[id]++
		}
		nextPage += pagesPerStep
		return true
	}
	// El trabajo del restaurante entre dos partes.
	mutate := func(round int) {
		statements := []string{
			// Borrados en las páginas que el lector por ctid ya leyó, y VACUUM: espacio libre en ellas.
			fmt.Sprintf(`DELETE FROM app.devices WHERE id IN (SELECT id FROM app.devices WHERE ctid < '(%d,0)'::tid
                AND name LIKE 'Terminal de carga %%' ORDER BY random() LIMIT 40)`, nextPage),
			"VACUUM app.devices",
			// Solo una columna que no viaja, en las páginas que todavía no lee: la versión nueva se va a otra página.
			fmt.Sprintf(`UPDATE app.devices SET last_seen_at = now() WHERE id IN (SELECT id FROM app.devices
                WHERE ctid >= '(%d,0)'::tid ORDER BY random() LIMIT 250)`, nextPage),
			// Una columna que viaja y altas nuevas: llegan por live.
			fmt.Sprintf("UPDATE app.devices SET name = 'Renombrada %d ' || left(id::text, 8) WHERE random() < 0.004", round),
			fmt.Sprintf(`INSERT INTO app.devices(name, secret_hash) SELECT 'Terminal nueva %d-' || g, 'hash-nueva-%d-' || g
                FROM generate_series(1, 10) AS g`, round, round),
		}
		for _, statement := range statements {
			if _, err := pool.Exec(ctx, statement); err != nil {
				t.Fatalf("%s: %v", statement, err)
			}
		}
	}
	for round := 0; ; round++ {
		state, err := e.State(ctx)
		if err != nil {
			t.Fatal(err)
		}
		engineDone := !state.History.LastPageAt.IsZero()
		if !engineDone {
			if _, err := e.BuildHistory(ctx); err != nil {
				t.Fatal(err)
			}
			drain(t, e, sim)
		}
		ctidMore := ctidStep()
		if engineDone && !ctidMore {
			break
		}
		mutate(round)
	}
	settle(t, e, sim)

	// Lo que existe al final, contra lo que llegó por cada lectura más lo que llegó por live.
	rows, err := pool.Query(ctx, "SELECT id::text FROM app.devices")
	if err != nil {
		t.Fatal(err)
	}
	final, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	history, live := map[string]int{}, map[string]bool{}
	for _, batch := range sim.applied {
		for _, record := range batch.records {
			if record.Type != "devices" {
				continue
			}
			if batch.stream == contract.StreamHistory {
				history[record.ID]++
			} else {
				live[record.ID] = true
			}
		}
	}
	lostKey, lostCtid, twiceKey, twiceCtid := 0, 0, 0, 0
	for _, id := range final {
		if history[id] == 0 && !live[id] {
			lostKey++
		}
		if ctidSeen[id] == 0 && !live[id] {
			lostCtid++
		}
	}
	for _, count := range history {
		if count > 1 {
			twiceKey++
		}
	}
	for _, count := range ctidSeen {
		if count > 1 {
			twiceCtid++
		}
	}
	t.Logf("renglones al final %d; por llave: perdidos %d, leídos dos veces %d; por ctid: perdidos %d, leídos dos veces %d",
		len(final), lostKey, twiceKey, lostCtid, twiceCtid)
	if lostKey != 0 || twiceKey != 0 {
		t.Fatalf("la carga por llave perdió %d renglones o leyó %d dos veces", lostKey, twiceKey)
	}
	if lostCtid == 0 {
		t.Fatal("la lectura por ctid debía perder renglones en este escenario")
	}
	compareWithDatabase(t, pool, sim)
}
