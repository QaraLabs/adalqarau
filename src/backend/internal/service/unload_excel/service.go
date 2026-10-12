package unloadexcel

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	modelcontract "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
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
	UnloadStagingCleanupLeaseDuration       = time.Minute
	UnloadStagingCleanupRetryDelay          = time.Minute
	UnloadStagingCleanupBatchSize           = 100
	UnloadPublicationCleanupLeaseDuration   = time.Minute
	UnloadPublicationCleanupRetryDelay      = time.Minute
	UnloadPublicationCleanupMaxRetryDelay   = time.Hour
	UnloadPublicationCleanupBatchSize       = 100
	DownloadURLTTL                          = 24 * time.Hour
)

type Service struct {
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
	SeasonalYearEndSpikes(context.Context, BatchSource[indicatormodel.SeasonalYearEndSpikeRecord]) (*io.PipeReader, error)
	DuplicatePlanCosts(context.Context, BatchSource[indicatormodel.DuplicatePlanCost]) (*io.PipeReader, error)
	UnitQuantityAnomalies(context.Context, BatchSource[indicatormodel.UnitQuantityAnomaly]) (*io.PipeReader, error)
	RoadmapIndicator(context.Context, BatchSource[indicatormodel.RoadmapExportRow]) (*io.PipeReader, error)
}

type SpoolBudget interface {
	Begin(context.Context) (context.Context, func() error, error)
}

type ContractDiffExportSource interface {
	GetContractDiffs(context.Context, export.GetIndicatorFilter) ([]analysis.ContractDiff, int, error)
}

type CustomerSupplierPairExportSource interface {
	GetCustomerSupplierPairs(context.Context, export.GetIndicatorFilter) ([]analysis.CustomerSupplierPair, int, error)
}

type ProblematicContractExportSource interface {
	GetProblematicContracts(context.Context, export.GetIndicatorFilter) ([]analysis.ProblematicContract, int, error)
}

type DumpingContractExportSource interface {
	GetDumpingContracts(context.Context, export.GetIndicatorFilter) ([]analysis.DumpingContract, int, error)
}

type MinimalDumpingContractExportSource interface {
	GetMinimalDumpingContracts(context.Context, export.GetIndicatorFilter) ([]analysis.MinimalDumpingContract, int, error)
}

type FrequentCobidderExportSource interface {
	GetFrequentCobidders(context.Context, export.GetIndicatorFilter) ([]analysis.FrequentCobidder, int, error)
}

type AnomalousPriceExportSource interface {
	GetAnomalousPricesForExport(context.Context, export.AnomalousPriceCriteria) ([]export.AnomalousPrice, int, error)
}

type ContractFragmentationExportSource interface {
	GetContractFragmentations(context.Context, export.GetIndicatorFilter) ([]analysis.ContractFragmentation, int, error)
}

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
	Contracts               BatchSource[modelcontract.Contract]
	ContractPayments        BatchSource[modelcontract.Payment]
}

type AllIndicatorsSnapshot interface {
	ListContractDiffs(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.ContractDiff, error)
	ListCustomerSupplierPairs(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.CustomerSupplierPair, error)
	ListProblematicContracts(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.ProblematicContract, error)
	ListDumpingContracts(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.DumpingContract, error)
	ListMinimalDumpingContracts(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.MinimalDumpingContract, error)
	ListContracts(context.Context, export.GetIndicatorFilter, int64, int32) ([]modelcontract.Contract, error)
	ListContractPayments(context.Context, export.GetIndicatorFilter, int64, string, int32) ([]modelcontract.Payment, error)
	Close() error
}

type RiskIndicatorExportSource interface {
	CheckAccessFlags(context.Context, []int32) ([]indicatormodel.AccessFlag, error)
	ListSeasonal(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.SeasonalYearEndSpikeRecord, int64, error)
	ListDuplicate(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.DuplicatePlanCost, int64, error)
	ListUnitQuantity(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.UnitQuantityAnomaly, int64, error)
	ListRoadmapExport(context.Context, string, indicatormodel.RiskListFilter) ([]indicatormodel.RoadmapExportRow, error)
}

// WorkQueue starts processing of pending unload requests.
type WorkQueue interface {
	WakeUnloads(context.Context) error
}

type ServiceDependencies struct {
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

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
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
	PresignFileDownload(ctx context.Context, bucket, key string, expires time.Duration) (string, error)
	GetBucket() string
}

//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"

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
	return &Service{repo: deps.Repository, s3: deps.Storage, queue: deps.Queue}, nil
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
