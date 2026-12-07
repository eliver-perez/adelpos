package engine

// Los registros propios por omisión: el paquete internal/cloudsync/records (Fase D). Las pruebas pueden poner otros
// en Options.Records.

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/cloudsync/records"
)

// defaultRecords es lo que usa New si Options.Records es nil.
var defaultRecords Records = recordsPackage{}

// recordsPackage adapta las funciones de internal/cloudsync/records a la interfaz Records.
type recordsPackage struct{}

func (recordsPackage) UnitCancellations(ctx context.Context, tx pgx.Tx, unitIDs []string) ([]contract.Record, error) {
	return records.UnitCancellations(ctx, tx, unitIDs)
}

func (recordsPackage) UnitCancellationPage(ctx context.Context, tx pgx.Tx, after string, limit int) ([]contract.Record, string, error) {
	return records.UnitCancellationPage(ctx, tx, after, limit)
}

func (recordsPackage) CountUnitCancellations(ctx context.Context, tx pgx.Tx) (int64, error) {
	return records.CountUnitCancellations(ctx, tx)
}

func (recordsPackage) OpenAccounts(ctx context.Context, tx pgx.Tx, takenAt time.Time) (contract.Record, string, error) {
	return records.OpenAccounts(ctx, tx, takenAt)
}

func (recordsPackage) Checkpoint(ctx context.Context, tx pgx.Tx, takenAt time.Time, countTypes []string) (contract.Record, error) {
	return records.Checkpoint(ctx, tx, takenAt, countTypes)
}

func (recordsPackage) LegacyCheckpoint(ctx context.Context, tx pgx.Tx, takenAt time.Time) (contract.Record, bool, error) {
	return records.LegacyCheckpoint(ctx, tx, takenAt)
}

func (recordsPackage) DailyCheckpointDue(ctx context.Context, tx pgx.Tx, serverID string, lastAt, now time.Time) (bool, error) {
	return records.DailyCheckpointDue(ctx, tx, serverID, lastAt, now)
}

func (recordsPackage) StartupCheckpointDue(lastAt, now time.Time) bool {
	return records.StartupCheckpointDue(lastAt, now)
}
