package contractfragmentation

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountContractFragmentations(ctx context.Context, arg db.CountContractFragmentationsParams) (int64, error)
	DeleteIndicatorResponseCacheByIndicator(ctx context.Context, indicator string) error
	GetAvailableTradeMethodsContractFragmentation(ctx context.Context) ([]string, error)
	GetAvailableYearsContractFragmentation(ctx context.Context) ([]int32, error)
	GetContractFragmentationLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	GetContractFragmentations(ctx context.Context, arg db.GetContractFragmentationsParams) ([]db.GetContractFragmentationsRow, error)
	GetContractFragmentationsAll(ctx context.Context, arg db.GetContractFragmentationsAllParams) ([]db.GetContractFragmentationsAllRow, error)
	GetContractFragmentationsDefaultSort(ctx context.Context, arg db.GetContractFragmentationsDefaultSortParams) ([]db.GetContractFragmentationsDefaultSortRow, error)
	GetIndicatorAnalyticsLastUpdatedAt(ctx context.Context, indicator string) (pgtype.Timestamptz, error)
	GetLastProcessedID(ctx context.Context, entityType string) (*int64, error)
	GetMaxContractID(ctx context.Context) (int64, error)
	ListContractFragmentationContracts(ctx context.Context, ids []int64) ([]db.ListContractFragmentationContractsRow, error)
	ListContractFragmentationsExportBatch(ctx context.Context, arg db.ListContractFragmentationsExportBatchParams) ([]db.ListContractFragmentationsExportBatchRow, error)
	ListDefaultContractFragmentations(ctx context.Context, arg db.ListDefaultContractFragmentationsParams) ([]db.ListDefaultContractFragmentationsRow, error)
	ProcessContractFragmentations(ctx context.Context, arg db.ProcessContractFragmentationsParams) (db.ProcessContractFragmentationsRow, error)
	UpdateContractFragmentationStatus(ctx context.Context, arg db.UpdateContractFragmentationStatusParams) error
	UpsertLastProcessedID(ctx context.Context, arg db.UpsertLastProcessedIDParams) error
}
