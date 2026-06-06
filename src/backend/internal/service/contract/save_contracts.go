package contract

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

func (s *Service) SaveContracts(
	ctx context.Context,
	cfg config.Config,
	contracts []contract.Contract,
) error {
	const op = "contract.Service.SaveContracts"

	businessCfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		businessCfg = serviceconfig.DefaultBusinessConfig()
	}

	filteredContracts := s.filterContracts(contracts)
	enrichedContracts := s.enrichRegionData(ctx, filteredContracts)
	updatedContracts := s.updateBins(enrichedContracts)

	if saveErr := s.saveContractsBatches(
		ctx,
		updatedContracts,
		businessCfg.SaveContractsBatchSize,
	); saveErr != nil {
		return fmt.Errorf("%s: %w", op, saveErr)
	}

	// Fetch and save tender participants for contracts with trdBuyId
	if fetchErr := s.fetchAndSaveTenderParticipants(ctx, cfg, updatedContracts); fetchErr != nil {
		// Log but don't fail - tender participants are supplementary data
		logger.Warn(ctx, "Failed to fetch tender participants",
			slog.String("operation", op), logger.WithError(fetchErr))
	}

	return nil
}

func (s *Service) filterContracts(contracts []contract.Contract) []contract.Contract {
	var filteredContracts []contract.Contract
	for _, c := range contracts {
		if s.shouldIncludeContract(c) {
			filteredContracts = append(filteredContracts, c)
		}
	}
	return filteredContracts
}

func (s *Service) shouldIncludeContract(contract contract.Contract) bool {
	// Only filter by valid supplier (not national company, not qvazi, not organizer).
	// Sum threshold is now applied at indicator level, not at collection level.
	return contract.Supplier.MarkNationalCompany == 0 &&
		contract.Supplier.Qvazi == 0 &&
		contract.Supplier.Organizer == 0
}

func (s *Service) saveContractsBatches(
	ctx context.Context,
	contracts []contract.Contract,
	batchSize int,
) error {
	totalContracts := len(contracts)

	for start := 0; start < totalContracts; start += batchSize {
		end := start + batchSize
		if end > totalContracts {
			end = totalContracts
		}

		if err := s.saveContractBatch(ctx, contracts[start:end]); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) saveContractBatch(ctx context.Context, contractBatch []contract.Contract) error {
	// Use transaction to ensure data consistency across multiple inserts
	return s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		// Insert contracts first
		if err := s.repo.InsertContractsTx(ctx, tx, contractBatch); err != nil {
			return fmt.Errorf("insert contracts batch: %w", err)
		}

		var companies []company.Company

		for _, batch := range contractBatch {
			if err := s.saveContractDetailsTx(ctx, tx, batch); err != nil {
				return err
			}
			companies = append(companies, batch.Customer, batch.Supplier)
		}

		if err := s.repo.InsertCompaniesTx(ctx, tx, companies); err != nil {
			return fmt.Errorf("insert companies: %w", err)
		}

		return nil
	})
}

// saveContractDetailsTx saves contract details within an existing transaction.
func (s *Service) saveContractDetailsTx(
	ctx context.Context,
	tx pgx.Tx,
	contract contract.Contract,
) error {
	if err := s.saveContractActsTx(ctx, tx, contract); err != nil {
		return err
	}

	if err := s.saveContractPaymentsTx(ctx, tx, contract); err != nil {
		return err
	}

	return s.saveContractPlansTx(ctx, tx, contract)
}

func (s *Service) saveContractActsTx(
	ctx context.Context,
	tx pgx.Tx,
	contract contract.Contract,
) error {
	for _, act := range contract.Acts {
		if err := s.repo.InsertActTx(ctx, tx, contract.ID, act); err != nil {
			return fmt.Errorf("insert act for contract %d: %w", contract.ID, err)
		}
	}
	return nil
}

func (s *Service) saveContractPaymentsTx(
	ctx context.Context,
	tx pgx.Tx,
	contract contract.Contract,
) error {
	for _, payment := range contract.ContractPayments {
		if err := s.repo.InsertContractPaymentTx(ctx, tx, contract.ID, payment); err != nil {
			return fmt.Errorf("insert payment for contract %d: %w", contract.ID, err)
		}
	}
	return nil
}

func (s *Service) saveContractPlansTx(
	ctx context.Context,
	tx pgx.Tx,
	contract contract.Contract,
) error {
	for _, unit := range contract.ContractUnits {
		if unit.Plans != nil {
			plan := *unit.Plans
			plan.Sanitize()
			if err := s.repo.InsertContractPlanTx(ctx, tx, contract.ID, plan); err != nil {
				return fmt.Errorf(
					"insert contract plan for contract %d: %w",
					contract.ID,
					err,
				)
			}
		}
	}
	return nil
}

func (s *Service) enrichRegionData(
	ctx context.Context,
	contracts []contract.Contract,
) []contract.Contract {
	regionMap := s.buildRegionMap(ctx)
	if regionMap == nil {
		return contracts
	}

	for i, c := range contracts {
		contracts[i].RegionID = s.determineRegionID(c.CustomerLegalAddress, regionMap)
	}

	return contracts
}

func (s *Service) buildRegionMap(ctx context.Context) map[string]int32 {
	regions, err := s.repo.GetAllRegions(ctx)
	if err != nil {
		logger.Warn(ctx, "Failed to fetch regions", logger.WithError(err))
		return nil
	}

	return s.buildSaveContractRegionMap(regions)
}

func (s *Service) determineRegionID(address string, regionMap map[string]int32) int32 {
	normalizedAddress := normalizeRegionAlias(address)
	if normalizedAddress == "" {
		return 0
	}

	for _, part := range splitAddressParts(address) {
		if regionID, exists := regionMap[part]; exists {
			return regionID
		}
	}

	if isNumeric(normalizedAddress) {
		if regionID, exists := regionMap[normalizedAddress]; exists {
			return regionID
		}
		return 0
	}

	return findRegionIDInAddress(normalizedAddress, regionMap)
}

func isNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (s *Service) updateBins(contracts []contract.Contract) []contract.Contract {
	for i := range contracts {
		contracts[i].Customer.BIN = resolveBIN(
			strings.TrimSpace(contracts[i].Customer.BIN),
			strings.TrimSpace(contracts[i].CustomerBIN),
			strings.TrimSpace(contracts[i].Customer.IIN),
			strings.TrimSpace(contracts[i].Customer.INN),
			strings.TrimSpace(contracts[i].Customer.UNP),
		)

		contracts[i].Supplier.BIN = resolveBIN(
			strings.TrimSpace(contracts[i].Supplier.BIN),
			strings.TrimSpace(contracts[i].SupplierBIN),
			strings.TrimSpace(contracts[i].Supplier.IIN),
			strings.TrimSpace(contracts[i].Supplier.INN),
			strings.TrimSpace(contracts[i].Supplier.UNP),
		)
	}
	return contracts
}

func resolveBIN(bin, binFallback, iin, inn, unp string) string {
	if bin != "" {
		return bin
	}
	if binFallback != "" {
		return binFallback
	}
	if iin == "" {
		if inn == "" {
			inn = unp
		}
		iin = inn
	}
	return iin
}
