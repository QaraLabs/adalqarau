package minimal_dumping_contracts

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/common"
)

func (r *Repository) UpdateMinimalDumpingContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	query := `
		UPDATE minimal_dumping_contracts
		SET status = $1, reason = $2
		WHERE id = $3
	`

	result, err := r.pool.Exec(
		ctx,
		query,
		updateRequest.Status,
		updateRequest.Reason,
		updateRequest.IndicatorID,
	)
	if err != nil {
		return fmt.Errorf("failed to update minimal dumping contract: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf(
			"minimal dumping contract with ID %d not found",
			updateRequest.IndicatorID,
		)
	}

	return nil
}
