package contractsumincrease

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountContractDiffs(ctx context.Context, arg db.CountContractDiffsParams) (int64, error)
	DeleteIndicatorResponseCacheByIndicator(ctx context.Context, indicator string) error
	GetAvailableTradeMethodsContractSumIncrease(ctx context.Context) ([]string, error)
	GetAvailableYearsContractSumIncrease(ctx context.Context) ([]int32, error)
	GetCompanyByBIN(ctx context.Context, bin string) (db.GetCompanyByBINRow, error)
	GetContractDiffByRootID(ctx context.Context, arg db.GetContractDiffByRootIDParams) (db.GetContractDiffByRootIDRow, error)
	GetContractDiffs(ctx context.Context, arg db.GetContractDiffsParams) ([]db.GetContractDiffsRow, error)
	GetContractDiffsAll(ctx context.Context, arg db.GetContractDiffsAllParams) ([]db.GetContractDiffsAllRow, error)
	GetContractSumIncreaseLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	GetContractsByRootID(ctx context.Context, rootID int64) ([]db.GetContractsByRootIDRow, error)
	GetIndicatorAnalyticsLastUpdatedAt(ctx context.Context, indicator string) (pgtype.Timestamptz, error)
	ListContractDiffsExportBatch(ctx context.Context, arg db.ListContractDiffsExportBatchParams) ([]db.ListContractDiffsExportBatchRow, error)
	ProcessContractDiffs(ctx context.Context, arg db.ProcessContractDiffsParams) (db.ProcessContractDiffsRow, error)
	UpdateContractDiff(ctx context.Context, arg db.UpdateContractDiffParams) error
}
