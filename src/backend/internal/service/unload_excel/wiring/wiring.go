package wiring

import (
	"context"
	"fmt"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/config"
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
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

type Queries interface {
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
	TxSource     TxSource
	Queries      Queries
	QueriesForTx func(pgx.Tx) Queries
	WorkerID     string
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

	suspiciousContractsRepo := suspiciouscontractsrepo.NewRepository(
		deps.TxSource,
		deps.Queries,
		func(tx pgx.Tx) suspiciouscontractsrepo.Queries { return deps.QueriesForTx(tx) },
	)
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

	kvStore := postgreskv.NewClient(deps.Queries)

	topicIDs := parseTelegramTopicIDs(ctx, cfg.Telegram.Topics)
	telegramSvc := telegram.New(telegramAdapter, deps.Queries, kvStore, topicIDs)
	telegramAppSvc := telegramimpl.New(telegramSvc)

	unloadExcelRepo := unloadexcelrepo.NewUnloadExcelRepository(
		deps.TxSource,
		deps.Queries,
		func(tx pgx.Tx) unloadexcelrepo.Queries { return deps.QueriesForTx(tx) },
	)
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

	return unloadExcelSvc.WithWorkerID(deps.WorkerID), nil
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
