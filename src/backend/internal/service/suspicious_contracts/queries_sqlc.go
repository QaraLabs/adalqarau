package suspiciouscontracts

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CleanupSuspiciousScoreHistory(ctx context.Context, keepDays int32) error
	CountSuspiciousFinalVerdicts(ctx context.Context, finalVerdicts []string) (int32, error)
	DeleteSuspiciousScoresInFinalStatuses(ctx context.Context, finalStatusIDs []int64) error
	DeleteSuspiciousScoresOutsidePreventiveStatuses(ctx context.Context, preventiveStatusIDs []int64) error
	EnsureSuspiciousIndicatorWeight(ctx context.Context, arg db.EnsureSuspiciousIndicatorWeightParams) error
	GetSuspiciousScoreSnapshot(ctx context.Context, contractID int64) (db.GetSuspiciousScoreSnapshotRow, error)
	HasPartnershipIntensityTable(ctx context.Context, arg db.HasPartnershipIntensityTableParams) (bool, error)
	InsertSuspiciousIndicatorWeightHistory(ctx context.Context, arg db.InsertSuspiciousIndicatorWeightHistoryParams) error
	InsertSuspiciousScoreHistory(ctx context.Context, arg db.InsertSuspiciousScoreHistoryParams) error
	ListSuspiciousFeedbackAggregates(ctx context.Context, arg db.ListSuspiciousFeedbackAggregatesParams) ([]db.ListSuspiciousFeedbackAggregatesRow, error)
	ListSuspiciousIndicatorWeights(ctx context.Context) ([]db.IndicatorWeight, error)
	ListSuspiciousLogisticSamples(ctx context.Context, finalVerdicts []string) ([]db.ListSuspiciousLogisticSamplesRow, error)
	ListSuspiciousRecalcCandidatesWithPartnership(ctx context.Context, arg db.ListSuspiciousRecalcCandidatesWithPartnershipParams) ([]db.ListSuspiciousRecalcCandidatesWithPartnershipRow, error)
	ListSuspiciousRecalcCandidatesWithoutPartnership(ctx context.Context, arg db.ListSuspiciousRecalcCandidatesWithoutPartnershipParams) ([]db.ListSuspiciousRecalcCandidatesWithoutPartnershipRow, error)
	RefreshCompanyRiskTrendView(ctx context.Context) error
	RefreshCompanyRiskView(ctx context.Context) error
	UpdateSuspiciousIndicatorWeight(ctx context.Context, arg db.UpdateSuspiciousIndicatorWeightParams) error
	UpsertSuspiciousContractScore(ctx context.Context, arg db.UpsertSuspiciousContractScoreParams) error
	UpsertSuspiciousCronInfo(ctx context.Context, arg db.UpsertSuspiciousCronInfoParams) error
}
