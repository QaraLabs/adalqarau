//nolint:stylecheck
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
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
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

	customerSupplierRepo := customersuppliersvc.NewService(pool)
	configRepo := serviceconfigsvc.NewService(pool)
	queries := db.New(pool)

	problematicContractService := problematicservice.NewProblematicContractService(
		queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	contractDiffService := contract_diff.NewContractDiffService(
		queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	pairService := pairservice.NewCustomerSupplierPairService(
		queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	contractRepo := contractrepo.NewContractRepository(pool)
	contractService := contract.NewContractService(contractRepo, configRepo)

	dumpingService := dumpingservice.NewDumpingContractsService(
		queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	minimalDumpingService := minimaldumpingservice.NewMinimalDumpingContractsService(
		queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	frequentCobiddersService := frequentcobiddersservice.NewService(
		queries,
		customerSupplierRepo,
		configRepo,
		nil,
		nil,
	)

	anomalousPricesService := anomalouspricesservice.NewService(
		pool,
		configRepo,
		customerSupplierRepo,
		nil,
		nil,
	)

	contractFragmentationService := contractfragmentationservice.NewContractFragmentationService(
		pool,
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

	chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%s: parse telegram chat ID: %w", op, err)
	}
	telegramAdapter := tgAdapter.New(cfg.Telegram.Token, chatID)

	kvStore := postgreskv.NewClient(pool)

	topicIDs := parseTelegramTopicIDs(ctx, cfg.Telegram.Topics)
	telegramSvc := telegram.New(telegramAdapter, queries, kvStore, topicIDs)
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
