package internal

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"

	"github.com/DACA-Project/daca-api/config"
	adapter "github.com/DACA-Project/daca-api/internal/adapter/s3"
	tgAdapter "github.com/DACA-Project/daca-api/internal/adapter/telegram"
	vaultAdapter "github.com/DACA-Project/daca-api/internal/adapter/vault"
	auth_impl "github.com/DACA-Project/daca-api/internal/app/auth"
	contract_diff_impl "github.com/DACA-Project/daca-api/internal/app/contract_diff"
	pair_impl "github.com/DACA-Project/daca-api/internal/app/customer_supplier_pair"
	dumping_impl "github.com/DACA-Project/daca-api/internal/app/dumping_contracts"
	minimal_dumping_impl "github.com/DACA-Project/daca-api/internal/app/minimal_dumping_contracts"
	problematic_impl "github.com/DACA-Project/daca-api/internal/app/problematic_contracts"
	telegram_impl "github.com/DACA-Project/daca-api/internal/app/telegram"
	unload_excel_impl "github.com/DACA-Project/daca-api/internal/app/unload_excel"
	auth_repo "github.com/DACA-Project/daca-api/internal/repository/auth"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	contract_diff_repo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	customer_supplier_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier"
	pair_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier_pair"
	dumping_repo "github.com/DACA-Project/daca-api/internal/repository/dumping_contracts"
	minimal_dumping_repo "github.com/DACA-Project/daca-api/internal/repository/minimal_dumping_contracts"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	telegram_repo "github.com/DACA-Project/daca-api/internal/repository/telegram"
	unload_excel_repo "github.com/DACA-Project/daca-api/internal/repository/unload_excel"
	"github.com/DACA-Project/daca-api/internal/service/auth"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	pair "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	dumping "github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
	minimal_dumping "github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
	problematic "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	telegram "github.com/DACA-Project/daca-api/internal/service/telegram"
	"github.com/DACA-Project/daca-api/internal/service/unload_excel"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

type Dependencies struct {
	Services    *Services
	Servers     *Servers
	AuthSvc     *auth.Service
	TelegramSvc *telegram.Service
	Mux         *runtime.ServeMux
	CTX         context.Context
	Cancel      context.CancelFunc
}

type Services struct {
	ContractDiff   *contract_diff.Service
	Pair           *pair.Service
	Problematic    *problematic.Service
	Auth           *auth.Service
	Contract       *contract.Service
	UnloadExcel    *unload_excel.Service
	Dumping        *dumping.Service
	MinimalDumping *minimal_dumping.Service
	Telegram       *telegram_impl.Service
	TelegramSvc    *telegram.Service // Add the underlying service for middleware
}

type Servers struct {
	ContractDiff   *contract_diff_impl.Implementation
	Pair           *pair_impl.Implementation
	Problematic    *problematic_impl.Implementation
	Auth           *auth_impl.Implementation
	UnloadExcel    *unload_excel_impl.Implementation
	Dumping        *dumping_impl.Implementation
	MinimalDumping *minimal_dumping_impl.Implementation
	Telegram       *telegram_impl.Service
}

func InitializeApp() *config.Config {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Error().Err(err).Msg("Failed to load configuration")
		os.Exit(1)
	}

	logger.InitLogger(cfg.IsLocal())
	go ServeSwaggerUI()

	return cfg
}

func SetupDatabase(ctx context.Context, cfg config.Config) *pgxpool.Pool {
	hostPort := net.JoinHostPort(cfg.Database.Host, strconv.Itoa(cfg.Database.Port))
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to database")
		os.Exit(1)
	}

	RunMigrations(dsn)
	return pool
}

func SetupDependencies(ctx context.Context, cfg config.Config, pool *pgxpool.Pool) *Dependencies {
	minioS3Client, err := adapter.NewMinioClient(ctx, &cfg.Minio)
	if err != nil {
		log.Error().Err(err).Msg("Error creating minio client")
		os.Exit(1)
	}
	s3 := adapter.NewAdapter(minioS3Client, cfg.Minio.PublicUrl)

	vaultClient, err := vaultAdapter.NewClient(cfg.Vault.Address, cfg.Vault.Token)
	if err != nil {
		log.Error().Err(err).Msg("Error creating vault client")
		os.Exit(1)
	}

	repos := setupRepositories(pool)
	services := setupServices(cfg, repos, s3, vaultClient)
	servers := setupServiceServers(services)

	ctx, cancel := context.WithCancel(ctx)
	mux := SetupHTTPMux(ctx, services.Auth, servers)

	return &Dependencies{
		Services:    services,
		Servers:     servers,
		AuthSvc:     services.Auth,
		TelegramSvc: services.TelegramSvc,
		Mux:         mux,
		CTX:         ctx,
		Cancel:      cancel,
	}
}

func setupRepositories(pool *pgxpool.Pool) struct {
	Pair                *pair_repo.Repository
	ProblematicContract *problematic_repo.Repository
	ContractDiff        *contract_diff_repo.Repository
	CustomerSupplier    *customer_supplier_repo.Repository
	Auth                *auth_repo.Repository
	Contract            *contract_repo.Repository
	UnloadExcel         *unload_excel_repo.Repository
	Dumping             *dumping_repo.Repository
	MinimalDumping      *minimal_dumping_repo.Repository
	Telegram            telegram_repo.Repository
} {
	return struct {
		Pair                *pair_repo.Repository
		ProblematicContract *problematic_repo.Repository
		ContractDiff        *contract_diff_repo.Repository
		CustomerSupplier    *customer_supplier_repo.Repository
		Auth                *auth_repo.Repository
		Contract            *contract_repo.Repository
		UnloadExcel         *unload_excel_repo.Repository
		Dumping             *dumping_repo.Repository
		MinimalDumping      *minimal_dumping_repo.Repository
		Telegram            telegram_repo.Repository
	}{
		Pair:                pair_repo.NewCustomerSupplierPairRepository(pool),
		ProblematicContract: problematic_repo.NewProblematicContractRepository(pool),
		ContractDiff:        contract_diff_repo.NewContractDiffRepository(pool),
		CustomerSupplier:    customer_supplier_repo.NewCustomerSupplierRepository(pool),
		Auth:                auth_repo.NewAuthRepository(pool),
		Contract:            contract_repo.NewContractRepository(pool),
		UnloadExcel:         unload_excel_repo.NewUnloadExcelRepository(pool),
		Dumping:             dumping_repo.NewDumpingContractsRepository(pool),
		MinimalDumping:      minimal_dumping_repo.NewRepository(pool),
		Telegram:            telegram_repo.New(pool),
	}
}

func setupServices(cfg config.Config, repos struct {
	Pair                *pair_repo.Repository
	ProblematicContract *problematic_repo.Repository
	ContractDiff        *contract_diff_repo.Repository
	CustomerSupplier    *customer_supplier_repo.Repository
	Auth                *auth_repo.Repository
	Contract            *contract_repo.Repository
	UnloadExcel         *unload_excel_repo.Repository
	Dumping             *dumping_repo.Repository
	MinimalDumping      *minimal_dumping_repo.Repository
	Telegram            telegram_repo.Repository
}, s3 *adapter.Adapter, vaultClient *vaultAdapter.Client,
) *Services {
	chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
	if err != nil {
		// Handle error - for now, just log and use 0
		log.Warn().Err(err).Msg("Error parsing telegram chat ID, using 0")
		chatID = 0
	}
	telegramAdapter := tgAdapter.New(cfg.Telegram.Token, chatID)
	telegramSvc := telegram.New(telegramAdapter, repos.Telegram, vaultClient)
	telegramAppSvc := telegram_impl.New(telegramSvc)

	contractDiffSvc := contract_diff.NewContractDiffService(
		repos.ContractDiff,
		repos.CustomerSupplier,
		telegramSvc,
	)
	pairSvc := pair.NewCustomerSupplierPairService(repos.Pair, repos.CustomerSupplier, telegramSvc)
	problematicSvc := problematic.NewProblematicContractService(
		repos.ProblematicContract,
		repos.CustomerSupplier,
		telegramSvc,
	)
	authSvc := auth.NewAuthService(repos.Auth, cfg.AuthSecretKey)
	contractSvc := contract.NewContractService(repos.Contract)
	dumpingSvc := dumping.NewDumpingContractsService(
		repos.Dumping,
		repos.CustomerSupplier,
		cfg.Cron.DumpingPercentageThreshold,
		telegramSvc,
	)
	minimalDumpingSvc := minimal_dumping.NewMinimalDumpingContractsService(
		repos.MinimalDumping,
		repos.CustomerSupplier,
		cfg.Cron.MinimalDumpingPercentageThreshold,
		telegramSvc,
	)

	unloadExcelSvc := unload_excel.NewUnloadExcelService(
		repos.UnloadExcel,
		contractDiffSvc,
		pairSvc,
		problematicSvc,
		dumpingSvc,
		minimalDumpingSvc,
		*contractSvc,
		s3,
		cfg.Minio,
		*telegramAppSvc,
	)

	return &Services{
		ContractDiff:   contractDiffSvc,
		Pair:           pairSvc,
		Problematic:    problematicSvc,
		Auth:           authSvc,
		Contract:       contractSvc,
		UnloadExcel:    unloadExcelSvc,
		Dumping:        dumpingSvc,
		MinimalDumping: minimalDumpingSvc,
		Telegram:       telegramAppSvc,
		TelegramSvc:    telegramSvc,
	}
}

func setupServiceServers(services *Services) *Servers {
	return &Servers{
		ContractDiff: contract_diff_impl.NewContractDiffServiceServer(services.ContractDiff),
		Pair:         pair_impl.NewCustomerSupplierPairServiceServer(services.Pair),
		Problematic:  problematic_impl.NewProblematicContractServiceServer(services.Problematic),
		Auth:         auth_impl.NewAuthServiceServer(services.Auth),
		UnloadExcel:  unload_excel_impl.NewUnloadExcelServiceServer(services.UnloadExcel),
		Dumping:      dumping_impl.NewDumpingContractServiceServer(services.Dumping),
		MinimalDumping: minimal_dumping_impl.NewMinimalDumpingContractServiceServer(
			services.MinimalDumping,
		),
		Telegram: services.Telegram,
	}
}
