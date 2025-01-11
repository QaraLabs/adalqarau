package contract

import (
	"context"
	"fmt"
	"strings"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) SaveContracts(ctx context.Context, cfg config.Config, contracts []models.Contract) error {
	batchSize := cfg.Cron.SaveContractsBatchSize

	sum := cfg.Cron.ContractSumThreshold
	var filteredContracts []models.Contract
	for _, contract := range contracts {
		if (contract.ContractSum >= sum || contract.FaktSum >= sum) && (contract.Supplier.MarkNationalCompany == 0 && contract.Supplier.Qvazi == 0 && contract.Supplier.Organizer == 0) {
			filteredContracts = append(filteredContracts, contract)
		}
	}
	contracts = filteredContracts
	totalContracts := len(contracts)

	contracts = s.enrichRegionData(ctx, contracts)

	for start := 0; start < totalContracts; start += batchSize {
		end := start + batchSize
		if end > totalContracts {
			end = totalContracts
		}
		contractBatch := contracts[start:end]

		if err := s.repo.InsertContracts(ctx, contractBatch); err != nil {
			return fmt.Errorf("failed to insert contracts batch: %w", err)
		}

		var suppliers []models.Supplier
		var customers []models.Customer

		for _, contract := range contractBatch {
			for _, act := range contract.Acts {
				if err := s.repo.InsertAct(ctx, contract.ID, act); err != nil {
					return fmt.Errorf("failed to insert act for contract %d: %w", contract.ID, err)
				}
			}

			for _, payment := range contract.ContractPayments {
				if err := s.repo.InsertContractPayment(ctx, contract.ID, payment); err != nil {
					return fmt.Errorf("failed to insert payment for contract %d: %w", contract.ID, err)
				}
			}
			customers = append(customers, contract.Customer)
			suppliers = append(suppliers, contract.Supplier)
		}

		err := s.repo.InsertSuppliers(ctx, suppliers)
		if err != nil {
			return fmt.Errorf("failed to insert suppliers: %w", err)
		}

		err = s.repo.InsertCustomers(ctx, customers)
		if err != nil {
			return fmt.Errorf("failed to insert customers: %w", err)
		}
	}

	return nil
}

func (s Service) enrichRegionData(ctx context.Context, contracts []models.Contract) []models.Contract {
	regions, err := s.repo.GetAllRegions(ctx)
	if err != nil {
		fmt.Printf("failed to fetch regions: %v\n", err)
		return contracts
	}

	regionMap := make(map[string]int32)
	for _, region := range regions {
		for _, name := range region.Values {
			regionMap[name] = region.RegionID
		}
	}

	for i, contract := range contracts {
		address := contract.CustomerLegalAddress
		if address == "" {
			contracts[i].RegionID = 0
			continue
		}

		parts := strings.Split(address, ",")
		var regionName string
		if len(parts) > 1 && parts[0] == "Казахстан" {
			regionName = strings.TrimSpace(parts[1])
		} else {
			regionName = strings.TrimSpace(parts[0])
		}

		if regionID, exists := regionMap[regionName]; exists {
			contracts[i].RegionID = regionID
		} else {
			contracts[i].RegionID = 0
		}
	}

	return contracts
}
