package process_unload_requests

import (
	"context"
	"database/sql"

	"github.com/DACA-Project/daca-api/config"
	adapter "github.com/DACA-Project/daca-api/internal/adapter/s3"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	contract_diff_repo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	customer_supplier_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier"
	pair_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier_pair"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	unload_excel_repo "github.com/DACA-Project/daca-api/internal/repository/unload_excel"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	pair_service "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	problematic_service "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/DACA-Project/daca-api/internal/service/unload_excel"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func RunProcessUnloadRequests(cfg *config.Config, dbConn *sql.DB) {
	ctx := context.Background()

	customerSupplierRepo := customer_supplier_repo.NewCustomerSupplierRepository(dbConn)

	problematicContractRepo := problematic_repo.NewProblematicContractRepository(dbConn)
	problematicContractService := problematic_service.NewProblematicContractService(problematicContractRepo, customerSupplierRepo)

	contractDiffRepo := contract_diff_repo.NewContractDiffRepository(dbConn)
	contractDiffService := contract_diff.NewContractDiffService(contractDiffRepo, customerSupplierRepo)

	pairRepo := pair_repo.NewCustomerSupplierPairRepository(dbConn)
	pairService := pair_service.NewCustomerSupplierPairService(pairRepo, customerSupplierRepo)

	contractRepo := contract_repo.NewContractRepository(dbConn)
	contractService := contract.NewContractService(contractRepo)

	minioClient, err := adapter.NewMinioClient(&cfg.Minio)
	if err != nil {
		log.Fatalf("Error creating minio client: %v", err)
	}
	s3 := adapter.NewAdapter(minioClient)

	unloadExcelRepo := unload_excel_repo.NewUnloadExcelRepository(dbConn)
	unloadExcelSvc := unload_excel.NewUnloadExcelService(unloadExcelRepo, contractDiffService, pairService, problematicContractService, *contractService, s3, cfg.Minio)

	if !cfg.Cron.ProcessUnloadRequestsEnabled {
		log.Println("Cron job disabled: processing unload requests")
		return
	}

	log.Println("Cron job started: processing unload requests")

	if err := unloadExcelSvc.ProcessUnloadRequests(ctx); err != nil {
		log.Printf("Error processing unload requests: %v", err)
	}
}
