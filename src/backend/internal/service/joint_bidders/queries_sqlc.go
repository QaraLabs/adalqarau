package jointbidders

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CountJointBidderContracts(ctx context.Context, arg db.CountJointBidderContractsParams) (int64, error)
	CountJointBiddersPairs(ctx context.Context, arg db.CountJointBiddersPairsParams) (int64, error)
	CountJointBiddersTriples(ctx context.Context, arg db.CountJointBiddersTriplesParams) (int64, error)
	DeleteIndicatorResponseCacheByIndicator(ctx context.Context, indicator string) error
	GetIndicatorAnalyticsLastUpdatedAt(ctx context.Context, indicator string) (pgtype.Timestamptz, error)
	GetJointBiddersLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	GetJointBiddersPairs(ctx context.Context, arg db.GetJointBiddersPairsParams) ([]db.GetJointBiddersPairsRow, error)
	GetJointBiddersPairsAll(ctx context.Context, arg db.GetJointBiddersPairsAllParams) ([]db.GetJointBiddersPairsAllRow, error)
	GetJointBiddersTriples(ctx context.Context, arg db.GetJointBiddersTriplesParams) ([]db.GetJointBiddersTriplesRow, error)
	GetJointBiddersTriplesAll(ctx context.Context, arg db.GetJointBiddersTriplesAllParams) ([]db.GetJointBiddersTriplesAllRow, error)
	ListJointBidderContracts(ctx context.Context, arg db.ListJointBidderContractsParams) ([]db.ListJointBidderContractsRow, error)
	ListJointBiddersYears(ctx context.Context) ([]int32, error)
	ProcessJointBiddersPairsByYear(ctx context.Context, threshold float64) (db.ProcessJointBiddersPairsByYearRow, error)
	ProcessJointBiddersTriplesForYear(ctx context.Context, arg db.ProcessJointBiddersTriplesForYearParams) (db.ProcessJointBiddersTriplesForYearRow, error)
	UpdateJointBiddersPairStatus(ctx context.Context, arg db.UpdateJointBiddersPairStatusParams) error
	UpdateJointBiddersTripleStatus(ctx context.Context, arg db.UpdateJointBiddersTripleStatusParams) error
}
