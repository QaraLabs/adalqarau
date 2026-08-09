package jointbidders

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	AbortJointBiddersRecalculation(ctx context.Context, arg db.AbortJointBiddersRecalculationParams) (bool, error)
	CleanupRetainedJointBiddersRecalculations(ctx context.Context) error
	CheckJointBiddersPacketCapacity(ctx context.Context, runID int64) (db.CheckJointBiddersPacketCapacityRow, error)
	CountJointBidderContracts(ctx context.Context, arg db.CountJointBidderContractsParams) (int64, error)
	CountJointBiddersPairs(ctx context.Context, arg db.CountJointBiddersPairsParams) (int64, error)
	CountJointBiddersTriples(ctx context.Context, arg db.CountJointBiddersTriplesParams) (int64, error)
	GetIndicatorAnalyticsLastUpdatedAt(ctx context.Context, indicator string) (pgtype.Timestamptz, error)
	GetJointBiddersLastUpdatedAt(ctx context.Context) (pgtype.Timestamptz, error)
	GetJointBiddersPairs(ctx context.Context, arg db.GetJointBiddersPairsParams) ([]db.GetJointBiddersPairsRow, error)
	GetJointBiddersPairsAll(ctx context.Context, arg db.GetJointBiddersPairsAllParams) ([]db.GetJointBiddersPairsAllRow, error)
	GetJointBiddersTriples(ctx context.Context, arg db.GetJointBiddersTriplesParams) ([]db.GetJointBiddersTriplesRow, error)
	GetJointBiddersTriplesAll(ctx context.Context, arg db.GetJointBiddersTriplesAllParams) ([]db.GetJointBiddersTriplesAllRow, error)
	ListJointBidderContracts(ctx context.Context, arg db.ListJointBidderContractsParams) ([]db.ListJointBidderContractsRow, error)
	ListIncompleteJointBiddersBatches(ctx context.Context, arg db.ListIncompleteJointBiddersBatchesParams) ([]db.ListIncompleteJointBiddersBatchesRow, error)
	ListJointBiddersYears(ctx context.Context) ([]int32, error)
	ListJointBiddersPairsExportBatch(ctx context.Context, arg db.ListJointBiddersPairsExportBatchParams) ([]db.ListJointBiddersPairsExportBatchRow, error)
	ListJointBiddersTriplesExportBatch(ctx context.Context, arg db.ListJointBiddersTriplesExportBatchParams) ([]db.ListJointBiddersTriplesExportBatchRow, error)
	MarkJointBiddersAnalyticsCompleted(ctx context.Context) (int64, error)
	MarkJointBiddersRecalculationFailed(ctx context.Context, arg db.MarkJointBiddersRecalculationFailedParams) (bool, error)
	PrepareJointBiddersMembershipSnapshot(ctx context.Context, runID int64) (db.PrepareJointBiddersMembershipSnapshotRow, error)
	PreflightJointBiddersRecalculation(ctx context.Context, runID int64) (db.PreflightJointBiddersRecalculationRow, error)
	ProcessJointBiddersPairBatch(ctx context.Context, arg db.ProcessJointBiddersPairBatchParams) (db.ProcessJointBiddersPairBatchRow, error)
	ProcessJointBiddersCollusion(ctx context.Context, arg db.ProcessJointBiddersCollusionParams) (db.ProcessJointBiddersCollusionRow, error)
	ProcessJointBiddersTripleBatch(ctx context.Context, arg db.ProcessJointBiddersTripleBatchParams) (db.ProcessJointBiddersTripleBatchRow, error)
	PublishJointBiddersCollusion(ctx context.Context, runID int64) (int32, error)
	PublishJointBiddersRecalculation(ctx context.Context, runID int64) (db.PublishJointBiddersRecalculationRow, error)
	StartOrResumeJointBiddersRecalculation(ctx context.Context, arg db.StartOrResumeJointBiddersRecalculationParams) (db.StartOrResumeJointBiddersRecalculationRow, error)
}
