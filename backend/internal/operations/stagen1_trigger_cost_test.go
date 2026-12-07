//go:build integration

package operations_test

import (
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// Etapa N1 (Fase B, §3 de la especificación): el costo de los disparadores de la tabla de salida. Medición opt-in
// (ADEL_N1_TRIGGER_COST=1), sin -race y en un clúster con la durabilidad normal (fsync y synchronous_commit
// encendidos): con -race o con fsync apagado las cifras no dicen nada. Dos medidas, alternando bloques con los
// disparadores activos y desactivados (ALTER TABLE … DISABLE TRIGGER: no se disparan ni evalúan su WHEN, como sin la
// 0033; una venta no toca la historia de las cancelaciones, lo único más de la 0033 en su camino):
//
//  1. una venta típica con la API real, de punta a punta: abrir la cuenta en una mesa con dos productos, enviarla a
//     cocina y cobrarla completa (se cierra), con los renglones de salida que deja;
//  2. el costo por renglón dentro de PostgreSQL: 5000 INSERT, 5000 UPDATE de una columna que viaja y 5000 UPDATE sin
//     cambios en una tabla del contrato, en una sentencia y una transacción que se deshace.
func TestStageN1TriggerCost(t *testing.T) {
	if os.Getenv("ADEL_N1_TRIGGER_COST") != "1" {
		t.Skip("medición opt-in: ADEL_N1_TRIGGER_COST=1")
	}
	fixture := newStageM1Fixture(t)
	triggers := fixture.outboxTriggers(t)
	sale := func() (time.Duration, int) {
		before := fixture.count(t, "SELECT count(*)::int FROM app.cloud_outbox")
		start := time.Now()
		account := fixture.sent(t, "Mesa 9", draftLine(fixture.hamburguesa, 2), draftLine(fixture.coca, 2))
		fixture.pay(t, account.Account.ID)
		elapsed := time.Since(start)
		return elapsed, fixture.count(t, "SELECT count(*)::int FROM app.cloud_outbox") - before
	}
	for range 20 {
		sale() // calentamiento
	}
	samples := map[bool][]time.Duration{}
	rows := map[bool]int{}
	const blocks, perBlock = 6, 40
	for block := range blocks * 2 {
		enabled := block%2 == 0
		fixture.setOutboxTriggers(t, triggers, enabled)
		for range perBlock {
			elapsed, written := sale()
			samples[enabled] = append(samples[enabled], elapsed)
			rows[enabled] += written
		}
	}
	fixture.setOutboxTriggers(t, triggers, true)
	with, without := summarize(samples[true]), summarize(samples[false])
	perSale := float64(rows[true]) / float64(len(samples[true]))
	t.Logf("venta típica (abrir con 2 hamburguesas y 2 refrescos, enviar y cobrar), %d ventas por modo:", len(samples[true]))
	t.Logf("  con disparadores:    mediana %s, media %s, p90 %s", with.median, with.mean, with.p90)
	t.Logf("  sin disparadores:    mediana %s, media %s, p90 %s", without.median, without.mean, without.p90)
	t.Logf("  diferencia:          mediana %s (%.1f %%), media %s", with.median-without.median,
		100*float64(with.median-without.median)/float64(without.median), with.mean-without.mean)
	t.Logf("  renglones de salida: %.1f por venta (sin disparadores: %d)", perSale, rows[false])
	if rows[false] != 0 {
		t.Fatal("con los disparadores desactivados no debía escribirse ningún renglón")
	}
	fixture.perRowCost(t, triggers)
}

type durationSummary struct{ median, mean, p90 time.Duration }

func summarize(values []time.Duration) durationSummary {
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	var total time.Duration
	for _, value := range sorted {
		total += value
	}
	round := func(value time.Duration) time.Duration { return value.Round(10 * time.Microsecond) }
	return durationSummary{round(sorted[len(sorted)/2]), round(total / time.Duration(len(sorted))), round(sorted[len(sorted)*9/10])}
}

// outboxTrigger es un disparador de la tabla de salida.
type outboxTrigger struct{ table, name string }

func (fixture *stageM1Fixture) outboxTriggers(t *testing.T) []outboxTrigger {
	t.Helper()
	rows, err := fixture.pool.Query(fixture.ctx, `SELECT c.relname::text,t.tgname::text FROM pg_trigger t
        JOIN pg_class c ON c.oid=t.tgrelid WHERE NOT t.tgisinternal AND t.tgname LIKE 'cloud\_outbox\_%' ORDER BY 1,2`)
	if err != nil {
		t.Fatal(err)
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (outboxTrigger, error) {
		var trigger outboxTrigger
		err := row.Scan(&trigger.table, &trigger.name)
		return trigger, err
	})
	if err != nil || len(found) != 97 {
		t.Fatalf("disparadores de la tabla de salida: %d %v", len(found), err)
	}
	return found
}

func (fixture *stageM1Fixture) setOutboxTriggers(t *testing.T, triggers []outboxTrigger, enabled bool) {
	t.Helper()
	action := "DISABLE"
	if enabled {
		action = "ENABLE"
	}
	for _, trigger := range triggers {
		statement := fmt.Sprintf("ALTER TABLE %s %s TRIGGER %s", pgx.Identifier{"app", trigger.table}.Sanitize(), action,
			pgx.Identifier{trigger.name}.Sanitize())
		if _, err := fixture.pool.Exec(fixture.ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
}

// perRowCost mide en PostgreSQL el costo por renglón: cada sentencia en su propia transacción, que se deshace,
// alternando con los disparadores activos y desactivados; la mediana de siete repeticiones.
func (fixture *stageM1Fixture) perRowCost(t *testing.T, triggers []outboxTrigger) {
	t.Helper()
	const rows = 5000
	statements := []struct{ name, setup, measured string }{
		{"INSERT (registers)", "",
			fmt.Sprintf("INSERT INTO app.registers(name) SELECT 'Caja de medición '||g FROM generate_series(1,%d) g", rows)},
		{"UPDATE de una columna que viaja (registers.name)",
			fmt.Sprintf("INSERT INTO app.registers(name) SELECT 'Caja de medición '||g FROM generate_series(1,%d) g", rows),
			"UPDATE app.registers SET name=name||'.' WHERE name LIKE 'Caja de medición %'"},
		{"UPDATE sin cambios (registers.name=name)",
			fmt.Sprintf("INSERT INTO app.registers(name) SELECT 'Caja de medición '||g FROM generate_series(1,%d) g", rows),
			"UPDATE app.registers SET name=name WHERE name LIKE 'Caja de medición %'"},
	}
	measure := func(setup, statement string) time.Duration {
		tx, err := fixture.pool.Begin(fixture.ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(fixture.ctx)
		if setup != "" {
			if _, err := tx.Exec(fixture.ctx, setup); err != nil {
				t.Fatal(err)
			}
		}
		start := time.Now()
		if _, err := tx.Exec(fixture.ctx, statement); err != nil {
			t.Fatal(err)
		}
		return time.Since(start)
	}
	t.Logf("costo por renglón en PostgreSQL (%d renglones por sentencia, mediana de 7):", rows)
	for _, statement := range statements {
		samples := map[bool][]time.Duration{}
		for repetition := range 14 {
			enabled := repetition%2 == 0
			fixture.setOutboxTriggers(t, triggers, enabled)
			samples[enabled] = append(samples[enabled], measure(statement.setup, statement.measured))
		}
		fixture.setOutboxTriggers(t, triggers, true)
		with, without := summarize(samples[true]).median, summarize(samples[false]).median
		t.Logf("  %-50s con %9s, sin %9s: %.1f µs por renglón", statement.name, with, without,
			float64((with-without).Microseconds())/rows)
	}
}
