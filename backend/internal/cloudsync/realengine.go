package cloudsync

// El motor real (internal/cloudsync/engine, Fase C) por la interfaz Engine (engineapi). Sus tipos tienen los mismos
// campos que los de engineapi, más algunos que el envío no usa; este adaptador solo los traduce.

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync/engine"
)

// NewEngine es el motor real sobre el pool propio del envío (OpenPool), con los registros reales de la Fase D.
func NewEngine(pool *pgxpool.Pool, options engine.Options) Engine {
	return realEngine{engine: engine.New(pool, options)}
}

// FromEngine adapta un motor real ya armado.
func FromEngine(real *engine.Engine) Engine {
	return realEngine{engine: real}
}

type realEngine struct {
	engine *engine.Engine
}

func (adapter realEngine) State(ctx context.Context) (EngineState, error) {
	state, err := adapter.engine.State(ctx)
	if err != nil {
		return EngineState{}, err
	}
	return EngineState{
		Linked:   state.Linked,
		CloudURL: state.CloudURL,
		Link: LinkInfo{LinkID: state.Link.LinkID, BranchName: state.Link.BranchName, AccountName: state.Link.AccountName,
			LinkedAt: state.Link.LinkedAt},
		Epoch:               state.Epoch,
		LiveNextSequence:    state.LiveNextSequence,
		HistoryNextSequence: state.HistoryNextSequence,
		HistoryStarted:      !state.History.StartedAt.IsZero(),
		HistorySent:         state.History.SentRecords,
		HistoryTotal:        state.History.TotalRecords,
		HistoryComplete:     state.History.Complete,
		PendingLive:         state.PendingLive,
		PendingHistory:      state.PendingHistory,
		LastCheckpointAt:    state.LastCheckpointAt,
		// Solo una transacción que escribe retrasa sus renglones de salida (guía 4.2).
		OldestTransactionAt: state.Transactions.OldestWriterStartedAt,
		LastAcceptedAt:      state.LastAcceptedAt,
		OutboxRows:          state.OutboxRows,
		EpochStartedAt:      state.EpochStartedAt,
		EpochReason:         state.EpochReason,
		LiveBacklog:         state.LiveBacklog,
	}, nil
}

func (adapter realEngine) Link(ctx context.Context, baseURL string, link LinkInfo, legacyComplete []string,
	cloudEpoch string) (bool, error) {
	return adapter.engine.Link(ctx, baseURL, engine.LinkInfo{LinkID: link.LinkID, BranchName: link.BranchName,
		AccountName: link.AccountName, LinkedAt: link.LinkedAt}, legacyComplete, cloudEpoch)
}

func (adapter realEngine) Unlink(ctx context.Context) error {
	return adapter.engine.Unlink(ctx)
}

func (adapter realEngine) SetLegacyComplete(ctx context.Context, ids []string) error {
	return adapter.engine.SetLegacyComplete(ctx, ids)
}

func (adapter realEngine) CheckEpoch(ctx context.Context) (bool, error) {
	return adapter.engine.CheckEpoch(ctx)
}

func (adapter realEngine) NewEpoch(ctx context.Context, reason string) error {
	return adapter.engine.NewEpoch(ctx, reason)
}

func (adapter realEngine) PurgeUnlinked(ctx context.Context) error {
	return adapter.engine.PurgeUnlinked(ctx)
}

func (adapter realEngine) BuildLive(ctx context.Context, serverID string, startup bool) (int, error) {
	return adapter.engine.BuildLive(ctx, serverID, startup)
}

func (adapter realEngine) BuildHistory(ctx context.Context) (bool, error) {
	return adapter.engine.BuildHistory(ctx)
}

func (adapter realEngine) Pending(ctx context.Context, stream string) (*Batch, error) {
	batch, err := adapter.engine.Pending(ctx, stream)
	if err != nil || batch == nil {
		return nil, err
	}
	return &Batch{ID: batch.ID, Stream: batch.Stream, Sequence: batch.Sequence, BatchID: batch.BatchID, Epoch: batch.Epoch,
		Body: batch.Body, RecordCount: batch.RecordCount, Complete: batch.Complete}, nil
}

func (adapter realEngine) Accepted(ctx context.Context, batch *Batch) error {
	return adapter.engine.Accepted(ctx, toEngineBatch(batch))
}

func (adapter realEngine) Split(ctx context.Context, batch *Batch) error {
	return adapter.engine.Split(ctx, toEngineBatch(batch))
}

func toEngineBatch(batch *Batch) *engine.Batch {
	if batch == nil {
		return nil
	}
	return &engine.Batch{ID: batch.ID, Stream: batch.Stream, Sequence: batch.Sequence, BatchID: batch.BatchID,
		Epoch: batch.Epoch, Body: batch.Body, RecordCount: batch.RecordCount, Complete: batch.Complete}
}
