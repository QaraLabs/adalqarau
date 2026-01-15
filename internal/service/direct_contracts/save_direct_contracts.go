package direct_contracts

import (
	"context"
	"fmt"
	"strings"

	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

func (s *Service) SaveDirectContracts(
	ctx context.Context,
	contracts []contract.Contract,
) error {
	businessCfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		businessCfg = serviceconfig.DefaultBusinessConfig()
	}

	filteredContracts, err := s.excludeExistingContracts(ctx, contracts)
	if err != nil {
		return err
	}
	filteredContracts = s.filterContracts(filteredContracts)
	enrichedContracts := s.enrichRegionData(ctx, filteredContracts)
	updatedContracts := s.updateBins(enrichedContracts)

	if len(updatedContracts) == 0 {
		return nil
	}

	return s.saveContractsBatches(ctx, updatedContracts, businessCfg.SaveContractsBatchSize)
}

func (s *Service) filterContracts(contracts []contract.Contract) []contract.Contract {
	filtered := make([]contract.Contract, 0, len(contracts))
	for _, c := range contracts {
		if s.shouldIncludeContract(c) {
			filtered = append(filtered, c)
		}
	}
	return filtered
}

func (s *Service) shouldIncludeContract(c contract.Contract) bool {
	if c.ID <= 0 {
		return false
	}

	if !s.isAllowedTradeMethod(c) {
		return false
	}

	if !isWithinSumRange(c.ContractSum, c.FaktSum, directContractsMaxSum) {
		return false
	}

	isValidSupplier := c.Supplier.MarkNationalCompany == 0 &&
		c.Supplier.Qvazi == 0 &&
		c.Supplier.Organizer == 0

	return isValidSupplier
}

func (s *Service) isAllowedTradeMethod(c contract.Contract) bool {
	tradeName := strings.TrimSpace(c.FaktTradeMethods.NameRu)
	if tradeName == "" {
		return false
	}

	switch tradeName {
	case "\u0418\u0437 \u043e\u0434\u043d\u043e\u0433\u043e \u0438\u0441\u0442\u043e\u0447\u043d\u0438\u043a\u0430 \u043f\u0443\u0442\u0435\u043c \u043f\u0440\u044f\u043c\u043e\u0433\u043e \u0437\u0430\u043a\u043b\u044e\u0447\u0435\u043d\u0438\u044f \u0434\u043e\u0433\u043e\u0432\u043e\u0440\u0430",
		"\u0418\u0437 \u043e\u0434\u043d\u043e\u0433\u043e \u0438\u0441\u0442\u043e\u0447\u043d\u0438\u043a\u0430 \u043f\u0443\u0442\u0435\u043c \u043f\u0440\u044f\u043c\u043e\u0433\u043e \u0437\u0430\u043a\u043b\u044e\u0447\u0435\u043d\u0438\u044f \u0434\u043e\u0433\u043e\u0432\u043e\u0440\u0430 (\u043d\u0435 \u0413\u0417)",
		"\u0418\u0437 \u043e\u0434\u043d\u043e\u0433\u043e \u0438\u0441\u0442\u043e\u0447\u043d\u0438\u043a\u0430 \u043f\u0443\u0442\u0435\u043c \u043f\u0440\u044f\u043c\u043e\u0433\u043e \u0437\u0430\u043a\u043b\u044e\u0447\u0435\u043d\u0438\u044f \u0434\u043e\u0433\u043e\u0432\u043e\u0440\u0430 \u043f\u043e \u043f\u0438\u0442\u0430\u043d\u0438\u044e \u043e\u0431\u0443\u0447\u0430\u044e\u0449\u0438\u0445\u0441\u044f":
		return true
	default:
		return false
	}
}

func isWithinSumRange(contractSum, faktSum, maxSum float64) bool {
	maxVal := contractSum
	if faktSum > maxVal {
		maxVal = faktSum
	}
	return maxVal <= maxSum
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
	return s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		if err := s.repo.InsertDirectContractsTx(ctx, tx, contractBatch); err != nil {
			return fmt.Errorf("failed to insert direct contracts batch: %w", err)
		}

		var companies []company.Company
		for _, batch := range contractBatch {
			if err := s.saveContractDetailsTx(ctx, tx, batch); err != nil {
				return err
			}
			companies = append(companies, batch.Customer, batch.Supplier)
		}

		if err := s.repo.InsertCompaniesTx(ctx, tx, companies); err != nil {
			return fmt.Errorf("failed to insert companies: %w", err)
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
			return fmt.Errorf("failed to insert act for contract %d: %w", contract.ID, err)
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
			return fmt.Errorf("failed to insert payment for contract %d: %w", contract.ID, err)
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
			if err := s.repo.InsertContractPlanTx(ctx, tx, contract.ID, *unit.Plans); err != nil {
				return fmt.Errorf(
					"failed to insert contract plan for contract %d: %w",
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

	regionMap := make(map[string]int32)
	for _, region := range regions {
		for _, name := range region.Values {
			regionMap[name] = region.RegionID
		}
	}
	return regionMap
}

func (s *Service) determineRegionID(address string, regionMap map[string]int32) int32 {
	address = strings.TrimSpace(address)
	if address == "" || isNumeric(address) {
		return 0
	}

	firstValidPart := s.extractFirstValidPart(address)
	if firstValidPart == "" {
		return 0
	}

	regionName := s.buildRegionName(firstValidPart)
	if regionID, exists := regionMap[regionName]; exists {
		return regionID
	}

	return 0
}

func (s *Service) extractFirstValidPart(address string) string {
	parts := strings.Split(address, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "\u041a\u0430\u0437\u0430\u0445\u0441\u0442\u0430\u043d" && !isNumeric(part) && part != "" {
			return part
		}
	}
	return ""
}

func (s *Service) buildRegionName(firstValidPart string) string {
	words := strings.Fields(firstValidPart)
	var regionWords []string

	for j := 0; j < len(words); j++ {
		word := words[j]
		if word == "\u041a\u0430\u0437\u0430\u0445\u0441\u0442\u0430\u043d" || isNumeric(word) {
			continue
		}
		if len(word) < 3 && j+1 < len(words) {
			word = word + " " + words[j+1]
			j++
		}
		regionWords = append(regionWords, word)
	}

	if len(regionWords) > 0 {
		return strings.Join(regionWords, " ")
	}
	return ""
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

func (s *Service) excludeExistingContracts(
	ctx context.Context,
	contracts []contract.Contract,
) ([]contract.Contract, error) {
	ids := make([]int64, 0, len(contracts))
	for _, c := range contracts {
		ids = append(ids, c.ID)
	}

	existing, err := s.repo.GetExistingContractIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch existing contract IDs: %w", err)
	}

	if len(existing) == 0 {
		return contracts, nil
	}

	filtered := make([]contract.Contract, 0, len(contracts))
	for _, c := range contracts {
		if _, found := existing[c.ID]; found {
			continue
		}
		filtered = append(filtered, c)
	}

	return filtered, nil
}
