package api

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	docxadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/docx"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	tgAdapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	problematicimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/accelerated_payments"
	activetendersimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/active_tenders"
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
	argusbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/argus"
	jobsbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/jobs"
	bootstrappostgres "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/postgres"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	acceleratedpaymentsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/accelerated_payments"
	activetendersrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/active_tenders"
	adminrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/admin"
	anomalouspricesrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/anomalous_prices"
	authrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/auth"
	companyindicatorsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/company_indicators"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	contractfragmentationrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_fragmentation"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	customersupplierrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/customer_supplier"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
	jointbiddersrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/joint_bidders"
	minimaldumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/minimal_dumping"
	partnershipintensityrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/partnership_intensity"
	riskindicatorsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/risk_indicators"
	rnurepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/rnu"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	superdumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/super_dumping"
	suspiciouscontractsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/suspicious_contracts"
	telegramrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/telegram"
	unloadexcelrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/unload_excel"
	problematic "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	activetenders "github.com/QaraLabs/adalqarau/src/backend/internal/service/active_tenders"
	adminsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	contract_fragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	customersuppliersvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/customer_supplier"
	duplicateplancosts "github.com/QaraLabs/adalqarau/src/backend/internal/service/duplicate_plan_costs"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	frequentcobidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	minimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	pair "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	riskindicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
	roadmapsignals "github.com/QaraLabs/adalqarau/src/backend/internal/service/roadmap_signals"
	seasonalyearendspike "github.com/QaraLabs/adalqarau/src/backend/internal/service/seasonal_year_end_spike"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	dumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	unitquantityanomalies "github.com/QaraLabs/adalqarau/src/backend/internal/service/unit_quantity_anomalies"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/health"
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
	// DatabaseReadinessTimeout bounds startup schema-readiness checks.
	DatabaseReadinessTimeout = 10 * time.Second
)

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type Queries interface {
	SetAllIndicatorsSnapshotStatementTimeout(context.Context, string) error

	health.BackgroundWorkerQueries
	postgreskv.Queries
	homerepo.Queries
	suspiciouscontractsrepo.Queries
	unloadexcelrepo.Queries
	acceleratedpaymentsrepo.Queries
	activetendersrepo.Queries
	adminrepo.Queries
	anomalouspricesrepo.Queries
	authrepo.Queries
	companyindicatorsrepo.Queries
	contractrepo.Queries
	contractfragmentationrepo.Queries
	contractdiffrepo.Queries
	customersupplierrepo.Queries
	jointbiddersrepo.Queries
	minimaldumpingrepo.Queries
	partnershipintensityrepo.Queries
	riskindicatorsrepo.Queries
	rnurepo.Queries
	serviceconfigrepo.Queries
	superdumpingrepo.Queries
	telegramrepo.Queries
	IsUnloadCreationNotificationQueueIndexReady(context.Context) (bool, error)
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
	QueriesForTx    func(pgx.Tx) Queries
	HealthChecker   *health.Checker
	HealthHandler   *health.Handler
}

type Services struct {
	ActiveTenders         *activetenders.Service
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
	ActiveTenders              *activetendersimpl.Implementation
	Admin                      *adminimpl.Implementation
	AnomalousPrices            *anomalouspricesimpl.Implementation
	ContractFragmentation      *contractfragmentationimpl.Implementation
	ContractDiff               *contractdiffimpl.Implementation
	Pair                       *pairimpl.Implementation
	Problematic                *problematicimpl.Implementation
	Auth                       *authimpl.Implementation
	UnloadExcel                *unloadexcelimpl.Implementation
	Dumping                    *dumpingimpl.Implementation
	MinimalDumping             *minimaldumpingimpl.Implementation
	FrequentCobidders          *frequentcobiddersimpl.Implementation
	Home                       *homeimpl.Implementation
	SuspiciousContracts        *suspiciouscontractsimpl.Implementation
	Telegram                   *telegramimpl.Service
	CompanyIndicators          *companyindicatorsimpl.Implementation
	Visualization              *visualizationimpl.Implementation
	SeasonalYearEndSpike       *riskindicatorsimpl.SeasonalYearEndSpikeImplementation
	DuplicatePlanCosts         *riskindicatorsimpl.DuplicatePlanCostsImplementation
	UnitQuantityAnomalies      *riskindicatorsimpl.UnitQuantityAnomaliesImplementation
	DirectAwardConcentration   *riskindicatorsimpl.DirectAwardConcentrationImplementation
	RepeatedNeed               *riskindicatorsimpl.RepeatedNeedImplementation
	MultiSupplierFragmentation *riskindicatorsimpl.MultiSupplierFragmentationImplementation
	PaymentWithoutAct          *riskindicatorsimpl.PaymentWithoutActImplementation
	SharedSupplierContacts     *riskindicatorsimpl.SharedSupplierContactsImplementation
	AnomalousPrepayment        *riskindicatorsimpl.AnomalousPrepaymentImplementation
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
	pool, err := bootstrappostgres.Open(ctx, &cfg, bootstrappostgres.Profile{
		EnvironmentPrefix: "API",
		MaxConns:          8,
		MaxConnLifetime:   MaxConnectionLifetime,
		MaxConnIdleTime:   MaxConnectionIdleTime,
		ConnectTimeout:    DatabaseConnectTimeout,
		HealthCheckPeriod: time.Minute,
		Ping:              true,
		PingTimeout:       DatabasePingTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("internal.SetupDatabase: %w", err)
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
	telegramValues, err := telegramconfig.Parse(cfg.Telegram)
	if err != nil {
		return nil, fmt.Errorf("%s: telegram configuration: %w", op, err)
	}

	err = ensureDatabaseReadiness(
		ctx,
		queries,
		cfg.SuspiciousContracts,
		DatabaseReadinessTimeout,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Create shutdown manager early
	shutdownManager := NewGracefulShutdownManager()

	// Register database cleanup
	SetupDatabaseShutdown(shutdownManager, pool)

	storageClient, err := adapter.NewClient(ctx, &cfg.ObjectStorage)
	if err != nil {
		return nil, fmt.Errorf("%s: create object storage client: %w", op, err)
	}
	s3 := adapter.NewAdapter(storageClient, cfg.ObjectStorage.PublicUrl, cfg.ObjectStorage.Bucket)
	kvStore := postgreskv.NewClient(queries)

	repos := setupRepositories(pool, queries, queriesForTx)
	services, err := setupServices(
		ctx,
		cfg,
		pool,
		pool,
		queries,
		queriesForTx,
		repos,
		s3,
		kvStore,
		telegramValues,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: setup services: %w", op, err)
	}
	servers := setupServiceServers(services)

	// Setup health checker and handler
	healthChecker := health.NewCheckerWithQueries(pool, queries, s3)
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
		QueriesForTx:    queriesForTx,
		HealthChecker:   healthChecker,
		HealthHandler:   healthHandler,
	}, nil
}

func ensureDatabaseReadiness(
	ctx context.Context,
	queries Queries,
	suspiciousConfig config.ConfigSuspiciousContracts,
	timeout time.Duration,
) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if err := ensureUnloadCreationNotificationQueueReady(ctx, queries); err != nil {
		return err
	}
	if err := ensureCompanyRiskViewsReady(ctx, queries); err != nil {
		return err
	}
	return ensureSuspiciousIndicatorWeightsReady(ctx, queries, suspiciousConfig)
}

func ensureUnloadCreationNotificationQueueReady(ctx context.Context, queries Queries) error {
	ready, err := queries.IsUnloadCreationNotificationQueueIndexReady(ctx)
	if err != nil {
		return fmt.Errorf("check unload creation-notification queue index: %w", err)
	}
	if !ready {
		return fmt.Errorf(
			"unload creation-notification queue requires its exact ready, valid partial index; run the bounded migrator before starting the API",
		)
	}
	return nil
}

func ensureCompanyRiskViewsReady(ctx context.Context, queries Queries) error {
	const (
		schemaName     = "public"
		riskView       = "mv_company_risk"
		trendView      = "mv_company_risk_trend"
		riskViewIndex  = "idx_mv_company_risk_bin"
		trendViewIndex = "idx_mv_company_risk_trend_company_period"
	)

	want := []string{riskView, trendView}
	indexes := []string{riskViewIndex, trendViewIndex}
	rows, err := queries.ListCompanyRiskMaterializedViewStatus(
		ctx,
		db.ListCompanyRiskMaterializedViewStatusParams{
			SchemaName: schemaName,
			ViewNames:  want,
			IndexNames: indexes,
		},
	)
	if err != nil {
		return fmt.Errorf("check company risk materialized views: %w", err)
	}
	ready := make(map[string]db.ListCompanyRiskMaterializedViewStatusRow, len(rows))
	for _, row := range rows {
		ready[row.Matviewname] = row
	}
	for idx, viewName := range want {
		row, ok := ready[viewName]
		if !ok || !row.IsMaterializedView {
			return fmt.Errorf(
				"company risk object %q is missing or is not a materialized view; run the bounded migrator before starting the API",
				viewName,
			)
		}
		if !row.Ispopulated {
			return fmt.Errorf(
				"company risk materialized view %q is missing or unpopulated; run the bounded migrator before starting the API",
				viewName,
			)
		}
		if !row.HasExactReadyUniqueIndex || row.Indexname != indexes[idx] {
			return fmt.Errorf(
				"company risk materialized view %q requires exact public btree ready, valid, non-partial unique index %q with no expressions or included columns; run the bounded migrator before starting the API",
				viewName,
				indexes[idx],
			)
		}
	}
	return nil
}

func ensureSuspiciousIndicatorWeightsReady(
	ctx context.Context,
	queries Queries,
	cfg config.ConfigSuspiciousContracts,
) error {
	rows, err := queries.ListSuspiciousIndicatorWeights(ctx)
	if err != nil {
		return fmt.Errorf("check suspicious indicator weights: %w", err)
	}

	defaults := suspiciousIndicatorWeightDefaults(cfg)
	required := make(map[string]struct{}, len(defaults))
	for indicatorID := range defaults {
		required[indicatorID] = struct{}{}
	}

	for _, row := range rows {
		if _, ok := required[row.IndicatorID]; !ok {
			continue
		}
		if !row.UpdatedAt.Valid || row.UpdatedAt.Time.IsZero() {
			return fmt.Errorf("suspicious indicator weight %q has no valid update timestamp", row.IndicatorID)
		}
		delete(required, row.IndicatorID)
	}
	if len(required) > 0 {
		missing := make([]string, 0, len(required))
		for indicatorID := range required {
			missing = append(missing, indicatorID)
		}
		slices.Sort(missing)
		return fmt.Errorf(
			"required suspicious indicator weights are missing: %s; run the bounded migrator before starting the API",
			strings.Join(missing, ", "),
		)
	}

	return nil
}

func suspiciousIndicatorWeightDefaults(cfg config.ConfigSuspiciousContracts) map[string]int {
	return map[string]int{
		"fragmentation_risk":         cfg.Score.Weights.FragmentationRisk,
		"dumping_early_sum_increase": cfg.Score.Weights.DumpingEarlySumIncrease,
		"link_concentration":         cfg.Score.Weights.LinkConcentration,
		"low_competition":            cfg.Score.Weights.LowCompetition,
		"price_deviation":            cfg.Score.Weights.PriceDeviation,
	}
}

type repositories struct {
	CustomerSupplier    *customersuppliersvc.Service
	UnloadExcel         *unloadexcelrepo.Repository
	Home                *homerepo.Repository
	CompanyIndicators   *companyindicatorsrepo.Repository
	RNU                 *rnurepo.Repository
	ServiceConfig       *serviceconfigsvc.Service
	SuspiciousContracts *suspiciouscontractsrepo.Repository
}

func setupRepositories(
	txSource TxSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
) repositories {
	return repositories{
		CustomerSupplier: customersuppliersvc.NewService(customersupplierrepo.NewRepository(queries)),
		UnloadExcel: unloadexcelrepo.NewUnloadExcelRepository(
			txSource,
			queries,
			func(tx pgx.Tx) unloadexcelrepo.Queries { return queriesForTx(tx) },
		),
		Home:              homerepo.NewRepository(queries),
		CompanyIndicators: companyindicatorsrepo.NewCompanyIndicatorsRepository(queries),
		RNU:               rnurepo.NewRepository(txSource, queries, func(tx pgx.Tx) rnurepo.Queries { return queriesForTx(tx) }),
		ServiceConfig:     serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries)),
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
	pool *pgxpool.Pool,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
	repos repositories,
	s3 *adapter.Adapter,
	kvStore *postgreskv.Client,
	telegramValues telegramconfig.Values,
) (*Services, error) {
	telegramAdapter := tgAdapter.New(cfg.Telegram.Token, telegramValues.ChatID)
	telegramSvc := telegram.New(
		telegramAdapter,
		telegramrepo.NewRepository(queries),
		kvStore,
		telegramValues.TopicIDs,
	)
	telegramAppSvc := telegramimpl.New(telegramSvc)

	// Create cache service
	cacheSvc := cache.New(kvStore)

	argusClient, err := argusbootstrap.Connect(&cfg)
	if err != nil {
		return nil, err
	}
	contractDiffSvc := contract_diff.NewContractDiffService(
		argusbootstrap.ContractSumIncreaseRepository(&cfg, argusClient, contractdiffrepo.NewRepository(queries)),
		repos.CustomerSupplier,
		repos.ServiceConfig,

		cacheSvc)

	contractFragmentationSvc := contract_fragmentation.NewContractFragmentationService(
		argusbootstrap.ContractFragmentationRepository(&cfg, argusClient, contractfragmentationrepo.NewRepository(queries)),
		repos.CustomerSupplier,
		repos.ServiceConfig,

		cacheSvc)

	pairSvc := pair.NewCustomerSupplierPairService(
		argusbootstrap.PartnershipIntensityRepository(&cfg, argusClient, partnershipintensityrepo.NewRepository(queries)),
		repos.CustomerSupplier,
		repos.ServiceConfig,

		cacheSvc)

	problematicSvc := problematic.NewProblematicContractService(
		argusbootstrap.AcceleratedPaymentsRepository(&cfg, argusClient, acceleratedpaymentsrepo.NewRepository(queries)),
		repos.CustomerSupplier,
		repos.ServiceConfig,

		cacheSvc)

	authRepository := authrepo.NewRepository(queries)
	authSvc, err := auth.NewAuthService(auth.Dependencies{
		Repository: authRepository, GoogleUsers: authRepository, AdminEmail: cfg.AdminEmail,
	})
	if err != nil {
		return nil, fmt.Errorf("setup auth service: %w", err)
	}
	contractSvc := contract.NewContractService(
		contractrepo.NewRepository(
			queries,
			txSource,
			func(tx pgx.Tx) contractrepo.Queries { return queriesForTx(tx) },
		),
		repos.ServiceConfig,
	)
	dumpingSvc := dumping.NewDumpingContractsService(
		argusbootstrap.SuperDumpingRepository(&cfg, argusClient, superdumpingrepo.NewRepository(queries)),
		repos.CustomerSupplier,
		repos.ServiceConfig,

		cacheSvc)

	minimalDumpingSvc := minimaldumping.NewMinimalDumpingContractsService(
		argusbootstrap.MinimalDumpingRepository(&cfg, argusClient, minimaldumpingrepo.NewRepository(queries)),
		repos.CustomerSupplier,
		repos.ServiceConfig,

		cacheSvc)

	companyIndicatorsSvc, err := companyindicators.NewCompanyIndicatorsService(
		companyindicators.ServiceDependencies{
			Repository:                 argusbootstrap.CompanyIndicatorsRepository(&cfg, argusClient, repos.CompanyIndicators),
			CustomerSupplierRepository: repos.CustomerSupplier,
			ReportStorage:              s3, ReportCacheRepository: repos.CompanyIndicators,
			ReportRenderer: docxadapter.NewCompanyReportRenderer(), ReportNotifier: telegramAppSvc,
			RNURepository: repos.RNU,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("company indicators service: %w", err)
	}

	frequentCobiddersSvc := frequentcobidders.NewService(
		argusbootstrap.JointBiddersRepository(&cfg, argusClient, jointbiddersrepo.NewRepository(queries)),
		repos.CustomerSupplier,
		repos.ServiceConfig,

		cacheSvc)

	anomalousPricesSvc := anomalousprices.NewService(
		argusbootstrap.AnomalousPricesRepository(&cfg, argusClient, anomalouspricesrepo.NewRepository(
			queries,
			txSource,
			func(tx pgx.Tx) anomalouspricesrepo.Queries { return queriesForTx(tx) },
		)),
		repos.ServiceConfig,
		repos.CustomerSupplier,

		cacheSvc)
	suspiciousContractsSvc := suspiciouscontracts.NewService(
		argusbootstrap.SuspiciousContractsRepository(&cfg, argusClient, repos.SuspiciousContracts),
		cfg.SuspiciousContracts,
	)
	homeService := homesvc.NewService(argusbootstrap.HomeRepository(&cfg, argusClient, repos.Home), cacheSvc)
	riskIndicatorsRepository := argusbootstrap.RiskIndicatorsRepositoryFor(
		&cfg, argusClient, riskindicatorsrepo.NewRepository(queries),
	)
	riskIndicatorsSvc := riskindicators.NewService(
		riskIndicatorsRepository,
		seasonalyearendspike.NewService(riskIndicatorsRepository, repos.ServiceConfig),
		duplicateplancosts.NewService(riskIndicatorsRepository, repos.ServiceConfig),
		unitquantityanomalies.NewService(riskIndicatorsRepository, repos.ServiceConfig),
		roadmapsignals.NewService(riskIndicatorsRepository, repos.ServiceConfig),
		riskindicators.WithIndicatorCacheInvalidator(cacheSvc),
		riskindicators.WithHomeSummaryInvalidator(homeService),
	)
	activeTendersSvc := activetenders.NewService(
		activetendersrepo.NewRepository(
			pool,
			queries,
			func(tx pgx.Tx) activetendersrepo.Queries { return queriesForTx(tx) },
		),
		repos.ServiceConfig,
	)

	adminSvc, err := adminsvc.NewService(adminsvc.Dependencies{
		Repository: adminrepo.NewRepository(queries), ReportStorage: s3,
	})
	if err != nil {
		return nil, fmt.Errorf("setup admin service: %w", err)
	}

	unloadQueue, err := jobsbootstrap.NewWaker(pool)
	if err != nil {
		return nil, fmt.Errorf("setup unload queue: %w", err)
	}
	unloadExcelSvc, err := unload_excel.NewService(unload_excel.ServiceDependencies{
		Repository: repos.UnloadExcel,
		Storage:    s3,
		Queue:      unloadQueue,
	})
	if err != nil {
		return nil, fmt.Errorf("setup unload excel service: %w", err)
	}

	return &Services{
		ActiveTenders:         activeTendersSvc,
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
	}, nil
}

func setupServiceServers(services *Services) *Servers {
	return &Servers{
		ActiveTenders: activetendersimpl.New(services.ActiveTenders),
		Admin:         adminimpl.NewAdminServiceServer(services.Admin),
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
		Home: homeimpl.NewHomeServiceServer(services.Home, services.RiskIndicators),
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
		SeasonalYearEndSpike:       riskindicatorsimpl.NewSeasonalYearEndSpikeServiceServer(services.RiskIndicators),
		DuplicatePlanCosts:         riskindicatorsimpl.NewDuplicatePlanCostsServiceServer(services.RiskIndicators),
		UnitQuantityAnomalies:      riskindicatorsimpl.NewUnitQuantityAnomaliesServiceServer(services.RiskIndicators),
		DirectAwardConcentration:   riskindicatorsimpl.NewDirectAwardConcentrationServiceServer(services.RiskIndicators),
		RepeatedNeed:               riskindicatorsimpl.NewRepeatedNeedServiceServer(services.RiskIndicators),
		MultiSupplierFragmentation: riskindicatorsimpl.NewMultiSupplierFragmentationServiceServer(services.RiskIndicators),
		PaymentWithoutAct:          riskindicatorsimpl.NewPaymentWithoutActServiceServer(services.RiskIndicators),
		SharedSupplierContacts:     riskindicatorsimpl.NewSharedSupplierContactsServiceServer(services.RiskIndicators),
		AnomalousPrepayment:        riskindicatorsimpl.NewAnomalousPrepaymentServiceServer(services.RiskIndicators),
	}
}
