package internal

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	tgAdapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	problematicimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/accelerated_payments"
	adminimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/admin"
	anomalouspricesimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/anomalous_prices"
	authimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/auth"
	companyindicatorsimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/company_indicators"
	contractfragmentationimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/contract_fragmentation"
	contractdiffimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/contract_sum_increase"
	homeimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/home"
	frequentcobiddersimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/joint_bidders"
	minimaldumpingimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/minimal_dumping"
	pairimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/partnership_intensity"
	riskindicatorsimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/risk_indicators"
	dumpingimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/super_dumping"
	suspiciouscontractsimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/suspicious_contracts"
	telegramimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/telegram"
	unloadexcelimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/unload_excel"
	visualizationimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/visualization"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
	suspiciouscontractsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/suspicious_contracts"
	unloadexcelrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/unload_excel"
	problematic "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	adminsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
	companyindicatorsstore "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators/store"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	contract_fragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	customersuppliersvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/customer_supplier"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	frequentcobidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	minimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	pair "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	riskindicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	dumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/dbpool"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/health"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// MaxConnectionLifetime defines the maximum lifetime for database connections.
	MaxConnectionLifetime = 30 * time.Minute
	// MaxConnectionIdleTime defines the maximum idle time for database connections.
	MaxConnectionIdleTime = 5 * time.Minute
	// DatabaseConnectTimeout defines the timeout for database connection attempts.
	DatabaseConnectTimeout = 10 * time.Second
	// DatabasePingTimeout defines the timeout for verifying database connectivity.
	DatabasePingTimeout = 10 * time.Second
)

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

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

type Queries interface {
	postgreskv.Queries
	homerepo.Queries
	suspiciouscontractsrepo.Queries
	unloadexcelrepo.Queries
	problematic.Queries
	adminsvc.Queries
	anomalousprices.Queries
	auth.Queries
	companyindicatorsstore.Queries
	contract.Queries
	contract_fragmentation.Queries
	contract_diff.Queries
	customersuppliersvc.Queries
	frequentcobidders.Queries
	minimaldumping.Queries
	pair.Queries
	riskindicators.Queries
	serviceconfigsvc.Queries
	dumping.Queries
	telegram.Queries
	GetIndicatorResponseCache(context.Context, string) (db.IndicatorResponseCache, error)
	UpsertIndicatorResponseCache(context.Context, db.UpsertIndicatorResponseCacheParams) error
}

type Dependencies struct {
	Services        *Services
	Servers         *Servers
	AuthSvc         *auth.Service
	TelegramSvc     *telegram.Service
	Config          *config.Config
	CTX             context.Context
	Cancel          context.CancelFunc
	ShutdownManager *GracefulShutdownManager
	Pool            *pgxpool.Pool
	Queries         Queries
	HealthChecker   *health.Checker
	HealthHandler   *health.Handler
}

type Services struct {
	Admin                 *adminsvc.Service
	AnomalousPrices       *anomalousprices.Service
	ContractFragmentation *contract_fragmentation.Service
	ContractDiff          *contract_diff.Service
	Pair                  *pair.Service
	Problematic           *problematic.Service
	Auth                  *auth.Service
	Contract              *contract.Service
	UnloadExcel           *unload_excel.Service
	Dumping               *dumping.Service
	MinimalDumping        *minimaldumping.Service
	FrequentCobidders     *frequentcobidders.Service
	Home                  *homesvc.Service
	Telegram              *telegramimpl.Service
	TelegramSvc           *telegram.Service
	CompanyIndicators     *companyindicators.Service
	SuspiciousContracts   *suspiciouscontracts.Service
	RiskIndicators        *riskindicators.Service
}

type Servers struct {
	Admin                 *adminimpl.Implementation
	AnomalousPrices       *anomalouspricesimpl.Implementation
	ContractFragmentation *contractfragmentationimpl.Implementation
	ContractDiff          *contractdiffimpl.Implementation
	Pair                  *pairimpl.Implementation
	Problematic           *problematicimpl.Implementation
	Auth                  *authimpl.Implementation
	UnloadExcel           *unloadexcelimpl.Implementation
	Dumping               *dumpingimpl.Implementation
	MinimalDumping        *minimaldumpingimpl.Implementation
	FrequentCobidders     *frequentcobiddersimpl.Implementation
	Home                  *homeimpl.Implementation
	SuspiciousContracts   *suspiciouscontractsimpl.Implementation
	Telegram              *telegramimpl.Service
	CompanyIndicators     *companyindicatorsimpl.Implementation
	Visualization         *visualizationimpl.Implementation
	RiskIndicators        *riskindicatorsimpl.Implementation
}

func InitializeApp() (*config.Config, error) {
	const op = "internal.InitializeApp"

	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("%s: load configuration: %w", op, err)
	}

	return cfg, nil
}

func SetupDatabase(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	const op = "internal.SetupDatabase"

	dsn := config.DatabaseDSN(cfg)

	// Parse the DSN and configure timeouts
	parseConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("%s: parse database config: %w", op, err)
	}

	// Configure connection pool timeouts
	parseConfig.MaxConnLifetime = MaxConnectionLifetime
	parseConfig.MaxConnIdleTime = MaxConnectionIdleTime
	parseConfig.ConnConfig.ConnectTimeout = DatabaseConnectTimeout
	parseConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	if err = dbpool.ApplyEnv(parseConfig, dbpool.Options{
		MaxConns:          8,
		HealthCheckPeriod: time.Minute,
	}); err != nil {
		return nil, fmt.Errorf("%s: configure database pool: %w", op, err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, parseConfig)
	if err != nil {
		return nil, fmt.Errorf("%s: create database pool: %w", op, err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, DatabasePingTimeout)
	defer cancel()
	pingErr := pool.Ping(pingCtx)
	if pingErr != nil {
		pool.Close()
		return nil, fmt.Errorf("%s: ping database: %w", op, pingErr)
	}
	return pool, nil
}

func SetupDependencies(
	ctx context.Context,
	cfg config.Config,
	pool *pgxpool.Pool,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
) (*Dependencies, error) {
	const op = "internal.SetupDependencies"

	// Create shutdown manager early
	shutdownManager := NewGracefulShutdownManager()

	// Register database cleanup
	SetupDatabaseShutdown(shutdownManager, pool)

	minioS3Client, err := adapter.NewMinioClient(ctx, &cfg.Minio)
	if err != nil {
		return nil, fmt.Errorf("%s: create minio client: %w", op, err)
	}
	s3 := adapter.NewAdapter(minioS3Client, cfg.Minio.PublicUrl, cfg.Minio.Bucket)

	kvStore := postgreskv.NewClient(queries)

	repos := setupRepositories(pool, queries, queriesForTx)
	services := setupServices(ctx, cfg, pool, queries, queriesForTx, repos, s3, kvStore)
	servers := setupServiceServers(services)

	// Setup health checker and handler
	healthChecker, err := health.NewChecker(pool, s3)
	if err != nil {
		return nil, fmt.Errorf("%s: create health checker: %w", op, err)
	}
	healthHandler := health.NewHandler(healthChecker)

	ctx, cancel := context.WithCancel(ctx)

	return &Dependencies{
		Services:        services,
		Servers:         servers,
		AuthSvc:         services.Auth,
		TelegramSvc:     services.TelegramSvc,
		Config:          &cfg,
		CTX:             ctx,
		Cancel:          cancel,
		ShutdownManager: shutdownManager,
		Pool:            pool,
		Queries:         queries,
		HealthChecker:   healthChecker,
		HealthHandler:   healthHandler,
	}, nil
}

func setupRepositories(
	txSource TxSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
) struct {
	CustomerSupplier    *customersuppliersvc.Service
	UnloadExcel         *unloadexcelrepo.Repository
	Home                *homerepo.Repository
	CompanyIndicators   *companyindicatorsstore.Repository
	ServiceConfig       *serviceconfigsvc.Service
	SuspiciousContracts *suspiciouscontractsrepo.Repository
} {
	return struct {
		CustomerSupplier    *customersuppliersvc.Service
		UnloadExcel         *unloadexcelrepo.Repository
		Home                *homerepo.Repository
		CompanyIndicators   *companyindicatorsstore.Repository
		ServiceConfig       *serviceconfigsvc.Service
		SuspiciousContracts *suspiciouscontractsrepo.Repository
	}{
		CustomerSupplier: customersuppliersvc.NewService(queries),
		UnloadExcel: unloadexcelrepo.NewUnloadExcelRepository(
			txSource,
			queries,
			func(tx pgx.Tx) unloadexcelrepo.Queries { return queriesForTx(tx) },
		),
		Home:              homerepo.NewRepository(queries),
		CompanyIndicators: companyindicatorsstore.NewCompanyIndicatorsRepository(queries),
		ServiceConfig:     serviceconfigsvc.NewService(queries),
		SuspiciousContracts: suspiciouscontractsrepo.NewRepository(
			txSource,
			queries,
			func(tx pgx.Tx) suspiciouscontractsrepo.Queries { return queriesForTx(tx) },
		),
	}
}

func setupServices(
	ctx context.Context,
	cfg config.Config,
	txSource TxSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
	repos struct {
		CustomerSupplier    *customersuppliersvc.Service
		UnloadExcel         *unloadexcelrepo.Repository
		Home                *homerepo.Repository
		CompanyIndicators   *companyindicatorsstore.Repository
		ServiceConfig       *serviceconfigsvc.Service
		SuspiciousContracts *suspiciouscontractsrepo.Repository
	},
	s3 *adapter.Adapter,
	kvStore *postgreskv.Client,
) *Services {
	chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
	if err != nil {
		// Handle error - for now, just log and use 0
		logger.Warnf(ctx, "Error parsing telegram chat ID, using 0: %v", err)
		chatID = 0
	}
	telegramAdapter := tgAdapter.New(cfg.Telegram.Token, chatID)
	topicIDs := parseTelegramTopicIDs(ctx, cfg.Telegram.Topics)
	telegramSvc := telegram.New(telegramAdapter, queries, kvStore, topicIDs)
	telegramAppSvc := telegramimpl.New(telegramSvc)

	// Create cache service
	cacheSvc := cache.New(kvStore)

	contractDiffSvc := contract_diff.NewContractDiffService(
		queries,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)
	contractFragmentationSvc := contract_fragmentation.NewContractFragmentationService(
		queries,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)
	pairSvc := pair.NewCustomerSupplierPairService(
		queries,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)
	problematicSvc := problematic.NewProblematicContractService(
		queries,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)
	authSvc := auth.NewAuthService(queries)
	contractSvc := contract.NewContractService(
		queries,
		txSource,
		func(tx pgx.Tx) contract.Queries { return queriesForTx(tx) },
		repos.ServiceConfig,
	)
	dumpingSvc := dumping.NewDumpingContractsService(
		queries,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)
	minimalDumpingSvc := minimaldumping.NewMinimalDumpingContractsService(
		queries,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)

	companyIndicatorsSvc := companyindicators.NewCompanyIndicatorsService(
		repos.CompanyIndicators,
		repos.CustomerSupplier,
		s3,
	).WithCompanyReportNotifier(telegramAppSvc)

	frequentCobiddersSvc := frequentcobidders.NewService(
		queries,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)

	anomalousPricesSvc := anomalousprices.NewService(
		queries,
		txSource,
		func(tx pgx.Tx) anomalousprices.Queries { return queriesForTx(tx) },
		repos.ServiceConfig,
		repos.CustomerSupplier,
		telegramSvc,
		cacheSvc,
	)

	suspiciousContractsSvc := suspiciouscontracts.NewService(
		repos.SuspiciousContracts,
		cfg.SuspiciousContracts,
	)
	riskIndicatorsSvc := riskindicators.NewService(queries, repos.ServiceConfig)

	adminSvc := adminsvc.NewService(queries, s3)

	homeService := homesvc.NewService(repos.Home, cacheSvc)

	unloadExcelSvc := unload_excel.NewUnloadExcelService(
		repos.UnloadExcel,
		contractDiffSvc,
		pairSvc,
		problematicSvc,
		dumpingSvc,
		minimalDumpingSvc,
		frequentCobiddersSvc,
		anomalousPricesSvc,
		contractFragmentationSvc,
		suspiciousContractsSvc,
		contractSvc,
		s3,
		cfg.Minio,
		telegramAppSvc,
		cfg.AuthSecretKey,
	).WithCompanyReports(
		repos.CompanyIndicators,
		s3,
		repos.CustomerSupplier,
		repos.CompanyIndicators,
	)

	return &Services{
		Admin:                 adminSvc,
		AnomalousPrices:       anomalousPricesSvc,
		ContractFragmentation: contractFragmentationSvc,
		ContractDiff:          contractDiffSvc,
		Pair:                  pairSvc,
		Problematic:           problematicSvc,
		Auth:                  authSvc,
		Contract:              contractSvc,
		UnloadExcel:           unloadExcelSvc,
		Dumping:               dumpingSvc,
		MinimalDumping:        minimalDumpingSvc,
		FrequentCobidders:     frequentCobiddersSvc,
		Home:                  homeService,
		Telegram:              telegramAppSvc,
		TelegramSvc:           telegramSvc,
		CompanyIndicators:     companyIndicatorsSvc,
		SuspiciousContracts:   suspiciousContractsSvc,
		RiskIndicators:        riskIndicatorsSvc,
	}
}

func setupServiceServers(services *Services) *Servers {
	return &Servers{
		Admin: adminimpl.NewAdminServiceServer(services.Admin),
		AnomalousPrices: anomalouspricesimpl.NewAnomalousPricesServiceServer(
			services.AnomalousPrices,
		),
		ContractFragmentation: contractfragmentationimpl.NewContractFragmentationServiceServer(
			services.ContractFragmentation,
		),
		ContractDiff: contractdiffimpl.NewContractDiffServiceServer(services.ContractDiff),
		Pair:         pairimpl.NewCustomerSupplierPairServiceServer(services.Pair),
		Problematic:  problematicimpl.NewProblematicContractServiceServer(services.Problematic),
		Auth:         authimpl.NewAuthServiceServer(services.Auth),
		UnloadExcel:  unloadexcelimpl.NewUnloadExcelServiceServer(services.UnloadExcel),
		Dumping:      dumpingimpl.NewDumpingContractServiceServer(services.Dumping),
		MinimalDumping: minimaldumpingimpl.NewMinimalDumpingContractServiceServer(
			services.MinimalDumping,
		),
		FrequentCobidders: frequentcobiddersimpl.NewFrequentCobiddersServiceServer(
			services.FrequentCobidders,
		),
		Home: homeimpl.NewHomeServiceServer(services.Home),
		SuspiciousContracts: suspiciouscontractsimpl.NewSuspiciousContractsServiceServer(
			services.SuspiciousContracts,
		),
		Telegram: services.Telegram,
		CompanyIndicators: companyindicatorsimpl.NewCompanyIndicatorsServiceServer(
			services.CompanyIndicators,
		),
		Visualization: visualizationimpl.NewVisualizationServiceServer(
			services.Home,
			services.RiskIndicators,
		),
		RiskIndicators: riskindicatorsimpl.NewRiskIndicatorsServiceServer(
			services.RiskIndicators,
		),
	}
}
