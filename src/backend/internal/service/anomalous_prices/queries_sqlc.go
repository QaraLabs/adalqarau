package anomalousprices

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountAnomalousPrices(ctx context.Context, arg db.CountAnomalousPricesParams) (int64, error)
	CountDefaultAnomalousPrices(ctx context.Context, arg db.CountDefaultAnomalousPricesParams) (int64, error)
	DeleteIndicatorResponseCacheByIndicator(ctx context.Context, indicator string) error
	GetAnomalousPriceComparison(ctx context.Context, arg db.GetAnomalousPriceComparisonParams) (db.GetAnomalousPriceComparisonRow, error)
	GetAnomalousPrices(ctx context.Context, arg db.GetAnomalousPricesParams) ([]db.GetAnomalousPricesRow, error)
	GetAnomalousPricesLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	GetIndicatorAnalyticsLastUpdatedAt(ctx context.Context, indicator string) (pgtype.Timestamptz, error)
	ListAnomalousPricesYears(ctx context.Context) ([]int32, error)
	ListAnomalousPricesExportBatch(ctx context.Context, arg db.ListAnomalousPricesExportBatchParams) ([]db.ListAnomalousPricesExportBatchRow, error)
	ListAvailableAnomalousPriceYears(ctx context.Context) ([]int32, error)
	ListDefaultAnomalousPrices(ctx context.Context, arg db.ListDefaultAnomalousPricesParams) ([]db.ListDefaultAnomalousPricesRow, error)
	ProcessAnomalousPrices(ctx context.Context, arg db.ProcessAnomalousPricesParams) error
	SetAnomalousPricesStatementTimeout(ctx context.Context, value string) error
	UpdateAnomalousPriceStatus(ctx context.Context, arg db.UpdateAnomalousPriceStatusParams) error
}
