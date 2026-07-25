package superdumping

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountDumpingContracts(ctx context.Context, arg db.CountDumpingContractsParams) (int64, error)
	DeleteIndicatorResponseCacheByIndicator(ctx context.Context, indicator string) error
	GetAvailableTradeMethodsSuperDumping(ctx context.Context) ([]string, error)
	GetAvailableYearsSuperDumping(ctx context.Context) ([]int32, error)
	GetDumpingContracts(ctx context.Context, arg db.GetDumpingContractsParams) ([]db.GetDumpingContractsRow, error)
	GetDumpingContractsAll(ctx context.Context, arg db.GetDumpingContractsAllParams) ([]db.GetDumpingContractsAllRow, error)
	GetIndicatorAnalyticsLastUpdatedAt(ctx context.Context, indicator string) (pgtype.Timestamptz, error)
	GetSuperDumpingLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	ListDumpingContractsExportBatch(ctx context.Context, arg db.ListDumpingContractsExportBatchParams) ([]db.ListDumpingContractsExportBatchRow, error)
	ProcessDumpingContracts(ctx context.Context, arg db.ProcessDumpingContractsParams) (db.ProcessDumpingContractsRow, error)
	UpdateDumpingContract(ctx context.Context, arg db.UpdateDumpingContractParams) error
}
