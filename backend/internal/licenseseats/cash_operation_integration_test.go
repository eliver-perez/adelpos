//go:build integration

package licenseseats_test

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/licenseseats"
	"local/ad-el-pos/server/internal/licenseseats/seatstest"
)

// Etapa L2, Fase D (L2-D2 y D-8; §7 del contrato v1.1.1, B6, y prueba n.º 23 de la guía de integración): una terminal
// que opera como caja (cobra o registra efectivo) sobre un turno abierto ocupa su propio cupo de caja, aunque el turno o
// el cajón sean compartidos; el cupo deja de contar al cerrar el turno, al revocar la terminal y si la terminal deja de
// estar en la caja del turno; quien ya lo tiene lo conserva y una licencia con menos cupos no interrumpe a nadie.

// partnerOf es otra terminal de la misma caja física que member, con su sesión.
func (db *seatsDatabase) partnerOf(member terminal, name string) terminal {
	db.t.Helper()
	partner := terminal{register: member.register}
	if err := db.pool.QueryRow(db.ctx, `INSERT INTO app.devices(name,secret_hash,register_id) VALUES ($1,$2,$3)
        RETURNING id::text`, name, randomHex(), member.register).Scan(&partner.device); err != nil {
		db.t.Fatal(err)
	}
	partner.session = db.openSession(partner.device)
	return partner
}

// seatsOf son los cupos que la terminal ocupa ahora (los de Terminales).
func (db *seatsDatabase) seatsOf(manager *licenseseats.Manager, member terminal) []licenseseats.Seat {
	db.t.Helper()
	var seats []licenseseats.Seat
	if err := db.within(func(tx pgx.Tx) error {
		var err error
		seats, err = manager.DeviceSeats(db.ctx, tx, member.device)
		return err
	}); err != nil {
		db.t.Fatal(err)
	}
	return seats
}

func TestCashOperationSeats(t *testing.T) {
	db := newSeatsDatabase(t)
	source := seatstest.NewSource(1, 3, 3)
	clock := seatstest.NewClock(time.Now())
	manager := licenseseats.NewManager(licenseseats.Options{Limits: source, Now: clock.Now})
	operate := func(member terminal) error {
		return db.within(func(tx pgx.Tx) error {
			return manager.CashOperation(db.ctx, tx, member.device)
		})
	}
	opener := db.terminal("Caja L2", true)
	shift := db.openShift(opener)
	if err := db.within(func(tx pgx.Tx) error {
		return manager.OpenShift(db.ctx, tx, opener.device)
	}); err != nil {
		t.Fatal(err)
	}
	partner := db.partnerOf(opener, "Segunda terminal de la caja L2")

	t.Run("dos terminales cobran sobre el mismo turno con una caja: la segunda no obtiene cupo", func(t *testing.T) {
		unavailable(t, operate(partner), licenseseats.CashRegisters, 1, 1)
		if rows := db.rows("cash_register"); rows != 1 {
			t.Fatalf("el rechazo dejó una fila de caja: %d", rows)
		}
		// La que abrió el turno cobra todas las veces que quiera con su cupo.
		for range 2 {
			if err := operate(opener); err != nil {
				t.Fatal(err)
			}
		}
		if seats := db.seatsOf(manager, partner); len(seats) != 0 {
			t.Fatalf("la terminal rechazada ocupa %v", seats)
		}
		// Una terminal sin turno en su caja (o sin caja) no pide nada al operar como caja: el manejador ya la rechazó.
		alone := db.terminal("Caja sin turno", true)
		loose := db.terminal("Sin caja", false)
		for _, member := range []terminal{alone, loose} {
			if err := operate(member); err != nil {
				t.Fatal(err)
			}
			if seats := db.seatsOf(manager, member); len(seats) != 0 {
				t.Fatalf("sin turno en su caja no se ocupa nada: %v", seats)
			}
		}
	})

	t.Run("con dos cajas, cada terminal ocupa la suya; operar como caja deja de ser comandero", func(t *testing.T) {
		source.Set(2, 3, 3)
		if err := operate(partner); err != nil {
			t.Fatal(err)
		}
		if inUse := db.inUse(manager, licenseseats.CashRegisters); inUse != 2 {
			t.Fatalf("cajas en uso con dos terminales en el mismo turno: %d", inUse)
		}
		if seats := db.seatsOf(manager, partner); !slices.Equal(seats, []licenseseats.Seat{licenseseats.CashRegisters}) {
			t.Fatalf("cupos de la segunda terminal: %v", seats)
		}
		third := db.partnerOf(opener, "Tercera terminal de la caja L2")
		unavailable(t, operate(third), licenseseats.CashRegisters, 2, 2)
		// Una terminal sin caja captura como comandero; después la asignan a la caja (directo en la base) y cobra: ocupa
		// su caja y su fila de comandero se borra.
		comer := db.terminal("Comandero que pasa a caja", false)
		if err := db.within(func(tx pgx.Tx) error {
			return manager.Capture(db.ctx, tx, comer.device)
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.pool.Exec(db.ctx, "UPDATE app.devices SET register_id=$2 WHERE id=$1", comer.device, opener.register); err != nil {
			t.Fatal(err)
		}
		source.Set(3, 3, 3)
		if err := operate(comer); err != nil {
			t.Fatal(err)
		}
		if seats := db.seatsOf(manager, comer); !slices.Equal(seats, []licenseseats.Seat{licenseseats.CashRegisters}) {
			t.Fatalf("la terminal que opera como caja deja de ser comandero: %v", seats)
		}
		if _, err := db.pool.Exec(db.ctx, "UPDATE app.devices SET revoked_at=now() WHERE id=$1", comer.device); err != nil {
			t.Fatal(err)
		}
		source.Set(2, 3, 3)
	})

	t.Run("una licencia nueva con menos cajas no interrumpe a quien ya tiene la suya", func(t *testing.T) {
		source.Set(1, 3, 3)
		for _, member := range []terminal{opener, partner} {
			if err := operate(member); err != nil {
				t.Fatalf("la licencia nueva interrumpió a una caja con cupo: %v", err)
			}
		}
		late := db.partnerOf(opener, "Caja que llega tarde")
		unavailable(t, operate(late), licenseseats.CashRegisters, 2, 1)
	})

	t.Run("revocar la terminal libera su caja", func(t *testing.T) {
		if _, err := db.pool.Exec(db.ctx, "UPDATE app.devices SET revoked_at=now() WHERE id=$1", partner.device); err != nil {
			t.Fatal(err)
		}
		if inUse := db.inUse(manager, licenseseats.CashRegisters); inUse != 1 {
			t.Fatalf("cajas en uso al revocar una terminal: %d", inUse)
		}
		late := db.partnerOf(opener, "Caja después de revocar")
		unavailable(t, operate(late), licenseseats.CashRegisters, 1, 1)
		// Revocar la que abrió el turno: el turno sigue abierto y otra terminal de la caja ya puede cobrar.
		if _, err := db.pool.Exec(db.ctx, "UPDATE app.devices SET revoked_at=now() WHERE id=$1", opener.device); err != nil {
			t.Fatal(err)
		}
		if err := operate(late); err != nil {
			t.Fatal(err)
		}
		if inUse := db.inUse(manager, licenseseats.CashRegisters); inUse != 1 {
			t.Fatalf("cajas en uso: %d", inUse)
		}
		partner = late
	})

	t.Run("dejar de estar en la caja del turno libera la caja, y volver no la recupera sin pedirla", func(t *testing.T) {
		other := db.terminal("Otra caja física", true)
		// Terminales no lo permite con el turno activo (SHIFT_OPEN); aquí se cambia la caja directamente en la base.
		if _, err := db.pool.Exec(db.ctx, "UPDATE app.devices SET register_id=$2 WHERE id=$1", partner.device, other.register); err != nil {
			t.Fatal(err)
		}
		if inUse := db.inUse(manager, licenseseats.CashRegisters); inUse != 0 {
			t.Fatalf("cajas en uso al cambiar de caja: %d", inUse)
		}
		next := db.partnerOf(opener, "Caja que toma el cupo")
		if err := operate(next); err != nil {
			t.Fatal(err)
		}
		if _, err := db.pool.Exec(db.ctx, "UPDATE app.devices SET register_id=$2 WHERE id=$1", partner.device, opener.register); err != nil {
			t.Fatal(err)
		}
		unavailable(t, operate(partner), licenseseats.CashRegisters, 1, 1)
		// Cerrar el turno libera todas.
		db.closeShift(shift)
		if inUse := db.inUse(manager, licenseseats.CashRegisters); inUse != 0 {
			t.Fatalf("cajas en uso al cerrar el turno: %d", inUse)
		}
	})
}

// Varias terminales de la misma caja cobran a la vez sobre el turno compartido por el último cupo de caja: solo una lo
// obtiene (asignación atómica con 7820148311, §7).
func TestCashOperationSeatIsAtomic(t *testing.T) {
	db := newSeatsDatabase(t)
	const contenders = 8
	source := seatstest.NewSource(2, 0, 0)
	manager := licenseseats.NewManager(licenseseats.Options{Limits: source})
	opener := db.terminal("Caja compartida", true)
	db.openShift(opener)
	if err := db.within(func(tx pgx.Tx) error {
		return manager.OpenShift(db.ctx, tx, opener.device)
	}); err != nil {
		t.Fatal(err)
	}
	members := make([]terminal, contenders)
	for index := range members {
		members[index] = db.partnerOf(opener, "Cobra a la vez "+randomHex()[:6])
	}
	started := sync.WaitGroup{}
	started.Add(contenders)
	ready := make(chan struct{})
	results := make([]error, contenders)
	finished := sync.WaitGroup{}
	for index, member := range members {
		finished.Add(1)
		go func() {
			defer finished.Done()
			tx, err := db.pool.Begin(db.ctx)
			if err != nil {
				started.Done()
				results[index] = err
				return
			}
			defer tx.Rollback(context.Background())
			if _, err := tx.Exec(db.ctx, "SELECT 1"); err != nil {
				started.Done()
				results[index] = err
				return
			}
			started.Done()
			<-ready
			if err := manager.CashOperation(db.ctx, tx, member.device); err != nil {
				results[index] = err
				return
			}
			results[index] = tx.Commit(db.ctx)
		}()
	}
	started.Wait()
	close(ready)
	finished.Wait()
	winners := 0
	for _, err := range results {
		if err == nil {
			winners++
			continue
		}
		unavailable(t, err, licenseseats.CashRegisters, 2, 2)
	}
	if winners != 1 || db.inUse(manager, licenseseats.CashRegisters) != 2 {
		t.Fatalf("%d terminales obtuvieron el último cupo de caja (%v)", winners, results)
	}
}
