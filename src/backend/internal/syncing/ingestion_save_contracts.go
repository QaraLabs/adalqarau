package syncing

import (
	"context"
	"fmt"

	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (s *IngestionService) SaveContracts(ctx context.Context, contracts []contractmodel.Contract) error {
	const op = "contract.Service.SaveContracts"

	filteredContracts := make([]contractmodel.Contract, 0, len(contracts))
	for _, item := range contracts {
		if item.Supplier.MarkNationalCompany == 0 && item.Supplier.Qvazi == 0 && item.Supplier.Organizer == 0 {
			filteredContracts = append(filteredContracts, item)
		}
	}

	resolved, err := s.repository.Resolve(ctx, filteredContracts)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = s.markedIngestion(ctx, func() error { return s.facts.IngestContracts(ctx, resolved) }); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// markedIngestion runs a write to the fact store between two ingestion marks.
func (s *IngestionService) markedIngestion(ctx context.Context, write func() error) error {
	if err := s.repository.MarkIngestion(ctx); err != nil {
		return err
	}
	if err := write(); err != nil {
		return err
	}
	return s.repository.MarkIngestion(ctx)
}
