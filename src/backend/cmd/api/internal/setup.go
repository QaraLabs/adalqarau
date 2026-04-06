package internal

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/tools/health"

	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"

	process_analytics "github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_analytics"
	process_suspicious_contracts "github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_suspicious_contracts"
	"github.com/DACA-Project/daca/src/backend/config"
	postgreskv "github.com/DACA-Project/daca/src/backend/internal/adapter/postgres_kv"
	adapter "github.com/DACA-Project/daca/src/backend/internal/adapter/s3"
	tgAdapter "github.com/DACA-Project/daca/src/backend/internal/adapter/telegram"
	problematicimpl "github.com/DACA-Project/daca/src/backend/internal/app/accelerated_payments"
	adminimpl "github.com/DACA-Project/daca/src/backend/internal/app/admin"
	anomalouspricesimpl "github.com/DACA-Project/daca/src/backend/internal/app/anomalous_prices"
	authimpl "github.com/DACA-Project/daca/src/backend/internal/app/auth"
	companyindicatorsimpl "github.com/DACA-Project/daca/src/backend/internal/app/company_indicators"
	contractfragmentationimpl "github.com/DACA-Project/daca/src/backend/internal/app/contract_fragmentation"
	contractdiffimpl "github.com/DACA-Project/daca/src/backend/internal/app/contract_sum_increase"
	homeimpl "github.com/DACA-Project/daca/src/backend/internal/app/home"
	frequentcobiddersimpl "github.com/DACA-Project/daca/src/backend/internal/app/joint_bidders"
	minimaldumpingimpl "github.com/DACA-Project/daca/src/backend/internal/app/minimal_dumping"
	pairimpl "github.com/DACA-Project/daca/src/backend/internal/app/partnership_intensity"
	dumpingimpl "github.com/DACA-Project/daca/src/backend/internal/app/super_dumping"
	suspiciouscontractsimpl "github.com/DACA-Project/daca/src/backend/internal/app/suspicious_contracts"
	telegramimpl "github.com/DACA-Project/daca/src/backend/internal/app/telegram"
	unloadexcelimpl "github.com/DACA-Project/daca/src/backend/internal/app/unload_excel"
	visualizationimpl "github.com/DACA-Project/daca/src/backend/internal/app/visualization"
	problematicrepo "github.com/DACA-Project/daca/src/backend/internal/repository/accelerated_payments"
	adminrepo "github.com/DACA-Project/daca/src/backend/internal/repository/admin"
	anomalouspricesrepo "github.com/DACA-Project/daca/src/backend/internal/repository/anomalous_prices"
	authrepo "github.com/DACA-Project/daca/src/backend/internal/repository/auth"
	companyindicatorsrepo "github.com/DACA-Project/daca/src/backend/internal/repository/company_indicators"
	contractrepo "github.com/DACA-Project/daca/src/backend/internal/repository/contract"
	contractfragmentationrepo "github.com/DACA-Project/daca/src/backend/internal/repository/contract_fragmentation"
	contractdiffrepo "github.com/DACA-Project/daca/src/backend/internal/repository/contract_sum_increase"
	customersupplierrepo "github.com/DACA-Project/daca/src/backend/internal/repository/customer_supplier"
	homerepo "github.com/DACA-Project/daca/src/backend/internal/repository/home"
	frequentcobiddersrepo "github.com/DACA-Project/daca/src/backend/internal/repository/joint_bidders"
	minimaldumpingrepo "github.com/DACA-Project/daca/src/backend/internal/repository/minimal_dumping"
	pairrepo "github.com/DACA-Project/daca/src/backend/internal/repository/partnership_intensity"
	serviceconfigrepo "github.com/DACA-Project/daca/src/backend/internal/repository/serviceconfig"
	dumpingrepo "github.com/DACA-Project/daca/src/backend/internal/repository/super_dumping"
	suspiciouscontractsrepo "github.com/DACA-Project/daca/src/backend/internal/repository/suspicious_contracts"
	telegramrepo "github.com/DACA-Project/daca/src/backend/internal/repository/telegram"
	unloadexcelrepo "github.com/DACA-Project/daca/src/backend/internal/repository/unload_excel"
	problematic "github.com/DACA-Project/daca/src/backend/internal/service/accelerated_payments"
	adminsvc "github.com/DACA-Project/daca/src/backend/internal/service/admin"
	anomalousprices "github.com/DACA-Project/daca/src/backend/internal/service/anomalous_prices"
	"github.com/DACA-Project/daca/src/backend/internal/service/auth"
	"github.com/DACA-Project/daca/src/backend/internal/service/cache"
	companyindicators "github.com/DACA-Project/daca/src/backend/internal/service/company_indicators"
	"github.com/DACA-Project/daca/src/backend/internal/service/contract"
	contract_fragmentation "github.com/DACA-Project/daca/src/backend/internal/service/contract_fragmentation"
	contract_diff "github.com/DACA-Project/daca/src/backend/internal/service/contract_sum_increase"
	homesvc "github.com/DACA-Project/daca/src/backend/internal/service/home"
	frequentcobidders "github.com/DACA-Project/daca/src/backend/internal/service/joint_bidders"
	minimaldumping "github.com/DACA-Project/daca/src/backend/internal/service/minimal_dumping"
	pair "github.com/DACA-Project/daca/src/backend/internal/service/partnership_intensity"
	dumping "github.com/DACA-Project/daca/src/backend/internal/service/super_dumping"
	suspiciouscontracts "github.com/DACA-Project/daca/src/backend/internal/service/suspicious_contracts"
	"github.com/DACA-Project/daca/src/backend/internal/service/telegram"
	"github.com/DACA-Project/daca/src/backend/internal/service/token_blacklist"
	"github.com/DACA-Project/daca/src/backend/internal/service/unload_excel"
	"github.com/DACA-Project/daca/src/backend/internal/tools/cron"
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
	// ManualRefreshAnalyticsTimeout defines timeout for manual analytics refresh.
	ManualRefreshAnalyticsTimeout = 2 * time.Hour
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

type Dependencies struct {
	Services        *Services
	Servers         *Servers
	AuthSvc         *auth.Service
	TelegramSvc     *telegram.Service
	Config          *config.Config
	CTX             context.Context
	Cancel          context.CancelFunc
	ShutdownManager *GracefulShutdownManager
	Pool            *database.Pool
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
}

func InitializeApp() *config.Config {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}

	return cfg
}

func SetupDatabase(ctx context.Context, cfg config.Config) *database.Pool {
	hostPort := net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	// Parse the DSN and configure timeouts
	parseConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		logger.Fatalf(ctx, "Failed to parse database parseConfig: %v", err)
	}

	// Configure connection pool timeouts
	parseConfig.MaxConnLifetime = MaxConnectionLifetime
	parseConfig.MaxConnIdleTime = MaxConnectionIdleTime
	parseConfig.HealthCheckPeriod = 1 * time.Minute
	parseConfig.ConnConfig.ConnectTimeout = DatabaseConnectTimeout
	parseConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	pool, err := pgxpool.NewWithConfig(ctx, parseConfig)
	if err != nil {
		logger.Fatalf(ctx, "Failed to connect to database: %v", err)
	}

	RunMigrations(ctx, dsn)
	return database.NewPool(pool)
}

func SetupDependencies(
	ctx context.Context,
	cfg config.Config,
	pool *database.Pool,
) *Dependencies {
	// Create shutdown manager early
	shutdownManager := NewGracefulShutdownManager()

	// Register database cleanup
	SetupDatabaseShutdown(shutdownManager, pool)

	minioS3Client, err := adapter.NewMinioClient(ctx, &cfg.Minio)
	if err != nil {
		logger.Fatalf(ctx, "Error creating minio client: %v", err)
	}
	s3 := adapter.NewAdapter(minioS3Client, cfg.Minio.PublicUrl, cfg.Minio.Bucket)

	kvStore := postgreskv.NewClient(pool)

	repos := setupRepositories(pool)
	services := setupServices(ctx, cfg, pool, repos, s3, kvStore)
	servers := setupServiceServers(services)

	// Setup health checker and handler
	healthChecker, err := health.NewChecker(pool, s3)
	if err != nil {
		logger.Fatalf(ctx, "Error creating health checker: %v", err)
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
		HealthChecker:   healthChecker,
		HealthHandler:   healthHandler,
	}
}

func setupRepositories(pool *database.Pool) struct {
	Admin                 *adminrepo.Repository
	AnomalousPrices       *anomalouspricesrepo.Repository
	Pair                  *pairrepo.Repository
	ProblematicContract   *problematicrepo.Repository
	ContractFragmentation *contractfragmentationrepo.Repository
	ContractDiff          *contractdiffrepo.Repository
	CustomerSupplier      *customersupplierrepo.Repository
	Auth                  *authrepo.Repository
	Contract              *contractrepo.Repository
	UnloadExcel           *unloadexcelrepo.Repository
	Dumping               *dumpingrepo.Repository
	MinimalDumping        *minimaldumpingrepo.Repository
	FrequentCobidders     *frequentcobiddersrepo.Repository
	Home                  *homerepo.Repository
	Telegram              telegramrepo.Repository
	CompanyIndicators     *companyindicatorsrepo.Repository
	ServiceConfig         *serviceconfigrepo.Repository
	SuspiciousContracts   *suspiciouscontractsrepo.Repository
} {
	return struct {
		Admin                 *adminrepo.Repository
		AnomalousPrices       *anomalouspricesrepo.Repository
		Pair                  *pairrepo.Repository
		ProblematicContract   *problematicrepo.Repository
		ContractFragmentation *contractfragmentationrepo.Repository
		ContractDiff          *contractdiffrepo.Repository
		CustomerSupplier      *customersupplierrepo.Repository
		Auth                  *authrepo.Repository
		Contract              *contractrepo.Repository
		UnloadExcel           *unloadexcelrepo.Repository
		Dumping               *dumpingrepo.Repository
		MinimalDumping        *minimaldumpingrepo.Repository
		FrequentCobidders     *frequentcobiddersrepo.Repository
		Home                  *homerepo.Repository
		Telegram              telegramrepo.Repository
		CompanyIndicators     *companyindicatorsrepo.Repository
		ServiceConfig         *serviceconfigrepo.Repository
		SuspiciousContracts   *suspiciouscontractsrepo.Repository
	}{
		Admin:                 adminrepo.NewRepository(pool),
		AnomalousPrices:       anomalouspricesrepo.NewRepository(pool),
		Pair:                  pairrepo.NewCustomerSupplierPairRepository(pool),
		ProblematicContract:   problematicrepo.NewProblematicContractRepository(pool),
		ContractFragmentation: contractfragmentationrepo.NewRepository(pool),
		ContractDiff:          contractdiffrepo.NewContractDiffRepository(pool),
		CustomerSupplier:      customersupplierrepo.NewCustomerSupplierRepository(pool),
		Auth:                  authrepo.NewAuthRepository(pool),
		Contract:              contractrepo.NewContractRepository(pool),
		UnloadExcel:           unloadexcelrepo.NewUnloadExcelRepository(pool),
		Dumping:               dumpingrepo.NewDumpingContractsRepository(pool),
		MinimalDumping:        minimaldumpingrepo.NewRepository(pool),
		FrequentCobidders:     frequentcobiddersrepo.NewRepository(pool),
		Home:                  homerepo.NewRepository(pool),
		Telegram:              telegramrepo.New(pool),
		CompanyIndicators:     companyindicatorsrepo.NewCompanyIndicatorsRepository(pool),
		ServiceConfig:         serviceconfigrepo.NewRepository(pool),
		SuspiciousContracts:   suspiciouscontractsrepo.NewRepository(pool),
	}
}

func setupServices(ctx context.Context, cfg config.Config, pool *database.Pool, repos struct {
	Admin                 *adminrepo.Repository
	AnomalousPrices       *anomalouspricesrepo.Repository
	Pair                  *pairrepo.Repository
	ProblematicContract   *problematicrepo.Repository
	ContractFragmentation *contractfragmentationrepo.Repository
	ContractDiff          *contractdiffrepo.Repository
	CustomerSupplier      *customersupplierrepo.Repository
	Auth                  *authrepo.Repository
	Contract              *contractrepo.Repository
	UnloadExcel           *unloadexcelrepo.Repository
	Dumping               *dumpingrepo.Repository
	MinimalDumping        *minimaldumpingrepo.Repository
	FrequentCobidders     *frequentcobiddersrepo.Repository
	Home                  *homerepo.Repository
	Telegram              telegramrepo.Repository
	CompanyIndicators     *companyindicatorsrepo.Repository
	ServiceConfig         *serviceconfigrepo.Repository
	SuspiciousContracts   *suspiciouscontractsrepo.Repository
}, s3 *adapter.Adapter, kvStore *postgreskv.Client,
) *Services {
	chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
	if err != nil {
		// Handle error - for now, just log and use 0
		logger.Warnf(ctx, "Error parsing telegram chat ID, using 0: %v", err)
		chatID = 0
	}
	telegramAdapter := tgAdapter.New(cfg.Telegram.Token, chatID)
	topicIDs := parseTelegramTopicIDs(ctx, cfg.Telegram.Topics)
	telegramSvc := telegram.New(telegramAdapter, repos.Telegram, kvStore, topicIDs)
	telegramAppSvc := telegramimpl.New(telegramSvc)

	// Create token blacklist service
	tokenBlacklistSvc := token_blacklist.NewService(pool)

	// Create cache service
	cacheSvc := cache.New(kvStore)

	contractDiffSvc := contract_diff.NewContractDiffService(
		repos.ContractDiff,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)
	contractFragmentationSvc := contract_fragmentation.NewContractFragmentationService(
		repos.ContractFragmentation,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)
	pairSvc := pair.NewCustomerSupplierPairService(
		repos.Pair,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)
	problematicSvc := problematic.NewProblematicContractService(
		repos.ProblematicContract,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)
	authSvc := auth.NewAuthService(repos.Auth, cfg.AuthSecretKey, tokenBlacklistSvc)
	contractSvc := contract.NewContractService(repos.Contract, repos.ServiceConfig)
	dumpingSvc := dumping.NewDumpingContractsService(
		repos.Dumping,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)
	minimalDumpingSvc := minimaldumping.NewMinimalDumpingContractsService(
		repos.MinimalDumping,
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
		repos.FrequentCobidders,
		repos.CustomerSupplier,
		repos.ServiceConfig,
		telegramSvc,
		cacheSvc,
	)

	anomalousPricesSvc := anomalousprices.NewService(
		repos.AnomalousPrices,
		repos.ServiceConfig,
		repos.CustomerSupplier,
		telegramSvc,
		cacheSvc,
	)

	suspiciousContractsSvc := suspiciouscontracts.NewService(
		repos.SuspiciousContracts,
		cfg.SuspiciousContracts,
	)

	telemetryManager := cron.NewJobTelemetryManager(pool.Unwrap())
	adminRefreshRunner := adminsvc.NewDefaultRefreshRunner(
		repos.Admin,
		telemetryManager,
		[]adminsvc.RefreshJobConfig{
			{
				Target:    adminsvc.RefreshTargetContractSumIncrease,
				JobName:   "process_contract_diff",
				Timeout:   config.MaxCronJobTimeout,
				Processor: contractDiffSvc.ProcessContractDiffs,
			},
			{
				Target:    adminsvc.RefreshTargetContractFragmentation,
				JobName:   "process_contract_fragmentation",
				Timeout:   config.MaxCronJobTimeout,
				Processor: contractFragmentationSvc.ProcessContractFragmentations,
			},
			{
				Target:    adminsvc.RefreshTargetPartnershipIntensity,
				JobName:   "process_pairs",
				Timeout:   config.MaxCronJobTimeout,
				Processor: pairSvc.ProcessContractsForPairs,
			},
			{
				Target:    adminsvc.RefreshTargetAcceleratedPayments,
				JobName:   "process_problematic_contracts",
				Timeout:   config.MaxCronJobTimeout,
				Processor: problematicSvc.ProcessProblematicContracts,
			},
			{
				Target:    adminsvc.RefreshTargetSuperDumping,
				JobName:   "process_dumping_contracts",
				Timeout:   config.MaxCronJobTimeout,
				Processor: dumpingSvc.ProcessDumpingContracts,
			},
			{
				Target:    adminsvc.RefreshTargetMinimalDumping,
				JobName:   "process_minimal_dumping_contracts",
				Timeout:   config.MaxCronJobTimeout,
				Processor: minimalDumpingSvc.ProcessMinimalDumpingContracts,
			},
			{
				Target:    adminsvc.RefreshTargetJointBidders,
				JobName:   "process_frequent_cobidders",
				Timeout:   config.MaxCronJobTimeout,
				Processor: frequentCobiddersSvc.ProcessFrequentCobidders,
			},
			{
				Target:    adminsvc.RefreshTargetAnomalousPrices,
				JobName:   "process_anomalous_prices",
				Timeout:   config.MaxCronJobTimeout,
				Processor: anomalousPricesSvc.ProcessAnomalousPrices,
			},
			{
				Target:  adminsvc.RefreshTargetVisualization,
				JobName: "process_analytics",
				Timeout: ManualRefreshAnalyticsTimeout,
				Processor: func(refreshCtx context.Context) error {
					process_analytics.RunProcessAnalyticsCron(refreshCtx, &cfg, pool)
					return nil
				},
			},
			{
				Target:  adminsvc.RefreshTargetSuspiciousContracts,
				JobName: "process_suspicious_contracts",
				Timeout: config.MaxCronJobTimeout,
				Processor: func(refreshCtx context.Context) error {
					return process_suspicious_contracts.RunProcessSuspiciousContractsCronE(
						refreshCtx,
						&cfg,
						pool,
					)
				},
			},
		},
	)

	adminSvc := adminsvc.NewService(repos.Admin, s3).WithRefreshRunner(adminRefreshRunner)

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
		Visualization: visualizationimpl.NewVisualizationServiceServer(services.Home),
	}
}
