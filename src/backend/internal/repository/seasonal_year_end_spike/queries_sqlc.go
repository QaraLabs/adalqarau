package seasonalyearendspike

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CountSeasonalYearEndSpikes(context.Context, db.CountSeasonalYearEndSpikesParams) (int64, error)
	GetSeasonalYearEndSpikeLastUpdated(context.Context) (pgtype.Timestamptz, error)
	ListSeasonalYearEndSpikeYears(context.Context) ([]int32, error)
	ListSeasonalYearEndSpikes(context.Context, db.ListSeasonalYearEndSpikesParams) ([]db.ListSeasonalYearEndSpikesRow, error)
	ProcessSeasonalYearEndSpike(context.Context, db.ProcessSeasonalYearEndSpikeParams) (db.ProcessSeasonalYearEndSpikeRow, error)
}
