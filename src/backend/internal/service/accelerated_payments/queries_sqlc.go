package acceleratedpayments

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountProblematicContracts(ctx context.Context, arg db.CountProblematicContractsParams) (int64, error)
	DeleteIndicatorResponseCacheByIndicator(ctx context.Context, indicator string) error
	GetAcceleratedPaymentsLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	GetAvailableTradeMethodsAcceleratedPayments(ctx context.Context) ([]string, error)
	GetAvailableYearsAcceleratedPayments(ctx context.Context) ([]int32, error)
	GetIndicatorAnalyticsLastUpdatedAt(ctx context.Context, indicator string) (pgtype.Timestamptz, error)
	GetProblematicContracts(ctx context.Context, arg db.GetProblematicContractsParams) ([]db.GetProblematicContractsRow, error)
	GetProblematicContractsAll(ctx context.Context, arg db.GetProblematicContractsAllParams) ([]db.GetProblematicContractsAllRow, error)
	ListProblematicContractsExportBatch(ctx context.Context, arg db.ListProblematicContractsExportBatchParams) ([]db.ListProblematicContractsExportBatchRow, error)
	ProcessProblematicContracts(ctx context.Context, arg db.ProcessProblematicContractsParams) (db.ProcessProblematicContractsRow, error)
	UpdateProblematicContract(ctx context.Context, arg db.UpdateProblematicContractParams) error
}
