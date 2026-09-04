package owsjournalshadow

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	shadowservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/owsjournalshadow"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CompareOWSJournalContracts(context.Context, db.CompareOWSJournalContractsParams) (db.CompareOWSJournalContractsRow, error)
	UpsertOWSJournalShadowDaily(context.Context, db.UpsertOWSJournalShadowDailyParams) error
	DeleteExpiredOWSJournalShadowDaily(context.Context, int32) (int64, error)
}

type Repository struct {
	queries Queries
}

func New(queries Queries) *Repository { return &Repository{queries: queries} }

func (repository *Repository) Compare(
	ctx context.Context,
	ids []int64,
	actionTimes []time.Time,
	deleted []bool,
) (shadowservice.Comparison, error) {
	timestamps := make([]pgtype.Timestamptz, len(actionTimes))
	for index, actionTime := range actionTimes {
		timestamps[index] = pgtype.Timestamptz{Time: actionTime, Valid: true}
	}
	row, err := repository.queries.CompareOWSJournalContracts(ctx, db.CompareOWSJournalContractsParams{
		ContractIds: ids,
		ActionTimes: timestamps,
		Deleted:     deleted,
	})
	if err != nil {
		return shadowservice.Comparison{}, fmt.Errorf("compare OWS journal contracts: %w", err)
	}
	return shadowservice.Comparison{
		UpdatedContracts:      row.UpdatedContracts,
		DeletedContracts:      row.DeletedContracts,
		CurrentContracts:      row.CurrentContracts,
		StaleContracts:        row.StaleContracts,
		MissingContracts:      row.MissingContracts,
		UnreconciledDeletions: row.UnreconciledDeletions,
	}, nil
}

func (repository *Repository) Save(ctx context.Context, summary shadowservice.Summary) error {
	err := repository.queries.UpsertOWSJournalShadowDaily(ctx, db.UpsertOWSJournalShadowDailyParams{
		ObservedDate:          pgtype.Date{Time: summary.ObservedDate, Valid: true},
		Pages:                 int32(summary.Pages),
		Events:                summary.Events,
		ContractEvents:        summary.ContractEvents,
		InvalidContractEvents: summary.InvalidContractEvents,
		UpdatedContracts:      summary.UpdatedContracts,
		DeletedContracts:      summary.DeletedContracts,
		CurrentContracts:      summary.CurrentContracts,
		StaleContracts:        summary.StaleContracts,
		MissingContracts:      summary.MissingContracts,
		UnreconciledDeletions: summary.UnreconciledDeletions,
		NetworkRetries:        int32(summary.NetworkRetries),
		TimeoutRetries:        int32(summary.TimeoutRetries),
		RateLimitRetries:      int32(summary.RateLimitRetries),
		ServerRetries:         int32(summary.ServerRetries),
		DecodeRetries:         int32(summary.DecodeRetries),
	})
	if err != nil {
		return fmt.Errorf("upsert OWS journal shadow summary: %w", err)
	}
	return nil
}

func (repository *Repository) DeleteExpired(ctx context.Context, retentionDays int) (int64, error) {
	deleted, err := repository.queries.DeleteExpiredOWSJournalShadowDaily(ctx, int32(retentionDays))
	if err != nil {
		return 0, fmt.Errorf("delete expired OWS journal shadow summaries: %w", err)
	}
	return deleted, nil
}
