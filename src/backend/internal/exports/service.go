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

	"github.com/jackc/pgx/v5"
)

const (
	// UnloadMaxAttempts is how many attempts River makes at an export before it
	// fails for good.
	UnloadMaxAttempts = 3
	// UnloadAttemptTimeout bounds one attempt; River cancels its context then.
	// An all-indicators export reads for up to its snapshot deadline (30 minutes
	// by default) and then still finishes its upload and publication, so
	// NewWorker refuses a deadline that leaves less than unloadPublishAllowance
	// of it. River waits at least this long before it rescues a running
	// attempt, so a slow attempt is never run twice at once.
	UnloadAttemptTimeout = 45 * time.Minute
	// NotificationMaxAttempts is how many times River tries to deliver a
	// notification. With River's default backoff (attempt⁴ seconds) fourteen
	// attempts span about a day: an author who cannot be reached is not tried
	// for ever.
	NotificationMaxAttempts = 14
	// UnloadAbandonedAfter is when ReconcileObjects fails a request still in
	// progress. River discards a job whose final attempt died without calling
	// the worker again, so nothing else would end it. It is far past every
	// attempt's timeout, River's rescue, and the backoff between attempts, so a
	// request River will still retry is not failed under it.
	UnloadAbandonedAfter = 6 * time.Hour
	// unloadBuildWait is how long after its creation a request may wait for a
	// build of this release. It covers two builds that run to their timeout;
	// after it the request fails like any other.
	unloadBuildWait = 4 * time.Hour
	// UnloadAbandonedDiagnostic is the reason an abandoned request shows.
	UnloadAbandonedDiagnostic = "export attempt stopped without finishing"

	UnloadStagingCleanupRetryDelay        = time.Minute
	UnloadPublicationCleanupRetryDelay    = time.Minute
	UnloadPublicationCleanupMaxRetryDelay = time.Hour
	DownloadURLTTL                        = 24 * time.Hour

	// unloadPublishAllowance is what an attempt keeps for its upload and
	// publication after the all-indicators snapshot deadline.
	unloadPublishAllowance = 10 * time.Minute
	// unloadSettleTimeout bounds the bookkeeping an attempt does after its own
	// context ended, such as recording that it failed.
	unloadSettleTimeout = 30 * time.Second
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
	queue                   Queue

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

// IndicatorExportSource reads one indicator's list: a window of it with List,
// or the whole of it in one pass with Stream, in batches of up to the given
// size. Enriched rows and the list's sort are what an export of that
// indicator shows.
type IndicatorExportSource[T any] interface {
	List(context.Context, export.GetIndicatorFilter) ([]T, int64, error)
	Stream(context.Context, export.GetIndicatorFilter, int, func([]T) error) error
}

type ContractDiffExportSource = IndicatorExportSource[analysis.ContractDiff]

type CustomerSupplierPairExportSource = IndicatorExportSource[analysis.CustomerSupplierPair]

type ProblematicContractExportSource = IndicatorExportSource[analysis.ProblematicContract]

type DumpingContractExportSource = IndicatorExportSource[analysis.DumpingContract]

type MinimalDumpingContractExportSource = IndicatorExportSource[analysis.MinimalDumpingContract]

type FrequentCobidderExportSource = IndicatorExportSource[analysis.FrequentCobidder]

type AnomalousPriceExportSource interface {
	GetAnomalousPricesForExport(context.Context, export.AnomalousPriceCriteria) ([]export.AnomalousPrice, error)
	StreamAnomalousPricesForExport(context.Context, export.AnomalousPriceCriteria, int, func([]export.AnomalousPrice) error) error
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
	StreamSeasonal(context.Context, indicator.RiskListFilter, int, func([]indicator.SeasonalYearEndSpikeRecord) error) error
	StreamDuplicate(context.Context, indicator.RiskListFilter, int, func([]indicator.DuplicatePlanCost) error) error
	StreamUnitQuantity(context.Context, indicator.RiskListFilter, int, func([]indicator.UnitQuantityAnomaly) error) error
	StreamRoadmapExport(context.Context, string, indicator.RiskListFilter, int, func([]indicator.RoadmapExportRow) error) error
}

// Queue schedules export work in the transaction that records it, so a
// request and its work are committed together.
type Queue interface {
	// EnqueueUnloadTx schedules generating an unload request and telling the
	// export channel that it was created.
	EnqueueUnloadTx(ctx context.Context, tx pgx.Tx, unloadID int64) error
	// EnqueueFailureNotificationTx schedules telling the author that their
	// request failed for good.
	EnqueueFailureNotificationTx(ctx context.Context, tx pgx.Tx, unloadID int64) error
}

type ServiceDependencies struct {
	Logger     *slog.Logger
	Repository Repository
	Storage    S3
	Queue      Queue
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
	SecretKey             string
}

// UnloadAttempt is a request claimed for one attempt, with the objects an
// earlier attempt recorded and did not settle.
type UnloadAttempt struct {
	Unload              export.Unload
	LeftoverStaging     *export.UnloadStagingCleanup
	LeftoverPublication *export.UnloadPublicationCleanup
}

type Repository interface {
	CreateUnload(ctx context.Context, unload export.Unload, schedule Scheduler) (int64, error)
	GetUnloadList(ctx context.Context, scope export.AccessScope) ([]export.Unload, error)
	GetUnloadListByLogin(ctx context.Context, login string, scope export.AccessScope) ([]export.Unload, error)
	GetDownloadObject(ctx context.Context, unloadID int64, scope export.AccessScope) (export.StorageObject, error)
	CancelUnload(ctx context.Context, unloadID int64, scope export.AccessScope) error

	ClaimUnload(ctx context.Context, unloadID int64) (UnloadAttempt, error)
	FailUnload(ctx context.Context, unloadID int64, leaseToken string, err error, final bool, notify Scheduler) (bool, error)
	FailAbandonedUnloads(ctx context.Context, abandonedAfter time.Duration, diagnostic string, notify Scheduler) ([]int64, error)
	PublishUnload(
		ctx context.Context,
		unloadID int64,
		bucket, key, leaseToken string,
		publish func(context.Context) error,
	) (bool, error)

	RecordUnloadStagingObject(ctx context.Context, unloadID int64, bucket, key, leaseToken string) error
	ClearUnloadStagingObject(ctx context.Context, cleanup export.UnloadStagingCleanup) (bool, error)
	NextUnloadStagingCleanup(ctx context.Context) (export.UnloadStagingCleanup, error)
	FailUnloadStagingCleanup(ctx context.Context, cleanup export.UnloadStagingCleanup, cleanupErr error, retryDelay time.Duration) error

	RecordUnloadPublicationObject(ctx context.Context, unloadID int64, bucket, key, publicationToken, leaseToken string) error
	ClearUnloadPublicationObject(ctx context.Context, cleanup export.UnloadPublicationCleanup) (bool, error)
	CompleteUnloadPublicationCleanup(ctx context.Context, cleanup export.UnloadPublicationCleanup) (bool, error)
	NextUnloadPublicationCleanup(ctx context.Context) (export.UnloadPublicationCleanup, error)
	FailUnloadPublicationCleanup(
		ctx context.Context,
		cleanup export.UnloadPublicationCleanup,
		cleanupErr error,
		retryDelay time.Duration,
	) (export.UnloadPublicationFailure, error)

	GetUnloadCreationNotification(ctx context.Context, unloadID int64) (export.Unload, error)
	CompleteUnloadCreationNotification(ctx context.Context, unloadID int64) error
	GetUnloadFailureNotification(ctx context.Context, unloadID int64) (export.Unload, error)
	CompleteUnloadFailureNotification(ctx context.Context, unloadID int64) error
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
	if deps.Queue == nil {
		return nil, fmt.Errorf("unload excel service: queue is required")
	}
	return &Service{logger: deps.Logger, repo: deps.Repository, s3: deps.Storage, queue: deps.Queue}, nil
}

func NewWorker(deps WorkerDependencies) (*Service, error) {
	var missing []string
	if deps.Telegram == nil {
		missing = append(missing, "telegram")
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
	} else if deps.AllIndicatorsDeadline > UnloadAttemptTimeout-unloadPublishAllowance {
		return nil, fmt.Errorf(
			"unload excel worker: all-indicators deadline %s leaves less than %s of the %s attempt timeout for publication",
			deps.AllIndicatorsDeadline, unloadPublishAllowance, UnloadAttemptTimeout,
		)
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
