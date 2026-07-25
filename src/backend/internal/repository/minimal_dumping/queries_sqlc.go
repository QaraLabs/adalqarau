package minimaldumping

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountMinimalDumpingContracts(ctx context.Context, arg db.CountMinimalDumpingContractsParams) (int64, error)
	DeleteIndicatorResponseCacheByIndicator(ctx context.Context, indicator string) error
	GetAvailableTradeMethodsMinimalDumping(ctx context.Context) ([]string, error)
	GetAvailableYearsMinimalDumping(ctx context.Context) ([]int32, error)
	GetIndicatorAnalyticsLastUpdatedAt(ctx context.Context, indicator string) (pgtype.Timestamptz, error)
	GetMinimalDumpingContracts(ctx context.Context, arg db.GetMinimalDumpingContractsParams) ([]db.GetMinimalDumpingContractsRow, error)
	GetMinimalDumpingContractsAll(ctx context.Context, arg db.GetMinimalDumpingContractsAllParams) ([]db.GetMinimalDumpingContractsAllRow, error)
	GetMinimalDumpingLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	ListMinimalDumpingContractsExportBatch(ctx context.Context, arg db.ListMinimalDumpingContractsExportBatchParams) ([]db.ListMinimalDumpingContractsExportBatchRow, error)
	ProcessMinimalDumpingContracts(ctx context.Context, arg db.ProcessMinimalDumpingContractsParams) (db.ProcessMinimalDumpingContractsRow, error)
	UpdateMinimalDumpingContract(ctx context.Context, arg db.UpdateMinimalDumpingContractParams) error
}

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }
