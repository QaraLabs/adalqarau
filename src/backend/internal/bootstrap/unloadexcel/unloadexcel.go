package unloadexcel

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel/unloadrenderer"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	tgAdapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	telegramimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/telegram"
	argusbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/argus"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	customersupplierrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/customer_supplier"
	jointbiddersrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/joint_bidders"
	suspiciouscontractsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/suspicious_contracts"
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
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type Queries interface {
	SetAllIndicatorsSnapshotStatementTimeout(context.Context, string) error
	postgreskv.Queries
	customersupplierrepo.Queries
	contractrepo.Queries
	jointbiddersrepo.Queries
	suspiciouscontractsrepo.Queries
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
	// Exports read every indicator from Argus, as the pages do.
	argusClient, err := argusbootstrap.Connect(cfg)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	services := buildAnalysisServices(cfg, argusClient, deps)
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
	snapshotRepository := unloadexcelrepo.NewAllIndicatorsSnapshotRepository(
		deps.TxSource,
		func(tx pgx.Tx) unloadexcelrepo.AllIndicatorsQueries { return deps.QueriesForTx(tx) },
	)
	worker, err := unload_excel.NewWorker(unload_excel.WorkerDependencies{
		Service: unload_excel.ServiceDependencies{
			Repository: unloadExcelRepo,
			Storage:    s3,
		},
		Indicators:     services.exportSources(),
		RiskIndicators: argusClient.RiskIndicatorReads(),
		Renderer:       unloadrenderer.New(spoolBudget),
		SpoolBudget:    spoolBudget,
		OpenSnapshot: func(ctx context.Context, deadline time.Duration) (unload_excel.AllIndicatorsSnapshot, error) {
			snapshot, openErr := snapshotRepository.Open(ctx, deadline)
			if openErr != nil {
				return nil, openErr
			}
			pinned, pinErr := pinForExport(snapshot.Context(), argusClient)
			if pinErr != nil {
				return nil, errors.Join(pinErr, snapshot.Close())
			}
			return allIndicatorsSnapshot{AllIndicatorsSnapshot: snapshot, indicators: pinned}, nil
		},
		OpenIndicatorSnapshot: newIndicatorSnapshotOpener(cfg, argusClient, deps, snapshotRepository),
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

// buildAnalysisServices builds the export sources: indicators from client,
// company names from the PostgreSQL facts.
func buildAnalysisServices(
	cfg *config.Config,
	client *argusadapter.Client,
	deps Dependencies,
) analysisServices {
	customerSupplierRepo := customersuppliersvc.NewService(customersupplierrepo.NewRepository(deps.Queries))
	return analysisServices{
		contractDiff:          contract_diff.NewContractDiffService(client.ContractSumIncreaseReads(), customerSupplierRepo, nil),
		pair:                  pairservice.NewCustomerSupplierPairService(client.PartnershipIntensityReads(), customerSupplierRepo, nil),
		problematicContracts:  problematicservice.NewProblematicContractService(client.AcceleratedPaymentsReads(), customerSupplierRepo, nil),
		dumping:               dumpingservice.NewDumpingContractsService(client.SuperDumpingReads(), customerSupplierRepo, nil),
		minimalDumping:        minimaldumpingservice.NewMinimalDumpingContractsService(client.MinimalDumpingReads(), customerSupplierRepo, nil),
		frequentCobidders:     frequentcobiddersservice.NewService(client.JointBiddersReads(), jointbiddersrepo.NewRepository(deps.Queries), customerSupplierRepo, nil),
		anomalousPrices:       anomalouspricesservice.NewService(client.AnomalousPricesReads(), customerSupplierRepo, nil),
		contractFragmentation: contractfragmentationservice.NewContractFragmentationService(client.ContractFragmentationReads(), customerSupplierRepo, nil),
		suspiciousContracts: suspiciouscontractsservice.NewService(
			client.SuspiciousContractReads(),
			suspiciouscontractsrepo.NewRepository(deps.Queries),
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

// newIndicatorSnapshotOpener binds an export's PostgreSQL reads to one
// bounded snapshot, and its Argus reads to the build published when the
// export opens, so pages read one after another never mix two builds.
func newIndicatorSnapshotOpener(
	cfg *config.Config,
	client *argusadapter.Client,
	deps Dependencies,
	repository *unloadexcelrepo.AllIndicatorsSnapshotRepository,
) unload_excel.IndicatorSnapshotOpener {
	return func(ctx context.Context, deadline time.Duration) (unload_excel.IndicatorExportSources, func() error, error) {
		snapshot, err := repository.Open(ctx, deadline)
		if err != nil {
			return unload_excel.IndicatorExportSources{}, nil, err
		}
		pinned, err := pinForExport(snapshot.Context(), client)
		if err != nil {
			return unload_excel.IndicatorExportSources{}, nil, errors.Join(err, snapshot.Close())
		}
		scoped := deps
		scoped.Queries = deps.QueriesForTx(snapshot.Transaction())
		sources := buildAnalysisServices(cfg, pinned, scoped).exportSources()
		sources.RiskIndicators = pinned.RiskIndicatorReads()
		return sources, snapshot.Close, nil
	}
}

// pinForExport returns a client pinned to the build published when the
// export opens, so every page and every sheet of the export comes from that
// build even if another is published meanwhile.
func pinForExport(ctx context.Context, client *argusadapter.Client) (*argusadapter.Client, error) {
	pinned, err := client.Pinned(ctx)
	if err != nil {
		return nil, fmt.Errorf("pin argus build for export: %w", err)
	}
	return pinned, nil
}

// allIndicatorsSnapshot is the all-indicators export: its indicator sheets
// from one pinned build, its contract and payment sheets from the PostgreSQL
// snapshot, which also owns closing it. The two are separate snapshots: the
// indicator sheets match what the pages show. Indicator reads run under the
// snapshot's context, so its deadline bounds the whole export.
type allIndicatorsSnapshot struct {
	*unloadexcelrepo.AllIndicatorsSnapshot
	indicators *argusadapter.Client
}

func (s allIndicatorsSnapshot) ListContractDiffs(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.ContractDiff, error) {
	return s.indicators.ContractSumIncreaseReads().ListExportBatch(s.Context(), filter, afterID, limit)
}

func (s allIndicatorsSnapshot) ListCustomerSupplierPairs(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.CustomerSupplierPair, error) {
	return s.indicators.PartnershipIntensityReads().ListExportBatch(s.Context(), filter, afterID, limit)
}

func (s allIndicatorsSnapshot) ListProblematicContracts(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.ProblematicContract, error) {
	return s.indicators.AcceleratedPaymentsReads().ListExportBatch(s.Context(), filter, afterID, limit)
}

func (s allIndicatorsSnapshot) ListDumpingContracts(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.DumpingContract, error) {
	return s.indicators.SuperDumpingReads().ListExportBatch(s.Context(), filter, afterID, limit)
}

func (s allIndicatorsSnapshot) ListMinimalDumpingContracts(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.MinimalDumpingContract, error) {
	return s.indicators.MinimalDumpingReads().ListExportBatch(s.Context(), filter, afterID, limit)
}
