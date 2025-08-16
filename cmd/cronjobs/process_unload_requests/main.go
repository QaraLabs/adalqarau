package process_unload_requests

import (
	"context"
	"strconv"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/config"
	adapter "github.com/DACA-Project/daca-api/internal/adapter/s3"
	tgAdapter "github.com/DACA-Project/daca-api/internal/adapter/telegram"
	vaultAdapter "github.com/DACA-Project/daca-api/internal/adapter/vault"
	telegram_impl "github.com/DACA-Project/daca-api/internal/app/telegram"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	contract_diff_repo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	customer_supplier_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier"
	pair_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier_pair"
	dumping_repo "github.com/DACA-Project/daca-api/internal/repository/dumping_contracts"
	minimal_dumping_repo "github.com/DACA-Project/daca-api/internal/repository/minimal_dumping_contracts"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	telegram_repo "github.com/DACA-Project/daca-api/internal/repository/telegram"
	unload_excel_repo "github.com/DACA-Project/daca-api/internal/repository/unload_excel"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	pair_service "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	dumping_service "github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
	minimal_dumping_service "github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
	problematic_service "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	telegram "github.com/DACA-Project/daca-api/internal/service/telegram"
	"github.com/DACA-Project/daca-api/internal/service/unload_excel"
	"github.com/DACA-Project/daca-api/internal/tools/database"
)

func RunProcessUnloadRequests(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	customerSupplierRepo := customer_supplier_repo.NewCustomerSupplierRepository(pool)

	problematicContractRepo := problematic_repo.NewProblematicContractRepository(pool)
	problematicContractService := problematic_service.NewProblematicContractService(
		problematicContractRepo,
		customerSupplierRepo,
		nil,
	)

	contractDiffRepo := contract_diff_repo.NewContractDiffRepository(pool)
	contractDiffService := contract_diff.NewContractDiffService(
		contractDiffRepo,
		customerSupplierRepo,
		nil,
	)

	pairRepo := pair_repo.NewCustomerSupplierPairRepository(pool)
	pairService := pair_service.NewCustomerSupplierPairService(pairRepo, customerSupplierRepo, nil)

	contractRepo := contract_repo.NewContractRepository(pool)
	contractService := contract.NewContractService(contractRepo)

	dumpingRepo := dumping_repo.NewDumpingContractsRepository(pool)
	dumpingService := dumping_service.NewDumpingContractsService(
		dumpingRepo,
		customerSupplierRepo,
		cfg.Cron.DumpingPercentageThreshold,
		nil,
	)

	minimalDumpingRepo := minimal_dumping_repo.NewRepository(pool)
	minimalDumpingService := minimal_dumping_service.NewMinimalDumpingContractsService(
		minimalDumpingRepo,
		customerSupplierRepo,
		cfg.Cron.MinimalDumpingPercentageThreshold,
		nil,
	)

	minioS3Client, err := adapter.NewMinioClient(ctx, &cfg.Minio)
	if err != nil {
		logger.Error(ctx, "Error creating minio client", logger.WithError(err))
		return
	}
	s3 := adapter.NewAdapter(minioS3Client, cfg.Minio.PublicUrl)

	telegramRepo := telegram_repo.New(pool)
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

	telegramSvc := telegram.New(telegramAdapter, telegramRepo, vaultClient)
	telegramAppSvc := telegram_impl.New(telegramSvc)

	unloadExcelRepo := unload_excel_repo.NewUnloadExcelRepository(pool)
	unloadExcelSvc := unload_excel.NewUnloadExcelService(
		unloadExcelRepo,
		contractDiffService,
		pairService,
		problematicContractService,
		dumpingService,
		minimalDumpingService,
		*contractService,
		s3,
		cfg.Minio,
		*telegramAppSvc,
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
