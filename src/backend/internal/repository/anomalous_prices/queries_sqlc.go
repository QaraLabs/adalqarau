package anomalousprices

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountAnomalousPrices(ctx context.Context, arg db.CountAnomalousPricesParams) (int64, error)
	CountAnomalousPricesByYear(ctx context.Context, yearID int32) (int64, error)
	CountAnomalousPricesByYearRegion(ctx context.Context, arg db.CountAnomalousPricesByYearRegionParams) (int64, error)
	CountAnomalousPricesByYearRegions(ctx context.Context, arg db.CountAnomalousPricesByYearRegionsParams) (int64, error)
	GetAnomalousPriceComparison(ctx context.Context, arg db.GetAnomalousPriceComparisonParams) (db.GetAnomalousPriceComparisonRow, error)
	GetAnomalousPrices(ctx context.Context, arg db.GetAnomalousPricesParams) ([]db.GetAnomalousPricesRow, error)
	GetAnomalousPricesByYear(ctx context.Context, arg db.GetAnomalousPricesByYearParams) ([]db.GetAnomalousPricesByYearRow, error)
	GetAnomalousPricesByYearRegion(ctx context.Context, arg db.GetAnomalousPricesByYearRegionParams) ([]db.GetAnomalousPricesByYearRegionRow, error)
	GetAnomalousPricesByYearRegions(ctx context.Context, arg db.GetAnomalousPricesByYearRegionsParams) ([]db.GetAnomalousPricesByYearRegionsRow, error)
	GetAnomalousPricesLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	GetIndicatorAnalyticsLastUpdatedAt(ctx context.Context, indicator string) (pgtype.Timestamptz, error)
	ListAnomalousPricesYears(ctx context.Context) ([]int32, error)
	ListAnomalousPricesExportBatch(ctx context.Context, arg db.ListAnomalousPricesExportBatchParams) ([]db.ListAnomalousPricesExportBatchRow, error)
	ListAvailableAnomalousPriceYears(ctx context.Context) ([]int32, error)
	ProcessAnomalousPrices(ctx context.Context, arg db.ProcessAnomalousPricesParams) error
	SetAnomalousPricesStatementTimeout(ctx context.Context, value string) error
}
