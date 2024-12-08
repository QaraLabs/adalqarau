package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
)

func (s *Service) ProcessContractDiffs(ctx context.Context, cfg config.Config) error {
	threshold := cfg.Cron.ContractDiffPercentageThreshold
	return s.repo.ProcessContractDiffs(ctx, threshold)
}
