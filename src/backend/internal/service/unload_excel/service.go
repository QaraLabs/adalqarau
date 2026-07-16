package unloadexcel

import (
	"context"
	"io"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	modelcompany "github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	modelcompanyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	serviceproblematic "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	serviceanomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	companyindicatorsstore "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators/store"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	servicecontractfragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	servicecontractdiff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	servicefrequentcobidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	serviceminimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	servicepair "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	servicedumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	servicesuspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/suspicious_contracts"
)

const (
	UnloadLeaseDuration                     = 30 * time.Minute
	UnloadLeaseRenewInterval                = UnloadLeaseDuration / 3
	UnloadRetryDelay                        = 10 * time.Second
	UnloadMaxAttempts                       = 3
	UnloadDeadLetterBatchSize               = 100
	UnloadLeaseRenewTimeout                 = 5 * time.Second
	UnloadLeaseExpiredDiagnostic            = "unload lease expired after maximum attempts"
	UnloadCreationNotificationLeaseDuration = time.Minute
	UnloadCreationNotificationRetryDelay    = time.Minute
	UnloadCreationNotificationBatchSize     = 10
	UnloadCreationNotificationBatchTimeout  = 10 * time.Second
)

type Service struct {
	repo                    Repository
	contractDiff            *servicecontractdiff.Service
	customerSupplierPair    *servicepair.Service
	problematicContracts    *serviceproblematic.Service
	dumpingContracts        *servicedumping.Service
	minimalDumpingContracts *serviceminimaldumping.Service
	frequentCobidders       *servicefrequentcobidders.Service
	anomalousPrices         *serviceanomalousprices.Service
	contractFragmentation   *servicecontractfragmentation.Service
	suspiciousContracts     *servicesuspiciouscontracts.Service
	contract                *contract.Service
	s3                      S3
	minio                   config.Minio
	telegram                TelegramService
	secretKey               string
	workerID                string
	companyReportRepo       CompanyReportRepository
	companyReportStorage    CompanyReportStorage
	companyInfoRepo         CompanyInfoRepository
	companySummaryRepo      CompanySummaryRepository
	e2eRunLeaseManager      E2ERunLeaseManager
}

type E2ERunLeaseManager interface {
	Acquire(
		ctx context.Context,
		actorID int32,
		runID string,
		operationKind string,
	) (func() error, error)
}

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	CreateUnload(ctx context.Context, unload export.Unload) (int64, error)
	GetUnloadList(ctx context.Context) ([]export.Unload, error)
	GetUnloadListByLogin(ctx context.Context, login string) ([]export.Unload, error)
	GetDownloadURL(ctx context.Context, unloadID int64) (string, error)
	CancelUnload(ctx context.Context, unloadID int64) error
	ClaimNextUnloadRequest(
		ctx context.Context,
		workerID string,
		leaseDuration time.Duration,
		maxAttempts int,
		deadLetterBatchSize int,
		leaseExpiredDiagnostic string,
	) (export.Unload, error)
	ClaimUnloadRequestByID(
		ctx context.Context,
		unloadID int64,
		workerID string,
		leaseDuration time.Duration,
		maxAttempts int,
		leaseExpiredDiagnostic string,
	) (export.Unload, error)
	RenewUnloadLease(
		ctx context.Context,
		unloadID int64,
		workerID, leaseToken string,
		leaseDuration time.Duration,
	) (bool, error)
	FailUnload(
		ctx context.Context,
		unloadID int64,
		err error,
		workerID, leaseToken string,
		maxAttempts int,
		retryDelay time.Duration,
	) (export.Status, bool, error)
	CompleteUnload(ctx context.Context, unloadID int64, url, workerID, leaseToken string) (bool, error)
	TrackE2EObject(ctx context.Context, runID, bucket, objectKey string) error
	MarkE2EObjectUploaded(ctx context.Context, runID, bucket, objectKey string) error
	ClaimNextUnloadCreationNotification(
		ctx context.Context,
		workerID string,
		leaseDuration time.Duration,
	) (export.UnloadCreationNotification, error)
	CompleteUnloadCreationNotification(
		ctx context.Context,
		unloadID int64,
		workerID, leaseToken string,
	) (bool, error)
	FailUnloadCreationNotification(
		ctx context.Context,
		unloadID int64,
		err error,
		workerID, leaseToken string,
		retryDelay time.Duration,
	) (bool, error)
}

//go:generate minimock -i S3 -o ./mocks -s "_mock.go"
type S3 interface {
	UploadObject(
		ctx context.Context,
		bucket, key string,
		body io.Reader,
		contentType string,
	) (string, error)
	GetPermanentFileURL(bucket, key string) (string, error)
	GetBucket() string
}

//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"

// TelegramService defines the interface for sending unload-related notifications via Telegram.
type TelegramService interface {
	NotifyUnloadCreated(ctx context.Context, unload export.Unload) error
	NotifyUnloadCompleted(ctx context.Context, unload export.Unload) error
	NotifyUserUnloadCompleted(ctx context.Context, unload export.Unload) error
}

type CompanyReportRepository interface {
	ListUserReports(
		ctx context.Context,
		createdBy string,
	) ([]companyindicatorsstore.UserReport, error)
}

type CompanyReportStorage interface {
	GetPermanentFileURL(bucket, key string) (string, error)
}

type CompanyInfoRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*modelcompany.Company, error)
}

type CompanySummaryRepository interface {
	GetCompanyIndicatorsSummary(
		ctx context.Context,
		bin string,
		year int32,
	) (*modelcompanyindicators.IndicatorSummary, error)
}

func NewUnloadExcelService(
	repo Repository,
	contractDiff *servicecontractdiff.Service,
	customerSupplierPair *servicepair.Service,
	problematicContracts *serviceproblematic.Service,
	dumpingContracts *servicedumping.Service,
	minimalDumpingContracts *serviceminimaldumping.Service,
	frequentCobidders *servicefrequentcobidders.Service,
	anomalousPrices *serviceanomalousprices.Service,
	contractFragmentation *servicecontractfragmentation.Service,
	suspiciousContracts *servicesuspiciouscontracts.Service,
	contract *contract.Service,
	s3 S3,
	minio config.Minio,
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
		contract:                contract,
		s3:                      s3,
		minio:                   minio,
		telegram:                telegram,
		secretKey:               secretKey,
	}
}

func (s *Service) WithWorkerID(workerID string) *Service {
	if workerID != "" {
		s.workerID = workerID
	}
	return s
}

func (s *Service) WithCompanyReports(
	repo CompanyReportRepository,
	storage CompanyReportStorage,
	companyInfoRepo CompanyInfoRepository,
	companySummaryRepo CompanySummaryRepository,
) *Service {
	s.companyReportRepo = repo
	s.companyReportStorage = storage
	s.companyInfoRepo = companyInfoRepo
	s.companySummaryRepo = companySummaryRepo

	return s
}

func (s *Service) WithE2ERunLeaseManager(manager E2ERunLeaseManager) *Service {
	s.e2eRunLeaseManager = manager
	return s
}
