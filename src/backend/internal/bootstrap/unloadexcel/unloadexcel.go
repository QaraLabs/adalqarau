package unloadexcel

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	analyticsadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel/unloadrenderer"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	tgAdapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	telegramimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/telegram"
	analyticsbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	modelcontract "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	telegramrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/telegram"
	unloadexcelrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/unload_excel"
	problematicservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	anomalouspricesservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	contractfragmentationservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	customersuppliersvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/customer_supplier"
	frequentcobiddersservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	minimaldumpingservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	pairservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	dumpingservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	suspiciouscontractsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"

	"github.com/jackc/pgx/v5"
)

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

type Queries interface {
	postgreskv.Queries
	unloadexcelrepo.Queries
	telegramrepo.Queries
}

type Dependencies struct {
	TxSource     TxSource
	Queries      Queries
	QueriesForTx func(pgx.Tx) Queries
	WorkerID     string
}

// BuildWorker constructs the unload export worker with its complete runtime graph.
func BuildWorker(
	ctx context.Context,
	cfg *config.Config,
	deps Dependencies,
) (*unload_excel.Service, error) {
	const op = "unloadexcelwiring.BuildWorker"
	if deps.WorkerID == "" {
		return nil, fmt.Errorf("%s: worker ID is required", op)
	}
	telegramValues, err := telegramconfig.Parse(cfg.Telegram)
	if err != nil {
		return nil, fmt.Errorf("%s: telegram configuration: %w", op, err)
	}
	// Exports read every indicator from the analytics service, as the pages do.
	analyticsClient, err := analyticsbootstrap.Connect(cfg)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	services := buildAnalysisServices(cfg, analyticsClient)
	spoolSettings, err := cfg.ExportSpoolSettings()
	if err != nil {
		return nil, fmt.Errorf("%s: export spool settings: %w", op, err)
	}
	snapshotDeadline, err := cfg.AllIndicatorsSnapshotDeadline()
	if err != nil {
		return nil, fmt.Errorf("%s: all-indicators snapshot deadline: %w", op, err)
	}
	spoolBudget, err := excel.NewSpoolBudget(excel.SpoolBudgetConfig{
		Directory:         spoolSettings.Directory,
		PerExportMaxBytes: spoolSettings.PerExportMaxBytes,
		GlobalMaxBytes:    spoolSettings.GlobalMaxBytes,
		MinFreeBytes:      spoolSettings.MinFreeBytes,
		MaxConcurrent:     spoolSettings.MaxConcurrent,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: export spool budget: %w", op, err)
	}

	s3, err := buildS3(ctx, cfg.ObjectStorage)
	if err != nil {
		return nil, fmt.Errorf("%s: create object storage client: %w", op, err)
	}

	telegramSvc := buildTelegramService(cfg.Telegram, telegramValues, deps.Queries)

	unloadExcelRepo := unloadexcelrepo.NewUnloadExcelRepository(
		deps.TxSource,
		deps.Queries,
		func(tx pgx.Tx) unloadexcelrepo.Queries { return deps.QueriesForTx(tx) },
	)
	worker, err := unload_excel.NewWorker(unload_excel.WorkerDependencies{
		Service: unload_excel.ServiceDependencies{
			Repository: unloadExcelRepo,
			Storage:    s3,
		},
		Indicators:     services.exportSources(),
		RiskIndicators: analyticsClient.RiskIndicatorReads(),
		Renderer:       unloadrenderer.New(spoolBudget),
		SpoolBudget:    spoolBudget,
		OpenSnapshot: func(ctx context.Context, deadline time.Duration) (unload_excel.AllIndicatorsSnapshot, error) {
			snapshotCtx, cancel, pinned, openErr := openPinned(ctx, analyticsClient, deadline)
			if openErr != nil {
				return nil, openErr
			}
			return allIndicatorsSnapshot{ctx: snapshotCtx, cancel: cancel, indicators: pinned}, nil
		},
		OpenIndicatorSnapshot: newIndicatorSnapshotOpener(cfg, analyticsClient),
		AllIndicatorsDeadline: snapshotDeadline,
		Telegram:              telegramSvc,
		WorkerID:              deps.WorkerID,
		SecretKey:             cfg.AuthSecretKey,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: construct worker: %w", op, err)
	}
	return worker, nil
}

type analysisServices struct {
	contractDiff          *contract_diff.Service
	pair                  *pairservice.Service
	problematicContracts  *problematicservice.Service
	dumping               *dumpingservice.Service
	minimalDumping        *minimaldumpingservice.Service
	frequentCobidders     *frequentcobiddersservice.Service
	anomalousPrices       *anomalouspricesservice.Service
	contractFragmentation *contractfragmentationservice.Service
	suspiciousContracts   *suspiciouscontractsservice.Service
}

// buildAnalysisServices builds the export sources from client, indicators and
// company names alike.
func buildAnalysisServices(
	cfg *config.Config,
	client *analyticsadapter.Client,
) analysisServices {
	customerSupplierRepo := customersuppliersvc.NewService(client.FactReads())
	return analysisServices{
		contractDiff:          contract_diff.NewContractDiffService(client.ContractSumIncreaseReads(), customerSupplierRepo, nil),
		pair:                  pairservice.NewCustomerSupplierPairService(client.PartnershipIntensityReads(), customerSupplierRepo, nil),
		problematicContracts:  problematicservice.NewProblematicContractService(client.AcceleratedPaymentsReads(), customerSupplierRepo, nil),
		dumping:               dumpingservice.NewDumpingContractsService(client.SuperDumpingReads(), customerSupplierRepo, nil),
		minimalDumping:        minimaldumpingservice.NewMinimalDumpingContractsService(client.MinimalDumpingReads(), customerSupplierRepo, nil),
		frequentCobidders:     frequentcobiddersservice.NewService(client.JointBiddersReads(), client.FactReads(), customerSupplierRepo, nil),
		anomalousPrices:       anomalouspricesservice.NewService(client.AnomalousPricesReads(), customerSupplierRepo, nil),
		contractFragmentation: contractfragmentationservice.NewContractFragmentationService(client.ContractFragmentationReads(), customerSupplierRepo, nil),
		suspiciousContracts: suspiciouscontractsservice.NewService(
			client.SuspiciousContractReads(),
			client.FactReads(),
			cfg.SuspiciousContracts,
		),
	}
}

func buildS3(ctx context.Context, cfg config.ObjectStorage) (unload_excel.S3, error) {
	client, err := adapter.NewClient(ctx, &cfg)
	if err != nil {
		return nil, err
	}
	return adapter.NewAdapter(client, cfg.PublicUrl, cfg.Bucket), nil
}

func buildTelegramService(
	cfg config.ConfigTelegram,
	values telegramconfig.Values,
	queries Queries,
) unload_excel.TelegramService {
	telegramAdapter := tgAdapter.New(cfg.Token, values.ChatID)
	kvStore := postgreskv.NewClient(queries)
	telegramSvc := telegram.New(
		telegramAdapter,
		telegramrepo.NewRepository(queries),
		kvStore,
		values.TopicIDs,
	)
	return telegramimpl.New(telegramSvc)
}

func (s analysisServices) exportSources() unload_excel.IndicatorExportSources {
	return unload_excel.IndicatorExportSources{
		ContractDiff: s.contractDiff, CustomerSupplierPair: s.pair,
		ProblematicContracts: s.problematicContracts, DumpingContracts: s.dumping,
		MinimalDumping: s.minimalDumping, FrequentCobidders: s.frequentCobidders,
		AnomalousPrices: s.anomalousPrices, ContractFragmentation: s.contractFragmentation,
		SuspiciousContracts: s.suspiciousContracts,
	}
}

// newIndicatorSnapshotOpener binds an export to the build published when it
// opens, so pages read one after another never mix two builds, and bounds it
// by the deadline.
func newIndicatorSnapshotOpener(cfg *config.Config, client *analyticsadapter.Client) unload_excel.IndicatorSnapshotOpener {
	return func(ctx context.Context, deadline time.Duration) (unload_excel.IndicatorExportSources, func() error, error) {
		_, cancel, pinned, err := openPinned(ctx, client, deadline)
		if err != nil {
			return unload_excel.IndicatorExportSources{}, nil, err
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
) ([]modelcontract.Contract, error) {
	return s.indicators.FactReads().ListContracts(s.ctx, filter, afterID, limit)
}

func (s allIndicatorsSnapshot) ListContractPayments(
	_ context.Context, filter export.GetIndicatorFilter, afterContractID int64, afterPayDate string, limit int32,
) ([]modelcontract.Payment, error) {
	return s.indicators.FactReads().ListContractPayments(s.ctx, filter, afterContractID, afterPayDate, limit)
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
