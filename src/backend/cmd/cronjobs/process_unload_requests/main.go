package process_unload_requests

import (
	"context"
	"fmt"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	tgAdapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	telegramimpl "github.com/QaraLabs/adalqarau/src/backend/internal/app/telegram"
	problematicrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/accelerated_payments"
	anomalouspricesrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/anomalous_prices"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	contractfragmentationrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_fragmentation"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	customersupplierrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/customer_supplier"
	frequentcobiddersrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/joint_bidders"
	minimaldumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/minimal_dumping"
	pairrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/partnership_intensity"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	dumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/super_dumping"
	suspiciouscontractsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/suspicious_contracts"
	telegramrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/telegram"
	unloadexcelrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/unload_excel"
	problematicservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	anomalouspricesservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	contractfragmentationservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	frequentcobiddersservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	minimaldumpingservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	pairservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	dumpingservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	suspiciouscontractsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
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

func RunProcessUnloadRequests(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "process_unload_requests.RunProcessUnloadRequests"

	if !cfg.Cron.Jobs.ProcessUnloadRequests.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing unload requests", op)
	}

	unloadExcelSvc, err := NewUnloadExcelService(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job started: processing unload requests", "op", op)

	if err = unloadExcelSvc.ProcessUnloadRequests(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: processing unload requests", "op", op)

	return nil
}

func NewUnloadExcelService(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) (*unload_excel.Service, error) {
	const op = "process_unload_requests.NewUnloadExcelService"

	customerSupplierRepo := customersupplierrepo.NewCustomerSupplierRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)

	problematicContractRepo := problematicrepo.NewProblematicContractRepository(pool)
	problematicContractService := problematicservice.NewProblematicContractService(
		problematicContractRepo,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	contractDiffRepo := contractdiffrepo.NewContractDiffRepository(pool)
	contractDiffService := contract_diff.NewContractDiffService(
		contractDiffRepo,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	pairRepo := pairrepo.NewCustomerSupplierPairRepository(pool)
	pairService := pairservice.NewCustomerSupplierPairService(
		pairRepo,
		customerSupplierRepo,
		configRepo,
		nil,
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
		nil,
	)

	minimalDumpingRepo := minimaldumpingrepo.NewRepository(pool)
	minimalDumpingService := minimaldumpingservice.NewMinimalDumpingContractsService(
		minimalDumpingRepo,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	frequentCobiddersRepo := frequentcobiddersrepo.NewRepository(pool)
	frequentCobiddersService := frequentcobiddersservice.NewService(
		frequentCobiddersRepo,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	anomalousPricesRepo := anomalouspricesrepo.NewRepository(pool)
	anomalousPricesService := anomalouspricesservice.NewService(
		anomalousPricesRepo,
		configRepo,
		customerSupplierRepo,
		nil,
		nil,
	)

	contractFragmentationRepo := contractfragmentationrepo.NewRepository(pool)
	contractFragmentationService := contractfragmentationservice.NewContractFragmentationService(
		contractFragmentationRepo,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	suspiciousContractsRepo := suspiciouscontractsrepo.NewRepository(pool)
	suspiciousContractsSvc := suspiciouscontractsservice.NewService(
		suspiciousContractsRepo,
		cfg.SuspiciousContracts,
	)

	minioS3Client, err := adapter.NewMinioClient(ctx, &cfg.Minio)
	if err != nil {
		return nil, fmt.Errorf("%s: create minio client: %w", op, err)
	}
	s3 := adapter.NewAdapter(minioS3Client, cfg.Minio.PublicUrl, cfg.Minio.Bucket)

	telegramRepo := telegramrepo.New(pool)
	chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%s: parse telegram chat ID: %w", op, err)
	}
	telegramAdapter := tgAdapter.New(cfg.Telegram.Token, chatID)

	kvStore := postgreskv.NewClient(pool)

	topicIDs := parseTelegramTopicIDs(ctx, cfg.Telegram.Topics)
	telegramSvc := telegram.New(telegramAdapter, telegramRepo, kvStore, topicIDs)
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
		contractFragmentationService,
		suspiciousContractsSvc,
		contractService,
		s3,
		cfg.Minio,
		telegramAppSvc,
		cfg.AuthSecretKey,
	)

	return unloadExcelSvc, nil
}
