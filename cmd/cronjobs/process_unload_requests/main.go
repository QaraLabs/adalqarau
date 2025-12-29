package process_unload_requests

import (
	"context"
	"strconv"

	"github.com/DACA-Project/daca-api/config"
	adapter "github.com/DACA-Project/daca-api/internal/adapter/s3"
	tgAdapter "github.com/DACA-Project/daca-api/internal/adapter/telegram"
	vaultAdapter "github.com/DACA-Project/daca-api/internal/adapter/vault"
	telegramimpl "github.com/DACA-Project/daca-api/internal/app/telegram"
	anomalouspricesrepo "github.com/DACA-Project/daca-api/internal/repository/anomalous_prices"
	contractrepo "github.com/DACA-Project/daca-api/internal/repository/contract"
	contractdiffrepo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	customersupplierrepo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier"
	pairrepo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier_pair"
	dumpingrepo "github.com/DACA-Project/daca-api/internal/repository/dumping_contracts"
	frequentcobiddersrepo "github.com/DACA-Project/daca-api/internal/repository/frequent_cobidders"
	minimaldumpingrepo "github.com/DACA-Project/daca-api/internal/repository/minimal_dumping_contracts"
	problematicrepo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	telegramrepo "github.com/DACA-Project/daca-api/internal/repository/telegram"
	unloadexcelrepo "github.com/DACA-Project/daca-api/internal/repository/unload_excel"
	anomalouspricesservice "github.com/DACA-Project/daca-api/internal/service/anomalous_prices"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	pairservice "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	dumpingservice "github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
	frequentcobiddersservice "github.com/DACA-Project/daca-api/internal/service/frequent_cobidders"
	minimaldumpingservice "github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
	problematicservice "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/DACA-Project/daca-api/internal/service/telegram"
	"github.com/DACA-Project/daca-api/internal/service/unload_excel"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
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

//nolint:funlen // Setup function with necessary service initialization
func RunProcessUnloadRequests(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	customerSupplierRepo := customersupplierrepo.NewCustomerSupplierRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)

	problematicContractRepo := problematicrepo.NewProblematicContractRepository(pool)
	problematicContractService := problematicservice.NewProblematicContractService(
		problematicContractRepo,
		customerSupplierRepo,
		configRepo,
		nil,
	)

	contractDiffRepo := contractdiffrepo.NewContractDiffRepository(pool)
	contractDiffService := contract_diff.NewContractDiffService(
		contractDiffRepo,
		customerSupplierRepo,
		configRepo,
		nil,
	)

	pairRepo := pairrepo.NewCustomerSupplierPairRepository(pool)
	pairService := pairservice.NewCustomerSupplierPairService(
		pairRepo,
		customerSupplierRepo,
		configRepo,
		nil,
	)

	contractRepo := contractrepo.NewContractRepository(pool)
	contractService := contract.NewContractService(contractRepo, configRepo)

	dumpingRepo := dumpingrepo.NewDumpingContractsRepository(pool)
	dumpingService := dumpingservice.NewDumpingContractsService(
		dumpingRepo,
		customerSupplierRepo,
		configRepo,
		nil,
	)

	minimalDumpingRepo := minimaldumpingrepo.NewRepository(pool)
	minimalDumpingService := minimaldumpingservice.NewMinimalDumpingContractsService(
		minimalDumpingRepo,
		customerSupplierRepo,
		configRepo,
		nil,
	)

	frequentCobiddersRepo := frequentcobiddersrepo.NewRepository(pool)
	frequentCobiddersService := frequentcobiddersservice.NewService(
		frequentCobiddersRepo,
		customerSupplierRepo,
		configRepo,
		nil,
	)

	anomalousPricesRepo := anomalouspricesrepo.NewRepository(pool)
	anomalousPricesService := anomalouspricesservice.NewService(
		anomalousPricesRepo,
		configRepo,
		customerSupplierRepo,
		nil,
	)

	minioS3Client, err := adapter.NewMinioClient(ctx, &cfg.Minio)
	if err != nil {
		logger.Error(ctx, "Error creating minio client", logger.WithError(err))
		return
	}
	s3 := adapter.NewAdapter(minioS3Client, cfg.Minio.PublicUrl, cfg.Minio.Bucket)

	telegramRepo := telegramrepo.New(pool)
	chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
	if err != nil {
		logger.Error(ctx, "Error parsing telegram chat ID", logger.WithError(err))
		return
	}
	telegramAdapter := tgAdapter.New(cfg.Telegram.Token, chatID)

	// Initialize Vault client
	vaultClient, err := vaultAdapter.NewClient(ctx, cfg.Vault.Address, cfg.Vault.Token)
	if err != nil {
		logger.Error(ctx, "Error creating vault client", logger.WithError(err))
		return
	}

	topicIDs := parseTelegramTopicIDs(ctx, cfg.Telegram.Topics)
	telegramSvc := telegram.New(telegramAdapter, telegramRepo, vaultClient, topicIDs)
	telegramAppSvc := telegramimpl.New(telegramSvc)

	unloadExcelRepo := unloadexcelrepo.NewUnloadExcelRepository(pool)
	unloadExcelSvc := unload_excel.NewUnloadExcelService(
		unloadExcelRepo,
		contractDiffService,
		pairService,
		problematicContractService,
		dumpingService,
		minimalDumpingService,
		frequentCobiddersService,
		anomalousPricesService,
		contractService,
		s3,
		cfg.Minio,
		telegramAppSvc,
		cfg.AuthSecretKey,
	)

	if !cfg.Cron.Jobs.ProcessUnloadRequests.Enabled {
		logger.Info(ctx, "Cron job disabled: processing unload requests")
		return
	}

	logger.Info(ctx, "Cron job started: processing unload requests")

	if err = unloadExcelSvc.ProcessUnloadRequests(ctx); err != nil {
		logger.Error(ctx, "Error processing unload requests", logger.WithError(err))
	}
}
