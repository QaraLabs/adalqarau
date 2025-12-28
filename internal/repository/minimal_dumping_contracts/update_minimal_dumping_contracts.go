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
		SET status = $1::integer,
			reason = CASE WHEN $1::integer = $7::integer THEN NULL ELSE COALESCE($2, reason) END,
			assigned_to = CASE
				WHEN $1::integer = $4::integer THEN COALESCE($6, $5)
				WHEN $1::integer = $7::integer THEN NULL
				ELSE assigned_to
			END
		WHERE id = $3
	`

	result, err := r.pool.Exec(
		ctx,
		query,
		updateRequest.Status,
		updateRequest.Reason,
		updateRequest.IndicatorID,
		common.InProgress,
		updateRequest.Login,
		updateRequest.AssignedTo,
		common.InReview,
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
