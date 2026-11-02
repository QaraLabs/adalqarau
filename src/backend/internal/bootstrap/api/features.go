package api

import (
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	analyticsadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/analytics"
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
	analyticsbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analytics"
	jobsbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/jobs"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/active_tenders/v1/active_tendersv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1/adminv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1/authv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1/company_indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1/homev1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1/suspicious_contractsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/telegram/v1/telegramv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1/unload_excelv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1/visualizationv1connect"
	adminrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/admin"
	authrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/auth"
	companyindicatorsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/company_indicators"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
	riskindicatorsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/risk_indicators"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	telegramrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/telegram"
	unloadexcelrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/unload_excel"
	activetenders "github.com/QaraLabs/adalqarau/src/backend/internal/service/active_tenders"
	adminsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
	customersuppliersvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/customer_supplier"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
	riskindicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// mountRPC builds a Connect service handler. Mounting waits for the interceptor
// chain, which needs the auth and Telegram services wired first.
type mountRPC func(...connect.HandlerOption) (string, http.Handler)

// rpcMount binds a generated handler constructor to its server. It is curried
// so the server type comes from the constructor: an implementation converts to
// the generated interface, which inference alone would reject.
func rpcMount[Server any](
	newHandler func(Server, ...connect.HandlerOption) (string, http.Handler),
) func(Server) mountRPC {
	return func(server Server) mountRPC {
		return func(opts ...connect.HandlerOption) (string, http.Handler) {
			return newHandler(server, opts...)
		}
	}
}

// vanguardServiceRegistration names a Connect service statically, so the
// latency inventory can be validated without wiring anything.
type vanguardServiceRegistration struct {
	name string
	wire func(*wiring) (mountRPC, error)
}

// _vanguardServiceRegistrations fixes the order of transcoding, gRPC health and
// reflection registration.
var _vanguardServiceRegistrations = []vanguardServiceRegistration{
	{active_tendersv1connect.ActiveTendersServiceName, activeTendersRPC},
	{authv1connect.AuthServiceName, authRPC},
	{adminv1connect.AdminServiceName, adminRPC},
	{indicatorsv1connect.AnomalousPricesServiceName, anomalousPricesRPC},
	{indicatorsv1connect.AcceleratedPaymentsServiceName, acceleratedPaymentsRPC},
	{indicatorsv1connect.ContractFragmentationServiceName, contractFragmentationRPC},
	{indicatorsv1connect.ContractSumIncreaseServiceName, contractSumIncreaseRPC},
	{indicatorsv1connect.PartnershipIntensityServiceName, partnershipIntensityRPC},
	{indicatorsv1connect.SuperDumpingServiceName, superDumpingRPC},
	{indicatorsv1connect.MinimalDumpingServiceName, minimalDumpingRPC},
	{indicatorsv1connect.JointBiddersServiceName, jointBiddersRPC},
	{suspicious_contractsv1connect.SuspiciousContractsServiceName, suspiciousContractsRPC},
	{telegramv1connect.TelegramServiceName, telegramRPC},
	{company_indicatorsv1connect.CompanyIndicatorsServiceName, companyIndicatorsRPC},
	{visualizationv1connect.VisualizationServiceName, visualizationRPC},
	{homev1connect.HomeServiceName, homeRPC},
	{unload_excelv1connect.UnloadExcelServiceName, unloadExcelRPC},
	{indicatorsv1connect.SeasonalYearEndSpikeServiceName, seasonalYearEndSpikeRPC},
	{indicatorsv1connect.DuplicatePlanCostsServiceName, duplicatePlanCostsRPC},
	{indicatorsv1connect.UnitQuantityAnomaliesServiceName, unitQuantityAnomaliesRPC},
	{indicatorsv1connect.DirectAwardConcentrationServiceName, directAwardConcentrationRPC},
	{indicatorsv1connect.RepeatedNeedServiceName, repeatedNeedRPC},
	{indicatorsv1connect.MultiSupplierFragmentationServiceName, multiSupplierFragmentationRPC},
	{indicatorsv1connect.PaymentWithoutActServiceName, paymentWithoutActRPC},
	{indicatorsv1connect.SharedSupplierContactsServiceName, sharedSupplierContactsRPC},
	{indicatorsv1connect.AnomalousPrepaymentServiceName, anomalousPrepaymentRPC},
}

func wireRPCServices(w *wiring) ([]mountRPC, error) {
	mounts := make([]mountRPC, 0, len(_vanguardServiceRegistrations))
	for _, registration := range _vanguardServiceRegistrations {
		mount, err := registration.wire(w)
		if err != nil {
			return nil, err
		}
		mounts = append(mounts, mount)
	}
	return mounts, nil
}

// wiring holds what the feature functions are built from.
type wiring struct {
	logger           *slog.Logger
	cfg              *config.Config
	pool             *pgxpool.Pool
	queries          *db.Queries
	storage          *adapter.Adapter
	cache            *cache.Cache
	analytics        *analyticsadapter.Client
	customerSupplier *customersuppliersvc.Service
	auth             *auth.Service
	telegram         *telegram.Service
	telegramApp      *telegramimpl.Service
	home             *homesvc.Service
	riskIndicators   *riskindicators.Service
}

// homeNames names regions from reference data and companies from the facts.
type homeNames struct {
	*homerepo.Repository
	*analyticsadapter.FactReads
}

func newWiring(
	logger *slog.Logger,
	cfg *config.Config,
	pool *pgxpool.Pool,
	queries *db.Queries,
	storage *adapter.Adapter,
	kvStore *postgreskv.Client,
	telegramValues telegramconfig.Values,
) (*wiring, error) {
	telegramSvc := telegram.New(
		logger,
		tgAdapter.New(logger, cfg.Telegram.Token, telegramValues.ChatID),
		telegramrepo.NewRepository(queries),
		kvStore,
		telegramValues.TopicIDs,
	)
	cacheSvc := cache.New(logger, kvStore)

	analyticsClient, err := analyticsbootstrap.Connect(cfg)
	if err != nil {
		return nil, err
	}

	authRepository := authrepo.NewRepository(queries)
	authSvc, err := auth.NewAuthService(auth.Dependencies{
		Repository: authRepository, GoogleUsers: authRepository, AdminEmail: cfg.AdminEmail,
	})
	if err != nil {
		return nil, fmt.Errorf("setup auth service: %w", err)
	}

	return &wiring{
		logger:           logger,
		cfg:              cfg,
		pool:             pool,
		queries:          queries,
		storage:          storage,
		cache:            cacheSvc,
		analytics:        analyticsClient,
		customerSupplier: customersuppliersvc.NewService(analyticsClient.FactReads()),
		auth:             authSvc,
		telegram:         telegramSvc,
		telegramApp:      telegramimpl.New(logger, telegramSvc),
		home: homesvc.NewService(
			analyticsClient.HomeReads(),
			homeNames{homerepo.NewRepository(queries), analyticsClient.FactReads()},
			cacheSvc,
		),
		riskIndicators: riskindicators.NewService(
			riskindicatorsrepo.NewRepository(queries),
			analyticsClient.RiskIndicatorReads(),
		),
	}, nil
}

func activeTendersRPC(w *wiring) (mountRPC, error) {
	service := activetenders.NewService(
		w.analytics.RegisterReads(),
		serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(w.queries)),
		w.queries,
	)
	return rpcMount(active_tendersv1connect.NewActiveTendersServiceHandler)(activetendersimpl.New(service)), nil
}

func authRPC(w *wiring) (mountRPC, error) {
	return rpcMount(authv1connect.NewAuthServiceHandler)(authimpl.NewAuthServiceServer(w.auth)), nil
}

func adminRPC(w *wiring) (mountRPC, error) {
	service, err := adminsvc.NewService(adminsvc.Dependencies{
		Logger: w.logger, Repository: adminrepo.NewRepository(w.queries), ReportStorage: w.storage,
	})
	if err != nil {
		return nil, fmt.Errorf("setup admin service: %w", err)
	}
	return rpcMount(adminv1connect.NewAdminServiceHandler)(adminimpl.NewAdminServiceServer(service)), nil
}

func anomalousPricesRPC(w *wiring) (mountRPC, error) {
	service := anomalousprices.NewService(w.analytics.AnomalousPricesReads(), w.customerSupplier, w.cache)
	return rpcMount(indicatorsv1connect.NewAnomalousPricesServiceHandler)(anomalouspricesimpl.NewAnomalousPricesServiceServer(w.logger, service)), nil
}

func acceleratedPaymentsRPC(w *wiring) (mountRPC, error) {
	service := indicator.NewAcceleratedPayments(w.analytics.AcceleratedPaymentsReads(), w.customerSupplier, w.cache)
	return rpcMount(indicatorsv1connect.NewAcceleratedPaymentsServiceHandler)(problematicimpl.NewProblematicContractServiceServer(w.logger, service)), nil
}

func contractFragmentationRPC(w *wiring) (mountRPC, error) {
	service := indicator.NewContractFragmentation(w.analytics.ContractFragmentationReads(), w.customerSupplier)
	return rpcMount(indicatorsv1connect.NewContractFragmentationServiceHandler)(contractfragmentationimpl.NewContractFragmentationServiceServer(w.logger, service)), nil
}

func contractSumIncreaseRPC(w *wiring) (mountRPC, error) {
	service := indicator.NewContractSumIncrease(w.analytics.ContractSumIncreaseReads(), w.customerSupplier, w.cache)
	return rpcMount(indicatorsv1connect.NewContractSumIncreaseServiceHandler)(contractdiffimpl.NewContractDiffServiceServer(w.logger, service)), nil
}

func partnershipIntensityRPC(w *wiring) (mountRPC, error) {
	service := indicator.NewPartnershipIntensity(w.analytics.PartnershipIntensityReads(), w.customerSupplier, w.cache)
	return rpcMount(indicatorsv1connect.NewPartnershipIntensityServiceHandler)(pairimpl.NewCustomerSupplierPairServiceServer(w.logger, service)), nil
}

func superDumpingRPC(w *wiring) (mountRPC, error) {
	service := indicator.NewSuperDumping(w.analytics.SuperDumpingReads(), w.customerSupplier, w.cache)
	return rpcMount(indicatorsv1connect.NewSuperDumpingServiceHandler)(dumpingimpl.NewDumpingContractServiceServer(w.logger, service)), nil
}

func minimalDumpingRPC(w *wiring) (mountRPC, error) {
	service := indicator.NewMinimalDumping(w.analytics.MinimalDumpingReads(), w.customerSupplier, w.cache)
	return rpcMount(indicatorsv1connect.NewMinimalDumpingServiceHandler)(minimaldumpingimpl.NewMinimalDumpingContractServiceServer(w.logger, service)), nil
}

func jointBiddersRPC(w *wiring) (mountRPC, error) {
	service := indicator.NewJointBidders(
		w.analytics.JointBiddersReads(),
		w.analytics.FactReads(),
		w.customerSupplier,
		w.cache,
	)
	return rpcMount(indicatorsv1connect.NewJointBiddersServiceHandler)(frequentcobiddersimpl.NewFrequentCobiddersServiceServer(w.logger, service)), nil
}

func suspiciousContractsRPC(w *wiring) (mountRPC, error) {
	service := suspiciouscontracts.NewService(
		w.analytics.SuspiciousContractReads(),
		w.analytics.FactReads(),
		w.cfg.SuspiciousContracts,
	)
	return rpcMount(suspicious_contractsv1connect.NewSuspiciousContractsServiceHandler)(suspiciouscontractsimpl.NewSuspiciousContractsServiceServer(service)), nil
}

func telegramRPC(w *wiring) (mountRPC, error) {
	return rpcMount(telegramv1connect.NewTelegramServiceHandler)(w.telegramApp), nil
}

func companyIndicatorsRPC(w *wiring) (mountRPC, error) {
	service, err := companyindicators.NewCompanyIndicatorsService(
		companyindicators.ServiceDependencies{
			Logger:                     w.logger,
			Repository:                 w.analytics.CompanyReads(),
			CustomerSupplierRepository: w.customerSupplier,
			ReportStorage:              w.storage,
			ReportCacheRepository:      companyindicatorsrepo.NewCompanyIndicatorsRepository(w.queries),
			ReportRenderer:             docxadapter.NewCompanyReportRenderer(),
			ReportNotifier:             w.telegramApp,
			RNURepository:              w.analytics.RegisterReads(),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("company indicators service: %w", err)
	}
	return rpcMount(company_indicatorsv1connect.NewCompanyIndicatorsServiceHandler)(companyindicatorsimpl.NewCompanyIndicatorsServiceServer(service)), nil
}

func visualizationRPC(w *wiring) (mountRPC, error) {
	return rpcMount(visualizationv1connect.NewVisualizationServiceHandler)(visualizationimpl.NewVisualizationServiceServer(w.logger, w.home, w.riskIndicators)), nil
}

func homeRPC(w *wiring) (mountRPC, error) {
	return rpcMount(homev1connect.NewHomeServiceHandler)(homeimpl.NewHomeServiceServer(w.home, w.riskIndicators)), nil
}

func unloadExcelRPC(w *wiring) (mountRPC, error) {
	queue, err := jobsbootstrap.NewWaker(w.pool)
	if err != nil {
		return nil, fmt.Errorf("setup unload queue: %w", err)
	}
	service, err := unload_excel.NewService(unload_excel.ServiceDependencies{
		Logger: w.logger,
		Repository: unloadexcelrepo.NewUnloadExcelRepository(
			w.pool,
			w.queries,
			func(tx pgx.Tx) unloadexcelrepo.Queries { return w.queries.WithTx(tx) },
		),
		Storage: w.storage,
		Queue:   queue,
	})
	if err != nil {
		return nil, fmt.Errorf("setup unload excel service: %w", err)
	}
	return rpcMount(unload_excelv1connect.NewUnloadExcelServiceHandler)(unloadexcelimpl.NewUnloadExcelServiceServer(w.logger, service)), nil
}

func seasonalYearEndSpikeRPC(w *wiring) (mountRPC, error) {
	return rpcMount(indicatorsv1connect.NewSeasonalYearEndSpikeServiceHandler)(riskindicatorsimpl.NewSeasonalYearEndSpikeServiceServer(w.riskIndicators)), nil
}

func duplicatePlanCostsRPC(w *wiring) (mountRPC, error) {
	return rpcMount(indicatorsv1connect.NewDuplicatePlanCostsServiceHandler)(riskindicatorsimpl.NewDuplicatePlanCostsServiceServer(w.riskIndicators)), nil
}

func unitQuantityAnomaliesRPC(w *wiring) (mountRPC, error) {
	return rpcMount(indicatorsv1connect.NewUnitQuantityAnomaliesServiceHandler)(riskindicatorsimpl.NewUnitQuantityAnomaliesServiceServer(w.riskIndicators)), nil
}

func directAwardConcentrationRPC(w *wiring) (mountRPC, error) {
	return rpcMount(indicatorsv1connect.NewDirectAwardConcentrationServiceHandler)(riskindicatorsimpl.NewDirectAwardConcentrationServiceServer(w.riskIndicators)), nil
}

func repeatedNeedRPC(w *wiring) (mountRPC, error) {
	return rpcMount(indicatorsv1connect.NewRepeatedNeedServiceHandler)(riskindicatorsimpl.NewRepeatedNeedServiceServer(w.riskIndicators)), nil
}

func multiSupplierFragmentationRPC(w *wiring) (mountRPC, error) {
	return rpcMount(indicatorsv1connect.NewMultiSupplierFragmentationServiceHandler)(riskindicatorsimpl.NewMultiSupplierFragmentationServiceServer(w.riskIndicators)), nil
}

func paymentWithoutActRPC(w *wiring) (mountRPC, error) {
	return rpcMount(indicatorsv1connect.NewPaymentWithoutActServiceHandler)(riskindicatorsimpl.NewPaymentWithoutActServiceServer(w.riskIndicators)), nil
}

func sharedSupplierContactsRPC(w *wiring) (mountRPC, error) {
	return rpcMount(indicatorsv1connect.NewSharedSupplierContactsServiceHandler)(riskindicatorsimpl.NewSharedSupplierContactsServiceServer(w.riskIndicators)), nil
}

func anomalousPrepaymentRPC(w *wiring) (mountRPC, error) {
	return rpcMount(indicatorsv1connect.NewAnomalousPrepaymentServiceHandler)(riskindicatorsimpl.NewAnomalousPrepaymentServiceServer(w.riskIndicators)), nil
}
