package enstrupricedata

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	BumpIngestionGeneration(ctx context.Context) error
	GetLastProcessedID(ctx context.Context, entityType string) (*int64, error)
	HasPriceData(ctx context.Context, arg db.HasPriceDataParams) (bool, error)
	ListContractPlansBatch(ctx context.Context, arg db.ListContractPlansBatchParams) ([]db.ListContractPlansBatchRow, error)
	ListDistinctEnstruCodes(ctx context.Context, arg db.ListDistinctEnstruCodesParams) ([]db.ListDistinctEnstruCodesRow, error)
	ListDistinctUnitsForEnstru(ctx context.Context, refEnstruCode *string) ([]*string, error)
	ListExistingEnstruYears(ctx context.Context, arg db.ListExistingEnstruYearsParams) ([]int32, error)
	UpsertLastProcessedID(ctx context.Context, arg db.UpsertLastProcessedIDParams) error
	UpsertPriceData(ctx context.Context, arg db.UpsertPriceDataParams) (int64, error)
}
