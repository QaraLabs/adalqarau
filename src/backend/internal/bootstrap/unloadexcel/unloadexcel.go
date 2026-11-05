package unloadexcel

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	analyticsadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel/unloadrenderer"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	analyticsbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/exports"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	customersupplier "github.com/QaraLabs/adalqarau/src/backend/internal/service/customer_supplier"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/telegram"

	"github.com/jackc/pgx/v5"
)

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

type Dependencies struct {
	Logger   *slog.Logger
	TxSource TxSource
	Queries  *db.Queries
	// Queue schedules the failure notices the worker owes.
	Queue exports.Queue
}

// BuildWorker constructs the unload export worker with its complete runtime graph.
func BuildWorker(
	ctx context.Context,
	cfg *config.Config,
	deps Dependencies,
) (*exports.Service, error) {
	return buildWorker(ctx, cfg, deps, func(values telegramconfig.Values) telegram.Adapter {
		return telegram.NewHTTPAdapter(deps.Logger, cfg.Telegram.Token, values.ChatID)
	}, func(storage exports.S3) exports.S3 { return storage })
}

// buildWorker takes the outbound Telegram client and a wrapper for object
// storage as arguments so that an end-to-end test can run everything else as
// production does, and hold a storage call open.
func buildWorker(
	ctx context.Context,
	cfg *config.Config,
	deps Dependencies,
	newTelegramAdapter func(telegramconfig.Values) telegram.Adapter,
	wrapStorage func(exports.S3) exports.S3,
) (*exports.Service, error) {
	if deps.Queue == nil {
		return nil, errors.New("queue is required")
	}
	telegramValues, err := telegramconfig.Parse(cfg.Telegram)
	if err != nil {
		return nil, fmt.Errorf("telegram configuration: %w", err)
	}
	// Exports read every indicator from the analytics service, as the pages do.
	analyticsClient, err := analyticsbootstrap.Connect(cfg)
	if err != nil {
		return nil, fmt.Errorf("connect to analytics: %w", err)
	}
	services := buildAnalysisServices(cfg, analyticsClient)
	spoolSettings, err := cfg.ExportSpoolSettings()
	if err != nil {
		return nil, fmt.Errorf("export spool settings: %w", err)
	}
	snapshotDeadline, err := cfg.AllIndicatorsSnapshotDeadline()
	if err != nil {
		return nil, fmt.Errorf("all-indicators snapshot deadline: %w", err)
	}
	spoolBudget, err := excel.NewSpoolBudget(excel.SpoolBudgetConfig{
		Directory:         spoolSettings.Directory,
		PerExportMaxBytes: spoolSettings.PerExportMaxBytes,
		GlobalMaxBytes:    spoolSettings.GlobalMaxBytes,
		MinFreeBytes:      spoolSettings.MinFreeBytes,
		MaxConcurrent:     spoolSettings.MaxConcurrent,
	})
	if err != nil {
		return nil, fmt.Errorf("export spool budget: %w", err)
	}

	s3, err := buildS3(ctx, deps.Logger, cfg.ObjectStorage)
	if err != nil {
		return nil, fmt.Errorf("create object storage client: %w", err)
	}

	telegramSvc := buildTelegramService(deps.Logger, newTelegramAdapter(telegramValues), telegramValues, deps.Queries)

	unloadExcelRepo := exports.NewStore(
		deps.TxSource,
		deps.Queries,
		func(tx pgx.Tx) exports.Queries { return deps.Queries.WithTx(tx) },
	)
	worker, err := exports.NewWorker(exports.WorkerDependencies{
		Service: exports.ServiceDependencies{
			Logger:     deps.Logger,
			Repository: unloadExcelRepo,
			Storage:    wrapStorage(s3),
			Queue:      deps.Queue,
		},
		Indicators:     services.exportSources(),
		RiskIndicators: analyticsClient.RiskIndicatorReads(),
		Renderer:       unloadrenderer.New(spoolBudget),
		SpoolBudget:    spoolBudget,
		OpenSnapshot: func(ctx context.Context, deadline time.Duration) (exports.AllIndicatorsSnapshot, error) {
			snapshotCtx, cancel, pinned, openErr := openPinned(ctx, analyticsClient, deadline)
			if openErr != nil {
				return nil, openErr
			}
			return allIndicatorsSnapshot{ctx: snapshotCtx, cancel: cancel, indicators: pinned}, nil
		},
		OpenIndicatorSnapshot: newIndicatorSnapshotOpener(cfg, analyticsClient),
		AllIndicatorsDeadline: snapshotDeadline,
		Telegram:              telegramSvc,
		SecretKey:             cfg.AuthSecretKey,
	})
	if err != nil {
		return nil, fmt.Errorf("construct worker: %w", err)
	}
	return worker, nil
}

type analysisServices struct {
	contractDiff          *indicator.ContractSumIncrease
	partnershipIntensity  *indicator.PartnershipIntensity
	problematicContracts  *indicator.Service[analysis.ProblematicContract]
	superDumping          *indicator.Service[analysis.DumpingContract]
	minimalDumping        *indicator.Service[analysis.MinimalDumpingContract]
	frequentCobidders     *indicator.JointBidders
	anomalousPrices       *anomalousprices.Service
	contractFragmentation *indicator.Service[analysis.ContractFragmentation]
	suspiciousContracts   *suspiciouscontracts.Service
}

// buildAnalysisServices builds the export sources from client, indicators and
// company names alike.
func buildAnalysisServices(
	cfg *config.Config,
	client *analyticsadapter.Client,
) analysisServices {
	customerSupplierRepo := customersupplier.NewService(client.FactReads())
	return analysisServices{
		contractDiff:          indicator.NewContractSumIncrease(client.ContractSumIncreaseReads(), customerSupplierRepo, nil),
		partnershipIntensity:  indicator.NewPartnershipIntensity(client.PartnershipIntensityReads(), customerSupplierRepo, nil),
		problematicContracts:  indicator.NewAcceleratedPayments(client.AcceleratedPaymentsReads(), customerSupplierRepo, nil),
		superDumping:          indicator.NewSuperDumping(client.SuperDumpingReads(), customerSupplierRepo, nil),
		minimalDumping:        indicator.NewMinimalDumping(client.MinimalDumpingReads(), customerSupplierRepo, nil),
		frequentCobidders:     indicator.NewJointBidders(client.JointBiddersReads(), client.FactReads(), customerSupplierRepo, nil),
		anomalousPrices:       anomalousprices.NewService(client.AnomalousPricesReads(), customerSupplierRepo, nil),
		contractFragmentation: indicator.NewContractFragmentation(client.ContractFragmentationReads(), customerSupplierRepo),
		suspiciousContracts: suspiciouscontracts.NewService(
			client.SuspiciousContractReads(),
			client.FactReads(),
			cfg.SuspiciousContracts,
		),
	}
}

func buildS3(ctx context.Context, logger *slog.Logger, cfg config.ObjectStorage) (exports.S3, error) {
	client, err := adapter.NewClient(ctx, logger, &cfg)
	if err != nil {
		return nil, err
	}
	return adapter.NewAdapter(client, cfg.PublicUrl, cfg.Bucket), nil
}

func buildTelegramService(
	logger *slog.Logger,
	telegramAdapter telegram.Adapter,
	values telegramconfig.Values,
	queries *db.Queries,
) exports.TelegramService {
	kvStore := postgreskv.NewClient(queries)
	telegramSvc := telegram.NewService(
		logger,
		telegramAdapter,
		telegram.NewStore(queries),
		kvStore,
		values.TopicIDs,
	)
	return telegram.NewHandler(logger, telegramSvc)
}

func (s analysisServices) exportSources() exports.IndicatorExportSources {
	return exports.IndicatorExportSources{
		ContractDiff: s.contractDiff, CustomerSupplierPair: s.partnershipIntensity,
		ProblematicContracts: s.problematicContracts, DumpingContracts: s.superDumping,
		MinimalDumping: s.minimalDumping, FrequentCobidders: s.frequentCobidders,
		AnomalousPrices: s.anomalousPrices, ContractFragmentation: s.contractFragmentation,
		SuspiciousContracts: s.suspiciousContracts,
	}
}

// newIndicatorSnapshotOpener binds an export to the build published when it
// opens, so pages read one after another never mix two builds, and bounds it
// by the deadline.
func newIndicatorSnapshotOpener(cfg *config.Config, client *analyticsadapter.Client) exports.IndicatorSnapshotOpener {
	return func(ctx context.Context, deadline time.Duration) (exports.IndicatorExportSources, func() error, error) {
		_, cancel, pinned, err := openPinned(ctx, client, deadline)
		if err != nil {
			return exports.IndicatorExportSources{}, nil, err
		}
		sources := buildAnalysisServices(cfg, pinned).exportSources()
		sources.RiskIndicators = pinned.RiskIndicatorReads()
		return sources, func() error { cancel(); return nil }, nil
	}
}

// openPinned returns a context bounded by the deadline and a client pinned to
// the build published now. The caller must call the cancel function.
func openPinned(
	ctx context.Context,
	client *analyticsadapter.Client,
	deadline time.Duration,
) (context.Context, context.CancelFunc, *analyticsadapter.Client, error) {
	if deadline <= 0 {
		return nil, nil, nil, errors.New("export snapshot deadline is not configured")
	}
	snapshotCtx, cancel := context.WithTimeout(ctx, deadline)
	pinned, err := pinForExport(snapshotCtx, client)
	if err != nil {
		cancel()
		return nil, nil, nil, err
	}
	return snapshotCtx, cancel, pinned, nil
}

// pinForExport returns a client pinned to the build published when the
// export opens, so every page and every sheet of the export comes from that
// build even if another is published meanwhile.
func pinForExport(ctx context.Context, client *analyticsadapter.Client) (*analyticsadapter.Client, error) {
	pinned, err := client.Pinned(ctx)
	if err != nil {
		return nil, fmt.Errorf("pin analytics build for export: %w", err)
	}
	return pinned, nil
}

// allIndicatorsSnapshot is the all-indicators export: every sheet from one
// pinned build, under the snapshot's context, so its deadline bounds the whole
// export.
type allIndicatorsSnapshot struct {
	ctx        context.Context
	cancel     context.CancelFunc
	indicators *analyticsadapter.Client
}

func (s allIndicatorsSnapshot) Close() error {
	s.cancel()
	return nil
}

func (s allIndicatorsSnapshot) ListContracts(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]contract.Contract, error) {
	return s.indicators.FactReads().ListContracts(s.ctx, filter, afterID, limit)
}

func (s allIndicatorsSnapshot) ListContractPayments(
	_ context.Context, filter export.GetIndicatorFilter, afterContractID, afterOrdinal int64, limit int32,
) ([]contract.Payment, error) {
	return s.indicators.FactReads().ListContractPayments(s.ctx, filter, afterContractID, afterOrdinal, limit)
}

func (s allIndicatorsSnapshot) ListContractDiffs(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.ContractDiff, error) {
	return s.indicators.ContractSumIncreaseReads().ListExportBatch(s.ctx, filter, afterID, limit)
}

func (s allIndicatorsSnapshot) ListCustomerSupplierPairs(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.CustomerSupplierPair, error) {
	return s.indicators.PartnershipIntensityReads().ListExportBatch(s.ctx, filter, afterID, limit)
}

func (s allIndicatorsSnapshot) ListProblematicContracts(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.ProblematicContract, error) {
	return s.indicators.AcceleratedPaymentsReads().ListExportBatch(s.ctx, filter, afterID, limit)
}

func (s allIndicatorsSnapshot) ListDumpingContracts(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.DumpingContract, error) {
	return s.indicators.SuperDumpingReads().ListExportBatch(s.ctx, filter, afterID, limit)
}

func (s allIndicatorsSnapshot) ListMinimalDumpingContracts(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.MinimalDumpingContract, error) {
	return s.indicators.MinimalDumpingReads().ListExportBatch(s.ctx, filter, afterID, limit)
}
