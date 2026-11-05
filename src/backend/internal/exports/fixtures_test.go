package exports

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
		queue:                   &fakeQueue{},
	}
}

// fakeQueue returns the queue a test service was built with.
func (s *Service) fakeQueue() *fakeQueue {
	queue, ok := s.queue.(*fakeQueue)
	if !ok {
		panic("service was not built with a fake queue")
	}
	return queue
}

// scheduled returns the work the service scheduled on its fake queue.
func (s *Service) scheduled() (unloads, failureNotices []int64) {
	return s.fakeQueue().scheduled()
}
