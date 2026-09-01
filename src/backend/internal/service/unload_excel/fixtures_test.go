package unloadexcel

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

// newTestService preserves concise fixtures for behavior tests while
// production construction is exercised through NewService and NewWorker.
func newTestService(
	repo Repository,
	contractDiff ContractDiffExportSource,
	customerSupplierPair CustomerSupplierPairExportSource,
	problematicContracts ProblematicContractExportSource,
	dumpingContracts DumpingContractExportSource,
	minimalDumpingContracts MinimalDumpingContractExportSource,
	frequentCobidders FrequentCobidderExportSource,
	anomalousPrices AnomalousPriceExportSource,
	contractFragmentation ContractFragmentationExportSource,
	suspiciousContracts SuspiciousContractExportSource,
	s3 S3,
	_ config.ObjectStorage,
	telegram TelegramService,
	secretKey string,
) *Service {
	return &Service{
		repo:                    repo,
		contractDiff:            contractDiff,
		customerSupplierPair:    customerSupplierPair,
		problematicContracts:    problematicContracts,
		dumpingContracts:        dumpingContracts,
		minimalDumpingContracts: minimalDumpingContracts,
		frequentCobidders:       frequentCobidders,
		anomalousPrices:         anomalousPrices,
		contractFragmentation:   contractFragmentation,
		suspiciousContracts:     suspiciousContracts,
		s3:                      s3,
		telegram:                telegram,
		secretKey:               secretKey,
	}
}

func (s *Service) withWorkerID(workerID string) *Service {
	s.workerID = workerID
	return s
}

func (s *Service) withAllIndicatorsSnapshot(
	openSnapshot func(context.Context, time.Duration) (AllIndicatorsSnapshot, error),
	spool SpoolBudget,
	deadline ...time.Duration,
) *Service {
	s.openAllIndicatorsSnapshot = openSnapshot
	s.allIndicatorsSpool = spool
	s.allIndicatorsDeadline = 2 * time.Minute
	if len(deadline) > 0 {
		s.allIndicatorsDeadline = deadline[0]
	}
	return s
}
