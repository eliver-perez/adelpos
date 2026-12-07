package engine

// Los registros propios por omisión. El paquete internal/cloudsync/records (Fase D) todavía no está en esta rama:
// mientras tanto, un motor sin Options.Records no puede armar unit_cancellation, open_accounts ni los cortes, y lo dice
// con ErrNoRecords. Al fusionar la Fase D, este archivo se reemplaza por el adaptador que llama a records.*.

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// ErrNoRecords dice que el motor no tiene los registros propios (Options.Records).
var ErrNoRecords = errors.New("el motor del envío no tiene los registros propios (internal/cloudsync/records)")

// defaultRecords es lo que usa New si Options.Records es nil.
var defaultRecords Records = missingRecords{}

type missingRecords struct{}

func (missingRecords) UnitCancellations(context.Context, pgx.Tx, []string) ([]contract.Record, error) {
	return nil, ErrNoRecords
}

func (missingRecords) UnitCancellationPage(context.Context, pgx.Tx, string, int) ([]contract.Record, string, error) {
	return nil, "", ErrNoRecords
}

func (missingRecords) CountUnitCancellations(context.Context, pgx.Tx) (int64, error) {
	return 0, ErrNoRecords
}

func (missingRecords) OpenAccounts(context.Context, pgx.Tx, time.Time) (contract.Record, string, error) {
	return contract.Record{}, "", ErrNoRecords
}

func (missingRecords) Checkpoint(context.Context, pgx.Tx, time.Time, []string) (contract.Record, error) {
	return contract.Record{}, ErrNoRecords
}

func (missingRecords) LegacyCheckpoint(context.Context, pgx.Tx, time.Time) (contract.Record, bool, error) {
	return contract.Record{}, false, ErrNoRecords
}

func (missingRecords) DailyCheckpointDue(context.Context, pgx.Tx, string, time.Time, time.Time) (bool, error) {
	return false, ErrNoRecords
}

func (missingRecords) StartupCheckpointDue(time.Time, time.Time) bool {
	return false
}
