package suspiciouscontracts

import (
	"context"
	"fmt"
)

func (r *Repository) CaptureRecalculationGeneration(ctx context.Context) (int64, error) {
	const op = "suspicious_contracts.Repository.CaptureRecalculationGeneration"

	generation, err := r.queries.GetSuspiciousRecalculationGeneration(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return generation, nil
}

func (r *Repository) CompleteRecalculationGeneration(
	ctx context.Context,
	generation int64,
) error {
	const op = "suspicious_contracts.Repository.CompleteRecalculationGeneration"

	if err := r.queries.CompleteSuspiciousRecalculationGeneration(ctx, generation); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
