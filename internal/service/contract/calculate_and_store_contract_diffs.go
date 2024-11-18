package contract

import (
	"context"

	"github.com/RomanVassilchenko/DACA/config"
)

func (s *Service) CalculateAndStoreContractDiffs(ctx context.Context, cfg config.Config) error {
	threshold := cfg.Cron.ContractDiffPercentageThreshold
	return s.repo.CalculateAndStoreContractDiffs(ctx, threshold)
}
