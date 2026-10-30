package contract

import (
	"context"
	"fmt"

	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (s *Service) SaveContracts(ctx context.Context, contracts []contractmodel.Contract) error {
	const op = "contract.Service.SaveContracts"

	businessCfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	filteredContracts := make([]contractmodel.Contract, 0, len(contracts))
	for _, item := range contracts {
		if item.Supplier.MarkNationalCompany == 0 && item.Supplier.Qvazi == 0 && item.Supplier.Organizer == 0 {
			filteredContracts = append(filteredContracts, item)
		}
	}

	stored, err := s.repository.Save(ctx, filteredContracts, businessCfg.SaveContractsBatchSize)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if s.mirror != nil {
		if err = s.mirror.IngestContracts(ctx, stored); err != nil {
			return fmt.Errorf("%s: mirror: %w", op, err)
		}
	}
	return nil
}
