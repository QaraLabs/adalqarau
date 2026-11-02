package unloadexcel

import (
	"log/slog"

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
		logger:                  slog.New(slog.DiscardHandler),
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
