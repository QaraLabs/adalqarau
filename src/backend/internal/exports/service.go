package exports

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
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
	UnloadFailureNotificationRetryDelay     = 5 * time.Minute
	// A day of retries: an owner who cannot be reached must not hold a queue slot
	// for ever. The row keeps the reason either way.
	UnloadFailureNotificationMaxAttempts  = 288
	UnloadStagingCleanupLeaseDuration     = time.Minute
	UnloadStagingCleanupRetryDelay        = time.Minute
	UnloadStagingCleanupBatchSize         = 100
	UnloadPublicationCleanupLeaseDuration = time.Minute
	UnloadPublicationCleanupRetryDelay    = time.Minute
	UnloadPublicationCleanupMaxRetryDelay = time.Hour
	UnloadPublicationCleanupBatchSize     = 100
	DownloadURLTTL                        = 24 * time.Hour
)

type Service struct {
	logger                  *slog.Logger
	repo                    Repository
	contractDiff            ContractDiffExportSource
	customerSupplierPair    CustomerSupplierPairExportSource
	problematicContracts    ProblematicContractExportSource
	dumpingContracts        DumpingContractExportSource
	minimalDumpingContracts MinimalDumpingContractExportSource
	frequentCobidders       FrequentCobidderExportSource
	anomalousPrices         AnomalousPriceExportSource
	contractFragmentation   ContractFragmentationExportSource
	suspiciousContracts     SuspiciousContractExportSource
	riskIndicators          RiskIndicatorExportSource
	workbookRenderer        WorkbookRenderer
	s3                      S3
	telegram                TelegramService
	secretKey               string
	workerID                string
	queue                   WorkQueue

	openIndicatorSnapshot     IndicatorSnapshotOpener
	openAllIndicatorsSnapshot func(context.Context, time.Duration) (AllIndicatorsSnapshot, error)
	allIndicatorsSpool        SpoolBudget
	allIndicatorsDeadline     time.Duration
}

type BatchSource[T any] func(context.Context, func([]T) error) error

type WorkbookRenderer interface {
	ContractDiffs(context.Context, BatchSource[analysis.ContractDiff]) (*io.PipeReader, error)
	CustomerSupplierPairs(context.Context, BatchSource[analysis.CustomerSupplierPair]) (*io.PipeReader, error)
	ProblematicContracts(context.Context, BatchSource[analysis.ProblematicContract]) (*io.PipeReader, error)
	AllIndicators(context.Context, AllIndicatorsSources) (*io.PipeReader, error)
	DumpingContracts(context.Context, BatchSource[analysis.DumpingContract]) (*io.PipeReader, error)
	MinimalDumpingContracts(context.Context, BatchSource[analysis.MinimalDumpingContract]) (*io.PipeReader, error)
	FrequentCobidders(context.Context, int32, BatchSource[analysis.FrequentCobidder]) (*io.PipeReader, error)
	AnomalousPrices(context.Context, BatchSource[export.AnomalousPrice]) (*io.PipeReader, error)
	ContractFragmentations(context.Context, BatchSource[analysis.ContractFragmentation]) (*io.PipeReader, error)
	SuspiciousContracts(context.Context, BatchSource[suspiciouscontracts.Contract]) (*io.PipeReader, error)
	SeasonalYearEndSpikes(context.Context, BatchSource[indicator.SeasonalYearEndSpikeRecord]) (*io.PipeReader, error)
	DuplicatePlanCosts(context.Context, BatchSource[indicator.DuplicatePlanCost]) (*io.PipeReader, error)
	UnitQuantityAnomalies(context.Context, BatchSource[indicator.UnitQuantityAnomaly]) (*io.PipeReader, error)
	RoadmapIndicator(context.Context, BatchSource[indicator.RoadmapExportRow]) (*io.PipeReader, error)
}

type SpoolBudget interface {
	Begin(context.Context) (context.Context, func() error, error)
}

// IndicatorExportSource pages through one indicator's list. Enriched rows and
// the list's sort are what an export of that indicator shows.
type IndicatorExportSource[T any] interface {
	List(context.Context, export.GetIndicatorFilter) ([]T, int64, error)
}

type ContractDiffExportSource = IndicatorExportSource[analysis.ContractDiff]

type CustomerSupplierPairExportSource = IndicatorExportSource[analysis.CustomerSupplierPair]

type ProblematicContractExportSource = IndicatorExportSource[analysis.ProblematicContract]

type DumpingContractExportSource = IndicatorExportSource[analysis.DumpingContract]

type MinimalDumpingContractExportSource = IndicatorExportSource[analysis.MinimalDumpingContract]

type FrequentCobidderExportSource = IndicatorExportSource[analysis.FrequentCobidder]

type AnomalousPriceExportSource interface {
	GetAnomalousPricesForExport(context.Context, export.AnomalousPriceCriteria) ([]export.AnomalousPrice, error)
}

type ContractFragmentationExportSource = IndicatorExportSource[analysis.ContractFragmentation]

type SuspiciousContractExportSource interface {
	ListContracts(context.Context, suspiciouscontracts.ListFilter) ([]suspiciouscontracts.Contract, int64, *time.Time, bool, error)
}

type AllIndicatorsSources struct {
	Open                    func(context.Context) (AllIndicatorsSources, func() error, error)
	ContractDiffs           BatchSource[analysis.ContractDiff]
	CustomerSupplierPairs   BatchSource[analysis.CustomerSupplierPair]
	ProblematicContracts    BatchSource[analysis.ProblematicContract]
	DumpingContracts        BatchSource[analysis.DumpingContract]
	MinimalDumpingContracts BatchSource[analysis.MinimalDumpingContract]
	Contracts               BatchSource[contract.Contract]
	ContractPayments        BatchSource[contract.Payment]
}

type AllIndicatorsSnapshot interface {
	ListContractDiffs(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.ContractDiff, error)
	ListCustomerSupplierPairs(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.CustomerSupplierPair, error)
	ListProblematicContracts(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.ProblematicContract, error)
	ListDumpingContracts(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.DumpingContract, error)
	ListMinimalDumpingContracts(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.MinimalDumpingContract, error)
	ListContracts(context.Context, export.GetIndicatorFilter, int64, int32) ([]contract.Contract, error)
	ListContractPayments(context.Context, export.GetIndicatorFilter, int64, int64, int32) ([]contract.Payment, error)
	Close() error
}

type RiskIndicatorExportSource interface {
	ListSeasonal(context.Context, indicator.RiskListFilter) ([]indicator.SeasonalYearEndSpikeRecord, int64, error)
	ListDuplicate(context.Context, indicator.RiskListFilter) ([]indicator.DuplicatePlanCost, int64, error)
	ListUnitQuantity(context.Context, indicator.RiskListFilter) ([]indicator.UnitQuantityAnomaly, int64, error)
	ListRoadmapExport(context.Context, string, indicator.RiskListFilter) ([]indicator.RoadmapExportRow, error)
}

// WorkQueue starts processing of pending unload requests.
type WorkQueue interface {
	WakeUnloads(context.Context) error
}

type ServiceDependencies struct {
	Logger     *slog.Logger
	Repository Repository
	Storage    S3
	// Queue is optional. Without it a new request waits for the periodic sweep.
	Queue WorkQueue
}

type IndicatorExportSources struct {
	RiskIndicators        RiskIndicatorExportSource
	ContractDiff          ContractDiffExportSource
	CustomerSupplierPair  CustomerSupplierPairExportSource
	ProblematicContracts  ProblematicContractExportSource
	DumpingContracts      DumpingContractExportSource
	MinimalDumping        MinimalDumpingContractExportSource
	FrequentCobidders     FrequentCobidderExportSource
	AnomalousPrices       AnomalousPriceExportSource
	ContractFragmentation ContractFragmentationExportSource
	SuspiciousContracts   SuspiciousContractExportSource
}

type IndicatorSnapshotOpener func(context.Context, time.Duration) (IndicatorExportSources, func() error, error)

type AllIndicatorsSnapshotOpener func(context.Context, time.Duration) (AllIndicatorsSnapshot, error)

type WorkerDependencies struct {
	Service               ServiceDependencies
	Indicators            IndicatorExportSources
	RiskIndicators        RiskIndicatorExportSource
	Renderer              WorkbookRenderer
	SpoolBudget           SpoolBudget
	OpenSnapshot          AllIndicatorsSnapshotOpener
	OpenIndicatorSnapshot IndicatorSnapshotOpener
	AllIndicatorsDeadline time.Duration
	Telegram              TelegramService
	WorkerID              string
	SecretKey             string
}

type Repository interface {
	CreateUnload(ctx context.Context, unload export.Unload) (int64, error)
	GetUnloadList(ctx context.Context, scope export.AccessScope) ([]export.Unload, error)
	GetUnloadListByLogin(ctx context.Context, login string, scope export.AccessScope) ([]export.Unload, error)
	GetDownloadObject(ctx context.Context, unloadID int64, scope export.AccessScope) (export.StorageObject, error)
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
		bucket, key, workerID, leaseToken string,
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

	ClaimNextUnloadFailureNotification(
		ctx context.Context,
		workerID string,
		leaseDuration time.Duration,
		maxAttempts int,
	) (export.UnloadCreationNotification, error)
	CompleteUnloadFailureNotification(
		ctx context.Context,
		unloadID int64,
		workerID, leaseToken string,
	) (bool, error)
	FailUnloadFailureNotification(
		ctx context.Context,
		unloadID int64,
		err error,
		workerID, leaseToken string,
		retryDelay time.Duration,
	) (bool, error)
}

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
	PresignFileDownload(ctx context.Context, bucket, key string, expires time.Duration) (string, error)
	GetBucket() string
}

// TelegramService defines the interface for sending unload-related notifications via Telegram.
type TelegramService interface {
	NotifyUnloadCreated(ctx context.Context, unload export.Unload) error
	NotifyUnloadCompleted(ctx context.Context, unload export.Unload) error
	NotifyUserUnloadCompleted(ctx context.Context, unload export.Unload) error
}

func NewService(deps ServiceDependencies) (*Service, error) {
	if deps.Repository == nil {
		return nil, fmt.Errorf("unload excel service: repository is required")
	}
	if deps.Storage == nil {
		return nil, fmt.Errorf("unload excel service: storage is required")
	}
	if deps.Logger == nil {
		return nil, fmt.Errorf("unload excel service: logger is required")
	}
	return &Service{logger: deps.Logger, repo: deps.Repository, s3: deps.Storage, queue: deps.Queue}, nil
}

func NewWorker(deps WorkerDependencies) (*Service, error) {
	var missing []string
	if deps.Telegram == nil {
		missing = append(missing, "telegram")
	}
	if strings.TrimSpace(deps.WorkerID) == "" {
		missing = append(missing, "worker ID")
	}
	if deps.Renderer == nil {
		missing = append(missing, "workbook renderer")
	}
	if deps.SpoolBudget == nil {
		missing = append(missing, "spool budget")
	}
	if deps.OpenIndicatorSnapshot == nil {
		missing = append(missing, "individual indicator snapshot opener")
	}
	if deps.OpenSnapshot == nil {
		missing = append(missing, "all-indicators snapshot opener")
	}
	if deps.AllIndicatorsDeadline <= 0 {
		missing = append(missing, "all-indicators deadline")
	}
	if strings.TrimSpace(deps.SecretKey) == "" {
		missing = append(missing, "secret key")
	}
	if deps.RiskIndicators == nil {
		missing = append(missing, "risk indicator source")
	}
	missing = append(missing, deps.Indicators.missing()...)
	if len(missing) > 0 {
		return nil, fmt.Errorf("unload excel worker: required dependencies are missing: %s", strings.Join(missing, ", "))
	}

	service, err := NewService(deps.Service)
	if err != nil {
		return nil, err
	}
	service.contractDiff = deps.Indicators.ContractDiff
	service.customerSupplierPair = deps.Indicators.CustomerSupplierPair
	service.problematicContracts = deps.Indicators.ProblematicContracts
	service.dumpingContracts = deps.Indicators.DumpingContracts
	service.minimalDumpingContracts = deps.Indicators.MinimalDumping
	service.frequentCobidders = deps.Indicators.FrequentCobidders
	service.anomalousPrices = deps.Indicators.AnomalousPrices
	service.contractFragmentation = deps.Indicators.ContractFragmentation
	service.suspiciousContracts = deps.Indicators.SuspiciousContracts
	service.riskIndicators = deps.RiskIndicators
	service.workbookRenderer = deps.Renderer
	service.telegram = deps.Telegram
	service.secretKey = deps.SecretKey
	service.workerID = deps.WorkerID
	service.openIndicatorSnapshot = deps.OpenIndicatorSnapshot
	service.openAllIndicatorsSnapshot = deps.OpenSnapshot
	service.allIndicatorsSpool = deps.SpoolBudget
	service.allIndicatorsDeadline = deps.AllIndicatorsDeadline
	return service, nil
}

func (sources IndicatorExportSources) missing() []string {
	checks := []struct {
		name    string
		missing bool
	}{
		{"contract diff source", sources.ContractDiff == nil},
		{"customer-supplier pair source", sources.CustomerSupplierPair == nil},
		{"problematic contracts source", sources.ProblematicContracts == nil},
		{"dumping contracts source", sources.DumpingContracts == nil},
		{"minimal dumping source", sources.MinimalDumping == nil},
		{"frequent cobidders source", sources.FrequentCobidders == nil},
		{"anomalous prices source", sources.AnomalousPrices == nil},
		{"contract fragmentation source", sources.ContractFragmentation == nil},
		{"suspicious contracts source", sources.SuspiciousContracts == nil},
	}
	missing := make([]string, 0, len(checks))
	for _, check := range checks {
		if check.missing {
			missing = append(missing, check.name)
		}
	}
	return missing
}
