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
	acceleratedpaymentsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/accelerated_payments"
	anomalouspricesrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/anomalous_prices"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	contractfragmentationrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_fragmentation"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	customersupplierrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/customer_supplier"
	jointbiddersrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/joint_bidders"
	minimaldumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/minimal_dumping"
	partnershiprepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/partnership_intensity"
	riskindicatorsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/risk_indicators"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	superdumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/super_dumping"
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
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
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
	serviceconfigrepo.Queries
	acceleratedpaymentsrepo.Queries
	contractdiffrepo.Queries
	partnershiprepo.Queries
	contractrepo.Queries
	superdumpingrepo.Queries
	minimaldumpingrepo.Queries
	jointbiddersrepo.Queries
	anomalouspricesrepo.Queries
	contractfragmentationrepo.Queries
	suspiciouscontractsrepo.Queries
	riskindicatorsrepo.Queries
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
	// Exports read each indicator where the API reads it, so a file never
	// shows what the pages no longer show.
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
		RiskIndicators: argusbootstrap.RiskIndicatorsRepositoryFor(cfg, argusClient, riskindicatorsrepo.NewRepository(deps.Queries)),
		Renderer:       unloadrenderer.New(spoolBudget),
		SpoolBudget:    spoolBudget,
		OpenSnapshot: func(ctx context.Context, deadline time.Duration) (unload_excel.AllIndicatorsSnapshot, error) {
			snapshot, openErr := snapshotRepository.Open(ctx, deadline)
			if openErr != nil {
				return nil, openErr
			}
			pinned, pinErr := argusbootstrap.PinForExport(snapshot.Context(), argusClient)
			if pinErr != nil {
				return nil, errors.Join(pinErr, snapshot.Close())
			}
			return argusbootstrap.AllIndicatorsSnapshot(snapshot.Context(), cfg, pinned, snapshot), nil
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

// buildAnalysisServices builds the export sources over the same Argus routing
// as the API. client is nil when Argus is not configured.
func buildAnalysisServices(
	cfg *config.Config,
	client *argusadapter.Client,
	deps Dependencies,
) analysisServices {
	customerSupplierRepo := customersuppliersvc.NewService(customersupplierrepo.NewRepository(deps.Queries))
	configRepo := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(deps.Queries))

	problematicContractService := problematicservice.NewProblematicContractService(
		argusbootstrap.AcceleratedPaymentsRepository(cfg, client, acceleratedpaymentsrepo.NewRepository(deps.Queries)),
		customerSupplierRepo,
		configRepo,

		nil)

	contractDiffService := contract_diff.NewContractDiffService(
		argusbootstrap.ContractSumIncreaseRepository(cfg, client, contractdiffrepo.NewRepository(deps.Queries)),
		customerSupplierRepo,
		configRepo,

		nil)

	pairService := pairservice.NewCustomerSupplierPairService(
		argusbootstrap.PartnershipIntensityRepository(cfg, client, partnershiprepo.NewRepository(deps.Queries)),
		customerSupplierRepo,
		configRepo,

		nil)

	dumpingService := dumpingservice.NewDumpingContractsService(
		argusbootstrap.SuperDumpingRepository(cfg, client, superdumpingrepo.NewRepository(deps.Queries)),
		customerSupplierRepo,
		configRepo,

		nil)

	minimalDumpingService := minimaldumpingservice.NewMinimalDumpingContractsService(
		argusbootstrap.MinimalDumpingRepository(cfg, client, minimaldumpingrepo.NewRepository(deps.Queries)),
		customerSupplierRepo,
		configRepo,

		nil)

	frequentCobiddersService := frequentcobiddersservice.NewService(
		argusbootstrap.JointBiddersRepository(cfg, client, jointbiddersrepo.NewRepository(deps.Queries)),
		customerSupplierRepo,
		configRepo,
		nil,
	)
	anomalousPricesService := anomalouspricesservice.NewService(
		argusbootstrap.AnomalousPricesRepository(cfg, client, anomalouspricesrepo.NewRepository(
			deps.Queries,
			deps.TxSource,
			func(tx pgx.Tx) anomalouspricesrepo.Queries { return deps.QueriesForTx(tx) },
		)),
		configRepo,
		customerSupplierRepo,
		nil,
	)
	contractFragmentationService := contractfragmentationservice.NewContractFragmentationService(
		argusbootstrap.ContractFragmentationRepository(cfg, client, contractfragmentationrepo.NewRepository(deps.Queries)),
		customerSupplierRepo,
		configRepo,

		nil)

	return analysisServices{
		contractDiff:          contractDiffService,
		pair:                  pairService,
		problematicContracts:  problematicContractService,
		dumping:               dumpingService,
		minimalDumping:        minimalDumpingService,
		frequentCobidders:     frequentCobiddersService,
		anomalousPrices:       anomalousPricesService,
		contractFragmentation: contractFragmentationService,
		suspiciousContracts: buildSuspiciousContractsService(
			cfg,
			client,
			deps,
		),
	}
}

func buildSuspiciousContractsService(
	cfg *config.Config,
	client *argusadapter.Client,
	deps Dependencies,
) *suspiciouscontractsservice.Service {
	repo := suspiciouscontractsrepo.NewRepository(
		deps.TxSource,
		deps.Queries,
		func(tx pgx.Tx) suspiciouscontractsrepo.Queries { return deps.QueriesForTx(tx) },
	)
	return suspiciouscontractsservice.NewService(
		argusbootstrap.SuspiciousContractsRepository(cfg, client, repo), cfg.SuspiciousContracts)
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
// export opens, so pages read one after another never mix two builds. The
// two are separate snapshots; a routed indicator reads only the build.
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
		pinned, err := argusbootstrap.PinForExport(snapshot.Context(), client)
		if err != nil {
			return unload_excel.IndicatorExportSources{}, nil, errors.Join(err, snapshot.Close())
		}
		scoped := deps
		scoped.Queries = deps.QueriesForTx(snapshot.Transaction())
		sources := buildAnalysisServices(cfg, pinned, scoped).exportSources()
		sources.RiskIndicators = argusbootstrap.RiskIndicatorsRepositoryFor(cfg, pinned, riskindicatorsrepo.NewRepository(scoped.Queries))
		return sources, snapshot.Close, nil
	}
}
