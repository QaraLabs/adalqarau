package suspiciouscontracts

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	AcquireE2EAdvisoryLock(ctx context.Context, lockKey int64) error
	CleanupSuspiciousScoreHistory(ctx context.Context, keepDays int32) error
	CompleteSuspiciousRecalculationGeneration(ctx context.Context, generation int64) error
	DeleteSuspiciousScoresInFinalStatuses(ctx context.Context, finalStatusIDs []int64) error
	DeleteSuspiciousScoresOutsidePreventiveStatuses(ctx context.Context, preventiveStatusIDs []int64) error
	EnsureSuspiciousIndicatorWeight(ctx context.Context, arg db.EnsureSuspiciousIndicatorWeightParams) error
	GetSuspiciousContractScoresLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetSuspiciousRecalculationGeneration(ctx context.Context) (int64, error)
	GetSuspiciousScoreSnapshot(ctx context.Context, contractID int64) (db.GetSuspiciousScoreSnapshotRow, error)
	HasPartnershipIntensityTable(ctx context.Context, arg db.HasPartnershipIntensityTableParams) (bool, error)
	InsertSuspiciousScoreHistory(ctx context.Context, arg db.InsertSuspiciousScoreHistoryParams) error
	ListSuspiciousContracts(ctx context.Context, arg db.ListSuspiciousContractsParams) ([]db.ListSuspiciousContractsRow, error)
	ListSuspiciousContractsExportBatch(ctx context.Context, arg db.ListSuspiciousContractsExportBatchParams) ([]db.ListSuspiciousContractsExportBatchRow, error)
	ListSuspiciousContractFilterYears(ctx context.Context) ([]int32, error)
	ListSuspiciousContractFilterTradeMethods(ctx context.Context) ([]string, error)
	ListSuspiciousIndicatorWeights(ctx context.Context) ([]db.ListSuspiciousIndicatorWeightsRow, error)
	ListSuspiciousRecalcCandidatesWithPartnership(ctx context.Context, arg db.ListSuspiciousRecalcCandidatesWithPartnershipParams) ([]db.ListSuspiciousRecalcCandidatesWithPartnershipRow, error)
	ListSuspiciousRecalcCandidatesWithoutPartnership(ctx context.Context, arg db.ListSuspiciousRecalcCandidatesWithoutPartnershipParams) ([]db.ListSuspiciousRecalcCandidatesWithoutPartnershipRow, error)
	ListSuspiciousScoreHistory(ctx context.Context, arg db.ListSuspiciousScoreHistoryParams) ([]db.ListSuspiciousScoreHistoryRow, error)
	RefreshCompanyRiskTrendView(ctx context.Context) error
	RefreshCompanyRiskView(ctx context.Context) error
	SuspiciousContractExistsForRegions(ctx context.Context, arg db.SuspiciousContractExistsForRegionsParams) (bool, error)
	UpsertSuspiciousContractScore(ctx context.Context, arg db.UpsertSuspiciousContractScoreParams) error
	UpsertSuspiciousCronInfo(ctx context.Context, arg db.UpsertSuspiciousCronInfoParams) error
}
