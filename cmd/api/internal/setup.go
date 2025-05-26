package internal

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"

	"github.com/DACA-Project/daca-api/config"
	adapter "github.com/DACA-Project/daca-api/internal/adapter/s3"
	auth_impl "github.com/DACA-Project/daca-api/internal/app/auth"
	contract_diff_impl "github.com/DACA-Project/daca-api/internal/app/contract_diff"
	pair_impl "github.com/DACA-Project/daca-api/internal/app/customer_supplier_pair"
	dumping_impl "github.com/DACA-Project/daca-api/internal/app/dumping_contracts"
	monitoring_impl "github.com/DACA-Project/daca-api/internal/app/monitoring"
	problematic_impl "github.com/DACA-Project/daca-api/internal/app/problematic_contracts"
	unload_excel_impl "github.com/DACA-Project/daca-api/internal/app/unload_excel"
	auth_repo "github.com/DACA-Project/daca-api/internal/repository/auth"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	contract_diff_repo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	customer_supplier_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier"
	pair_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier_pair"
	dumping_repo "github.com/DACA-Project/daca-api/internal/repository/dumping_contracts"
	monitoring_repo "github.com/DACA-Project/daca-api/internal/repository/monitoring"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	unload_excel_repo "github.com/DACA-Project/daca-api/internal/repository/unload_excel"
	"github.com/DACA-Project/daca-api/internal/service/auth"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	pair "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	dumping "github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
	monitoring "github.com/DACA-Project/daca-api/internal/service/monitoring"
	problematic "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/DACA-Project/daca-api/internal/service/unload_excel"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

// Dependencies holds all the application dependencies.
type Dependencies struct {
	Services *Services
	Servers  *Servers
	AuthSvc  *auth.Service
	Mux      *runtime.ServeMux
	CTX      context.Context
	Cancel   context.CancelFunc
}

type Services struct {
	ContractDiff *contract_diff.Service
	Pair         *pair.Service
	Problematic  *problematic.Service
	Monitoring   *monitoring.Service
	Auth         *auth.Service
	Contract     *contract.Service
	UnloadExcel  *unload_excel.Service
	Dumping      *dumping.Service
}

type Servers struct {
	ContractDiff *contract_diff_impl.Implementation
	Pair         *pair_impl.Implementation
	Problematic  *problematic_impl.Implementation
	Monitoring   *monitoring_impl.Implementation
	Auth         *auth_impl.Implementation
	UnloadExcel  *unload_excel_impl.Implementation
	Dumping      *dumping_impl.Implementation
}

func InitializeApp() *config.Config {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Error().Err(err).Msg("Failed to load configuration")
		os.Exit(1)
	}

	logger.InitLogger(cfg.IsLocal)
	go ServeSwaggerUI()

	return cfg
}

func SetupDatabase(cfg config.Config) *pgxpool.Pool {
	ctx := context.Background()
	hostPort := net.JoinHostPort(cfg.Database.Host, strconv.Itoa(cfg.Database.Port))
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DBName)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to database")
		os.Exit(1)
	}

	RunMigrations(dsn)
	return pool
}

func SetupDependencies(cfg config.Config, pool *pgxpool.Pool) *Dependencies {
	minioClient, err := adapter.NewMinioClient(&cfg.Minio)
	if err != nil {
		log.Error().Err(err).Msg("Error creating minio client")
		os.Exit(1)
	}
	s3 := adapter.NewAdapter(minioClient)

	repos := setupRepositories(pool)
	services := setupServices(cfg, repos, s3)
	servers := setupServiceServers(services)

	ctx, cancel := context.WithCancel(context.Background())
	mux := SetupHTTPMux(ctx, services.Auth)

	return &Dependencies{
		Services: services,
		Servers:  servers,
		AuthSvc:  services.Auth,
		Mux:      mux,
		CTX:      ctx,
		Cancel:   cancel,
	}
}

func setupRepositories(pool *pgxpool.Pool) struct {
	Pair                *pair_repo.Repository
	ProblematicContract *problematic_repo.Repository
	Monitoring          *monitoring_repo.Repository
	ContractDiff        *contract_diff_repo.Repository
	CustomerSupplier    *customer_supplier_repo.Repository
	Auth                *auth_repo.Repository
	Contract            *contract_repo.Repository
	UnloadExcel         *unload_excel_repo.Repository
	Dumping             *dumping_repo.Repository
} {
	return struct {
		Pair                *pair_repo.Repository
		ProblematicContract *problematic_repo.Repository
		Monitoring          *monitoring_repo.Repository
		ContractDiff        *contract_diff_repo.Repository
		CustomerSupplier    *customer_supplier_repo.Repository
		Auth                *auth_repo.Repository
		Contract            *contract_repo.Repository
		UnloadExcel         *unload_excel_repo.Repository
		Dumping             *dumping_repo.Repository
	}{
		Pair:                pair_repo.NewCustomerSupplierPairRepository(pool),
		ProblematicContract: problematic_repo.NewProblematicContractRepository(pool),
		Monitoring:          monitoring_repo.NewMonitoringRepository(pool),
		ContractDiff:        contract_diff_repo.NewContractDiffRepository(pool),
		CustomerSupplier:    customer_supplier_repo.NewCustomerSupplierRepository(pool),
		Auth:                auth_repo.NewAuthRepository(pool),
		Contract:            contract_repo.NewContractRepository(pool),
		UnloadExcel:         unload_excel_repo.NewUnloadExcelRepository(pool),
		Dumping:             dumping_repo.NewDumpingContractsRepository(pool),
	}
}

func setupServices(cfg config.Config, repos struct {
	Pair                *pair_repo.Repository
	ProblematicContract *problematic_repo.Repository
	Monitoring          *monitoring_repo.Repository
	ContractDiff        *contract_diff_repo.Repository
	CustomerSupplier    *customer_supplier_repo.Repository
	Auth                *auth_repo.Repository
	Contract            *contract_repo.Repository
	UnloadExcel         *unload_excel_repo.Repository
	Dumping             *dumping_repo.Repository
}, s3 *adapter.Adapter) *Services {
	contractDiffSvc := contract_diff.NewContractDiffService(
		repos.ContractDiff,
		repos.CustomerSupplier,
	)
	pairSvc := pair.NewCustomerSupplierPairService(repos.Pair, repos.CustomerSupplier)
	problematicSvc := problematic.NewProblematicContractService(
		repos.ProblematicContract,
		repos.CustomerSupplier,
	)
	monitoringSvc := monitoring.NewMonitoringService(repos.Monitoring)
	authSvc := auth.NewAuthService(repos.Auth, cfg.AuthSecretKey)
	contractSvc := contract.NewContractService(repos.Contract)
	unloadExcelSvc := unload_excel.NewUnloadExcelService(
		repos.UnloadExcel,
		contractDiffSvc,
		pairSvc,
		problematicSvc,
		*contractSvc,
		s3,
		cfg.Minio,
	)
	dumpingSvc := dumping.NewDumpingContractsService(
		repos.Dumping,
		repos.CustomerSupplier,
		cfg.Cron.DumpingPercentageThreshold,
	)

	return &Services{
		ContractDiff: contractDiffSvc,
		Pair:         pairSvc,
		Problematic:  problematicSvc,
		Monitoring:   monitoringSvc,
		Auth:         authSvc,
		Contract:     contractSvc,
		UnloadExcel:  unloadExcelSvc,
		Dumping:      dumpingSvc,
	}
}

func setupServiceServers(services *Services) *Servers {
	return &Servers{
		ContractDiff: contract_diff_impl.NewContractDiffServiceServer(services.ContractDiff),
		Pair:         pair_impl.NewCustomerSupplierPairServiceServer(services.Pair),
		Problematic:  problematic_impl.NewProblematicContractServiceServer(services.Problematic),
		Monitoring:   monitoring_impl.NewMonitoringServiceServer(services.Monitoring),
		Auth:         auth_impl.NewAuthServiceServer(services.Auth),
		UnloadExcel:  unload_excel_impl.NewUnloadExcelServiceServer(services.UnloadExcel),
		Dumping:      dumping_impl.NewDumpingContractServiceServer(services.Dumping),
	}
}
