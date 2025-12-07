package frequent_cobidders

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
)

func (s *Service) ProcessFrequentCobidders(ctx context.Context) error {
	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	if processErr := s.repo.ProcessFrequentCobidders(ctx, cfg.FrequentCobiddersThreshold); processErr != nil {
		return fmt.Errorf("process frequent cobidders: %w", processErr)
	}

	return nil
}
