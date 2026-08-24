package unitquantityanomalies

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CountUnitQuantityAnomalies(context.Context, db.CountUnitQuantityAnomaliesParams) (int64, error)
	CountUnitQuantityAnomalyComparison(context.Context, db.CountUnitQuantityAnomalyComparisonParams) (int64, error)
	GetUnitQuantityAnomaliesLastUpdated(context.Context) (pgtype.Timestamptz, error)
	GetUnitQuantityAnomalyForComparison(context.Context, db.GetUnitQuantityAnomalyForComparisonParams) (db.GetUnitQuantityAnomalyForComparisonRow, error)
	ListUnitQuantityAnomalies(context.Context, db.ListUnitQuantityAnomaliesParams) ([]db.ListUnitQuantityAnomaliesRow, error)
	ListUnitQuantityAnomalyComparison(context.Context, db.ListUnitQuantityAnomalyComparisonParams) ([]db.ListUnitQuantityAnomalyComparisonRow, error)
	ListUnitQuantityAnomalyYears(context.Context) ([]int32, error)
	ProcessUnitQuantityAnomalies(context.Context, db.ProcessUnitQuantityAnomaliesParams) (db.ProcessUnitQuantityAnomaliesRow, error)
}
