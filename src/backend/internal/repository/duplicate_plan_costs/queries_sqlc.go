package duplicateplancosts

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CountDuplicatePlanCosts(context.Context, db.CountDuplicatePlanCostsParams) (int64, error)
	GetDuplicatePlanCostsLastUpdated(context.Context) (pgtype.Timestamptz, error)
	ListDuplicatePlanCostYears(context.Context) ([]int32, error)
	ListDuplicatePlanCosts(context.Context, db.ListDuplicatePlanCostsParams) ([]db.ListDuplicatePlanCostsRow, error)
	ProcessDuplicatePlanCosts(context.Context, int32) (db.ProcessDuplicatePlanCostsRow, error)
}
