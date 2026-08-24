package partnershipintensity

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountPartnershipContracts(ctx context.Context, arg db.CountPartnershipContractsParams) (int64, error)
	CountPartnershipIntensities(ctx context.Context, arg db.CountPartnershipIntensitiesParams) (int64, error)
	GetIndicatorAnalyticsLastUpdatedAt(ctx context.Context, indicator string) (pgtype.Timestamptz, error)
	GetPartnershipIntensityLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	ListPartnershipContracts(ctx context.Context, arg db.ListPartnershipContractsParams) ([]db.ListPartnershipContractsRow, error)
	ListPartnershipIntensities(ctx context.Context, arg db.ListPartnershipIntensitiesParams) ([]db.ListPartnershipIntensitiesRow, error)
	ListPartnershipIntensitiesDefault(ctx context.Context, arg db.ListPartnershipIntensitiesDefaultParams) ([]db.ListPartnershipIntensitiesDefaultRow, error)
	ListPartnershipIntensitiesAll(ctx context.Context, arg db.ListPartnershipIntensitiesAllParams) ([]db.ListPartnershipIntensitiesAllRow, error)
	ListPartnershipIntensitiesExportBatch(ctx context.Context, arg db.ListPartnershipIntensitiesExportBatchParams) ([]db.ListPartnershipIntensitiesExportBatchRow, error)
	ListPartnershipIntensityYears(ctx context.Context) ([]int32, error)
	ProcessPartnershipIntensityBasePairsByYear(ctx context.Context) error
	UpdatePartnershipIntensityCustomerPercentageByYear(ctx context.Context) error
	UpdatePartnershipIntensityHiddenByYear(ctx context.Context, arg db.UpdatePartnershipIntensityHiddenByYearParams) error
	UpdatePartnershipIntensitySupplierPercentageByYear(ctx context.Context) error
}
