package unloadexcel

import (
	"context"
	"fmt"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	tgAdapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	telegramimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/telegram"
	suspiciouscontractsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/suspicious_contracts"
	unloadexcelrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/unload_excel"
	problematicservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	anomalouspricesservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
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
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/e2elifecycle"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type Queries interface {
	SetAllIndicatorsSnapshotStatementTimeout(context.Context, string) error
	postgreskv.Queries
	customersuppliersvc.Queries
	serviceconfigsvc.Queries
	problematicservice.Queries
	contract_diff.Queries
	pairservice.Queries
	contract.Queries
	dumpingservice.Queries
	minimaldumpingservice.Queries
	frequentcobiddersservice.Queries
	anomalouspricesservice.Queries
	contractfragmentationservice.Queries
	suspiciouscontractsrepo.Queries
	unloadexcelrepo.Queries
	telegram.Queries
}

type Dependencies struct {
	TxSource          TxSource
	Queries           Queries
	QueriesForTx      func(pgx.Tx) Queries
	WorkerID          string
	E2ELifecyclePool  *pgxpool.Pool
	E2EQueriesForConn e2elifecycle.QueriesForConn
}

// BuildService constructs the unload excel service with all required dependencies.
func BuildService(
	ctx context.Context,
	cfg *config.Config,
	deps Dependencies,
) (*unload_excel.Service, error) {
	const op = "unloadexcelwiring.BuildService"
	if deps.WorkerID == "" {
		return nil, fmt.Errorf("%s: worker ID is required", op)
	}
	e2eSettings, err := cfg.E2ESettings()
	if err != nil {
		return nil, fmt.Errorf("%s: E2E settings: %w", op, err)
	}
	var e2eLeaseManager *e2elifecycle.Manager
	if e2eSettings.Enabled {
		if deps.E2ELifecyclePool == nil || deps.E2EQueriesForConn == nil {
			return nil, fmt.Errorf("%s: E2E lifecycle database is required when password auth is enabled", op)
		}
		e2eLeaseManager = e2elifecycle.NewManager(
			deps.E2ELifecyclePool,
			deps.E2EQueriesForConn,
		)
	}

	services := buildAnalysisServices(cfg, deps, e2eLeaseManager)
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

	s3, err := buildS3(ctx, cfg.Minio)
	if err != nil {
		return nil, fmt.Errorf("%s: create minio client: %w", op, err)
	}

	telegramSvc, err := buildTelegramService(ctx, cfg.Telegram, deps.Queries)
	if err != nil {
		return nil, fmt.Errorf("%s: parse telegram chat ID: %w", op, err)
	}

	unloadExcelRepo := unloadexcelrepo.NewUnloadExcelRepository(
		deps.TxSource,
		deps.Queries,
		func(tx pgx.Tx) unloadexcelrepo.Queries { return deps.QueriesForTx(tx) },
	)
	unloadExcelSvc := unload_excel.NewUnloadExcelService(
		unloadExcelRepo,
		services.contractDiff,
		services.pair,
		services.problematicContracts,
		services.dumping,
		services.minimalDumping,
		services.frequentCobidders,
		services.anomalousPrices,
		services.contractFragmentation,
		services.suspiciousContracts,
		services.contract,
		s3,
		cfg.Minio,
		telegramSvc,
		cfg.AuthSecretKey,
	)

	return unloadExcelSvc.WithWorkerID(deps.WorkerID).
		WithAllIndicatorsSnapshot(
			deps.TxSource,
			func(tx pgx.Tx) unload_excel.AllIndicatorsQueries { return deps.QueriesForTx(tx) },
			spoolBudget,
			snapshotDeadline,
		).
		WithE2ERunLeaseManager(e2eLeaseManager), nil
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
	contract              *contract.Service
}

func buildAnalysisServices(
	cfg *config.Config,
	deps Dependencies,
	e2eLifecycleManager *e2elifecycle.Manager,
) analysisServices {
	customerSupplierRepo := customersuppliersvc.NewService(deps.Queries)
	configRepo := serviceconfigsvc.NewService(deps.Queries)

	problematicContractService := problematicservice.NewProblematicContractService(
		deps.Queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)
	contractDiffService := contract_diff.NewContractDiffService(
		deps.Queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)
	pairService := pairservice.NewCustomerSupplierPairService(
		deps.Queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)
	contractService := contract.NewContractService(
		deps.Queries,
		deps.TxSource,
		func(tx pgx.Tx) contract.Queries { return deps.QueriesForTx(tx) },
		configRepo,
	)
	dumpingService := dumpingservice.NewDumpingContractsService(
		deps.Queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)
	minimalDumpingService := minimaldumpingservice.NewMinimalDumpingContractsService(
		deps.Queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)
	frequentCobiddersService := frequentcobiddersservice.NewService(
		deps.Queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)
	anomalousPricesService := anomalouspricesservice.NewService(
		deps.Queries,
		deps.TxSource,
		func(tx pgx.Tx) anomalouspricesservice.Queries { return deps.QueriesForTx(tx) },
		configRepo,
		customerSupplierRepo,
		nil,
		nil,
	)
	contractFragmentationService := contractfragmentationservice.NewContractFragmentationService(
		deps.Queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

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
			deps,
			e2eLifecycleManager,
		),
		contract: contractService,
	}
}

func buildSuspiciousContractsService(
	cfg *config.Config,
	deps Dependencies,
	e2eLifecycleManager *e2elifecycle.Manager,
) *suspiciouscontractsservice.Service {
	repo := suspiciouscontractsrepo.NewRepository(
		deps.TxSource,
		deps.Queries,
		func(tx pgx.Tx) suspiciouscontractsrepo.Queries { return deps.QueriesForTx(tx) },
	)
	return suspiciouscontractsservice.NewService(repo, cfg.SuspiciousContracts).
		WithE2ELifecycleBarrier(e2eLifecycleManager)
}

func buildS3(ctx context.Context, cfg config.Minio) (unload_excel.S3, error) {
	client, err := adapter.NewMinioClient(ctx, &cfg)
	if err != nil {
		return nil, err
	}
	return adapter.NewAdapter(client, cfg.PublicUrl, cfg.Bucket), nil
}

func buildTelegramService(
	ctx context.Context,
	cfg config.ConfigTelegram,
	queries Queries,
) (unload_excel.TelegramService, error) {
	chatID, err := strconv.ParseInt(cfg.ChatId, 10, 64)
	if err != nil {
		return nil, err
	}
	telegramAdapter := tgAdapter.New(cfg.Token, chatID)
	kvStore := postgreskv.NewClient(queries)
	topicIDs := parseTelegramTopicIDs(ctx, cfg.Topics)
	telegramSvc := telegram.New(telegramAdapter, queries, kvStore, topicIDs)
	return telegramimpl.New(telegramSvc), nil
}

// parseTelegramTopicIDs parses topic IDs from config strings to telegram.TopicIDs.
func parseTelegramTopicIDs(
	ctx context.Context,
	topics config.ConfigTelegramTopics,
) telegram.TopicIDs {
	result := telegram.TopicIDs{}

	if v, err := strconv.Atoi(topics.Errors); err == nil {
		result.Errors = v
	} else if topics.Errors != "" && topics.Errors != "0" {
		logger.Warnf(ctx, "Error parsing telegram errors topic ID: %v", err)
	}

	if v, err := strconv.Atoi(topics.Unloads); err == nil {
		result.Unloads = v
	} else if topics.Unloads != "" && topics.Unloads != "0" {
		logger.Warnf(ctx, "Error parsing telegram unloads topic ID: %v", err)
	}

	if v, err := strconv.Atoi(topics.UserActions); err == nil {
		result.UserActions = v
	} else if topics.UserActions != "" && topics.UserActions != "0" {
		logger.Warnf(ctx, "Error parsing telegram user_actions topic ID: %v", err)
	}

	return result
}
