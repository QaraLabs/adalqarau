package contractfragmentation

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

func isDefaultContractFragmentationList(filter export.GetIndicatorFilter) bool {
	return !filter.IsFetchAll &&
		filter.Status != 0 &&
		filter.Year != 0 &&
		filter.FaktTradeMethod == "" &&
		filter.TruCode == "" &&
		filter.SearchText.IsEmpty() &&
		len(filter.SortCriteria) == 2 &&
		strings.Contains(filter.SortCriteria[0], "cf.has_invalid_bins") &&
		strings.Contains(filter.SortCriteria[1], "cf.total_sum")
}

func (s *Service) GetContractFragmentations(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, int, error) {
	const op = "contract_fragmentation.Service.GetContractFragmentations"

	if isDefaultContractFragmentationList(filter) {
		items, total, err := s.getDefaultContractFragmentations(ctx, filter)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}
		items, err = s.EnrichContractFragmentations(ctx, items)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}
		return items, total, nil
	}

	items, err := s.getContractFragmentations(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	totalCount, err := s.getTotalContractFragmentationsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	items, err = s.EnrichContractFragmentations(ctx, items)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	if len(items) > 0 {
		ids := make([]int64, 0, len(items))
		for _, item := range items {
			ids = append(ids, item.ID)
		}

		contractsByID, contractsErr := s.getContractFragmentationContracts(
			ctx,
			ids,
			serviceconfig.DefaultContractFragmentationMinSum,
			serviceconfig.DefaultContractFragmentationMaxSum,
		)
		if contractsErr != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, contractsErr)
		}

		for i := range items {
			items[i].Contracts = contractsByID[items[i].ID]
		}
	}

	return items, int(totalCount), nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "contract_fragmentation.Service.GetAvailableYears"

	years, err := s.getAvailableYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (s *Service) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "contract_fragmentation.Service.GetAvailableFaktTradeMethods"

	methods, err := s.getAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return methods, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "contract_fragmentation.Service.GetLastUpdatedAt"

	lastUpdatedAt, err := s.getLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lastUpdatedAt, nil
}

func (s *Service) EnrichContractFragmentations(
	ctx context.Context,
	items []analysis.ContractFragmentation,
) ([]analysis.ContractFragmentation, error) {
	const op = "contract_fragmentation.Service.EnrichContractFragmentations"

	if len(items) == 0 {
		return items, nil
	}
	if s.customerSupplierRepository == nil {
		return items, nil
	}

	binSet := make(map[string]struct{})
	for _, item := range items {
		if item.SupplierBIN != "" {
			binSet[item.SupplierBIN] = struct{}{}
		}
		if item.CustomerBIN != "" {
			binSet[item.CustomerBIN] = struct{}{}
		}
	}

	bins := make([]string, 0, len(binSet))
	for bin := range binSet {
		bins = append(bins, bin)
	}

	companies := map[string]*company.Company{}
	if len(bins) > 0 {
		var err error
		companies, err = s.customerSupplierRepository.GetCompaniesByBINs(ctx, bins)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	for i, item := range items {
		if supplier, exists := companies[item.SupplierBIN]; exists {
			items[i].Supplier = *supplier
		} else if item.SupplierBIN != "" {
			items[i].Supplier = company.Company{BIN: item.SupplierBIN}
		}
		if customer, exists := companies[item.CustomerBIN]; exists {
			items[i].Customer = *customer
		} else if item.CustomerBIN != "" {
			items[i].Customer = company.Company{BIN: item.CustomerBIN}
		}
	}

	return items, nil
}
