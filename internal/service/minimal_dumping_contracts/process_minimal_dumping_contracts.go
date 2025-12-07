package minimal_dumping_contracts

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
)

func (s *Service) ProcessMinimalDumpingContracts(ctx context.Context) error {
	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	if processErr := s.repo.ProcessMinimalDumpingContracts(ctx, cfg.MinimalDumpingPercentageThreshold); processErr != nil {
		return fmt.Errorf("process minimal dumping contracts: %w", processErr)
	}

	return nil
}
