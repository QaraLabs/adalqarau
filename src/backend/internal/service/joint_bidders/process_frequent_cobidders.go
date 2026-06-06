package joint_bidders

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

func (s *Service) ProcessFrequentCobidders(ctx context.Context) error {
	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	if processErr := s.repo.ProcessFrequentCobidders(
		ctx,
		cfg.FrequentCobiddersThreshold,
	); processErr != nil {
		return fmt.Errorf("process frequent cobidders: %w", processErr)
	}

	return nil
}

// ProcessFrequentCobidders3 processes triples of suppliers that frequently bid together.
func (s *Service) ProcessFrequentCobidders3(ctx context.Context) error {
	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	if processErr := s.repo.ProcessFrequentCobidders3(
		ctx,
		cfg.FrequentCobiddersThreshold,
	); processErr != nil {
		return fmt.Errorf("process frequent cobidders triples: %w", processErr)
	}

	return nil
}
