package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	modelcontract "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	"github.com/jackc/pgx/v5"
)

type AllIndicatorsQueries interface {
	SetAllIndicatorsSnapshotStatementTimeout(context.Context, string) error
	contractrepo.Queries
}

type snapshotTxSource interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type AllIndicatorsSnapshotRepository struct {
	txSource     snapshotTxSource
	queriesForTx func(pgx.Tx) AllIndicatorsQueries
}

func NewAllIndicatorsSnapshotRepository(txSource snapshotTxSource, queriesForTx func(pgx.Tx) AllIndicatorsQueries) *AllIndicatorsSnapshotRepository {
	return &AllIndicatorsSnapshotRepository{txSource: txSource, queriesForTx: queriesForTx}
}

// AllIndicatorsSnapshot is one read-only, repeatable-read view of the
// contract facts an export reads: the contract and payment sheets, and the
// company names the indicator sheets are enriched with.
type AllIndicatorsSnapshot struct {
	ctx       context.Context
	cancel    context.CancelFunc
	tx        pgx.Tx
	contract  *contractrepo.Repository
	closeOnce sync.Once
	closeErr  error
}

func (r *AllIndicatorsSnapshotRepository) Open(ctx context.Context, deadline time.Duration) (*AllIndicatorsSnapshot, error) {
	if r == nil || r.txSource == nil || r.queriesForTx == nil {
		return nil, errors.New("all-indicators snapshot repository is not configured")
	}
	if deadline <= 0 {
		return nil, errors.New("all-indicators snapshot deadline is not configured")
	}
	snapshotCtx, cancel := context.WithTimeout(ctx, deadline)
	tx, err := r.txSource.BeginTx(snapshotCtx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("begin all-indicators snapshot: %w", err)
	}
	queries := r.queriesForTx(tx)
	if err = queries.SetAllIndicatorsSnapshotStatementTimeout(snapshotCtx, strconv.FormatInt(deadline.Milliseconds(), 10)+"ms"); err != nil {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		rollbackErr := tx.Rollback(cleanupCtx)
		cleanupCancel()
		cancel()
		return nil, errors.Join(fmt.Errorf("set all-indicators transaction timeout: %w", err), rollbackErr)
	}
	return &AllIndicatorsSnapshot{
		ctx: snapshotCtx, cancel: cancel, tx: tx,
		contract: contractrepo.NewRepository(queries, nil, nil),
	}, nil
}

func (s *AllIndicatorsSnapshot) Close() error {
	s.closeOnce.Do(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.closeErr = s.tx.Rollback(cleanupCtx)
		s.cancel()
		if errors.Is(s.closeErr, pgx.ErrTxClosed) {
			s.closeErr = nil
		}
	})
	return s.closeErr
}

func (s *AllIndicatorsSnapshot) ListContracts(_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]modelcontract.Contract, error) {
	return s.contract.ListContractsExportBatch(s.ctx, filter, afterID, limit)
}

func (s *AllIndicatorsSnapshot) ListContractPayments(_ context.Context, filter export.GetIndicatorFilter, afterContractID int64, afterPayDate string, limit int32) ([]modelcontract.Payment, error) {
	return s.contract.ListContractPaymentsExportBatch(s.ctx, filter, afterContractID, afterPayDate, limit)
}

// Transaction lets composition bind the individual export services (including
// enrichment) to the same bounded snapshot. The caller must close the snapshot.
func (s *AllIndicatorsSnapshot) Transaction() pgx.Tx { return s.tx }

// Context is bounded by the snapshot's deadline and cancelled when it closes,
// so reads composed alongside the snapshot end with it.
func (s *AllIndicatorsSnapshot) Context() context.Context { return s.ctx }
