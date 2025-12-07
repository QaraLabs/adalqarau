package contract_diff

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
)

func (s *Service) ProcessContractDiffs(ctx context.Context) error {
	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	if processErr := s.repo.ProcessContractDiffs(ctx, cfg.ContractDiffPercentageThreshold); processErr != nil {
		return fmt.Errorf("process contract diffs: %w", processErr)
	}

	return nil
}
