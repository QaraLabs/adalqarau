package joint_bidders

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

func (s *Service) ProcessFrequentCobidders(ctx context.Context) error {
	const op = "joint_bidders.Service.ProcessFrequentCobidders"

	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	if processErr := s.repo.ProcessFrequentCobidders(
		ctx,
		cfg.FrequentCobiddersThreshold,
	); processErr != nil {
		return fmt.Errorf("%s: process frequent cobidders: %w", op, processErr)
	}

	return nil
}

// ProcessFrequentCobidders3 processes triples of suppliers that frequently bid together.
func (s *Service) ProcessFrequentCobidders3(ctx context.Context) error {
	const op = "joint_bidders.Service.ProcessFrequentCobidders3"

	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	if processErr := s.repo.ProcessFrequentCobidders3(
		ctx,
		cfg.FrequentCobiddersThreshold,
	); processErr != nil {
		return fmt.Errorf("%s: process frequent cobidders triples: %w", op, processErr)
	}

	return nil
}
