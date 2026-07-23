package unloadexcel

import (
	"context"
	"io"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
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
	"github.com/jackc/pgx/v5"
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
	UnloadStagingCleanupLeaseDuration       = time.Minute
	UnloadStagingCleanupRetryDelay          = time.Minute
	UnloadStagingCleanupBatchSize           = 100
	UnloadPublicationCleanupLeaseDuration   = time.Minute
	UnloadPublicationCleanupRetryDelay      = time.Minute
	UnloadPublicationCleanupMaxRetryDelay   = time.Hour
	UnloadPublicationCleanupBatchSize       = 100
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
	allIndicatorsTxSource   AllIndicatorsTxSource
	allIndicatorsQueries    func(pgx.Tx) AllIndicatorsQueries
	allIndicatorsSpool      *excel.SpoolBudget
	allIndicatorsDeadline   time.Duration
}

type AllIndicatorsTxSource interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type AllIndicatorsQueries interface {
	SetAllIndicatorsSnapshotStatementTimeout(context.Context, string) error
	servicecontractdiff.Queries
	servicepair.Queries
	serviceproblematic.Queries
	servicedumping.Queries
	serviceminimaldumping.Queries
	contract.Queries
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
	GetUnloadList(ctx context.Context, scope export.AccessScope) ([]export.Unload, error)
	GetUnloadListByLogin(ctx context.Context, login string, scope export.AccessScope) ([]export.Unload, error)
	GetDownloadURL(ctx context.Context, unloadID int64, scope export.AccessScope) (string, error)
	CancelUnload(ctx context.Context, unloadID int64, scope export.AccessScope) error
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
	PublishUnload(
		ctx context.Context,
		unloadID int64,
		url, workerID, leaseToken string,
		leaseDuration time.Duration,
		publish func(context.Context) error,
	) (bool, error)
	RecordUnloadStagingObject(ctx context.Context, unloadID int64, bucket, key, workerID, leaseToken string) error
	ClearUnloadStagingObject(ctx context.Context, unloadID int64, key, workerID, leaseToken string) error
	ClaimNextUnloadStagingCleanup(ctx context.Context, workerID string, staleAfter, leaseDuration time.Duration) (export.UnloadStagingCleanup, error)
	CompleteUnloadStagingCleanup(ctx context.Context, cleanup export.UnloadStagingCleanup, workerID string) error
	FailUnloadStagingCleanup(ctx context.Context, cleanup export.UnloadStagingCleanup, workerID string, cleanupErr error, retryDelay time.Duration) error
	RecordUnloadPublicationObject(ctx context.Context, unloadID int64, bucket, key, publicationToken, workerID, leaseToken string) error
	ClearUnloadPublicationObject(ctx context.Context, unloadID int64, key, publicationToken, workerID, leaseToken string) error
	ClaimNextUnloadPublicationCleanup(ctx context.Context, workerID string, activeLeaseDuration, cleanupLeaseDuration time.Duration) (export.UnloadPublicationCleanup, error)
	CompleteUnloadPublicationCleanup(ctx context.Context, cleanup export.UnloadPublicationCleanup, workerID string) error
	FailUnloadPublicationCleanup(ctx context.Context, cleanup export.UnloadPublicationCleanup, workerID string, cleanupErr error, retryDelay time.Duration) (export.UnloadPublicationFailure, error)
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
	PublishObject(ctx context.Context, bucket, stagingKey, finalKey string) error
	FileExists(ctx context.Context, bucket, key string) (bool, error)
	DeleteObject(ctx context.Context, bucket, key string) error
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

func (s *Service) WithAllIndicatorsSnapshot(
	txSource AllIndicatorsTxSource,
	queriesForTx func(pgx.Tx) AllIndicatorsQueries,
	spool *excel.SpoolBudget,
	deadline ...time.Duration,
) *Service {
	s.allIndicatorsTxSource = txSource
	s.allIndicatorsQueries = queriesForTx
	s.allIndicatorsSpool = spool
	s.allIndicatorsDeadline = 2 * time.Minute
	if len(deadline) > 0 {
		s.allIndicatorsDeadline = deadline[0]
	}
	return s
}

func (s *Service) WithE2ERunLeaseManager(manager E2ERunLeaseManager) *Service {
	s.e2eRunLeaseManager = manager
	return s
}
