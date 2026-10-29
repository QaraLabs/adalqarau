package argus

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
	suspiciouscontractsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	suspiciouscontractsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/suspicious_contracts"
)

// ModuleSuspiciousContracts routes the scored contract list.
const ModuleSuspiciousContracts = "suspicious_contracts"

// suspiciousContractsRouted reads the scored list and the score history from
// Argus. Contract execution details, indicator weights, and the PostgreSQL
// scoring job stay in PostgreSQL: execution details read raw contract chains
// rather than scores.
type suspiciousContractsRouted struct {
	suspiciouscontractsservice.Repository
	reads *argusadapter.SuspiciousContractReads
}

func (r suspiciousContractsRouted) ListContracts(
	ctx context.Context,
	filter suspiciouscontractsmodel.ListFilter,
	preventiveStatusIDs, finalStatusIDs []int64,
) ([]suspiciouscontractsmodel.Contract, int64, *time.Time, error) {
	return r.reads.ListContracts(ctx, filter, preventiveStatusIDs, finalStatusIDs)
}

func (r suspiciousContractsRouted) ListExportBatch(
	ctx context.Context,
	filter suspiciouscontractsmodel.ListFilter,
	allowedRegionIDs []int64,
	afterID int64,
	limit int32,
	preventiveStatusIDs, finalStatusIDs []int64,
) ([]suspiciouscontractsmodel.Contract, error) {
	return r.reads.ListExportBatch(ctx, filter, allowedRegionIDs, afterID, limit, preventiveStatusIDs, finalStatusIDs)
}

func (r suspiciousContractsRouted) ListFilterOptions(ctx context.Context) ([]int32, []string, error) {
	return r.reads.ListFilterOptions(ctx)
}

func (r suspiciousContractsRouted) ScoringBackfillInProgress(ctx context.Context) (bool, error) {
	return r.reads.ScoringBackfillInProgress(ctx)
}

func (r suspiciousContractsRouted) GetScoreHistory(
	ctx context.Context,
	contractID int64,
	fromDate, toDate *time.Time,
	limit int,
	allowedRegionIDs []int64,
) ([]suspiciouscontractsmodel.ScoreHistoryPoint, error) {
	return r.reads.GetScoreHistory(ctx, contractID, fromDate, toDate, limit, allowedRegionIDs)
}

// SuspiciousContractsRepository returns the repository the
// suspicious-contracts service reads through.
func SuspiciousContractsRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres suspiciouscontractsservice.Repository,
) suspiciouscontractsservice.Repository {
	if !routed(cfg, client, ModuleSuspiciousContracts) {
		return postgres
	}
	return suspiciousContractsRouted{Repository: postgres, reads: client.SuspiciousContractReads()}
}
