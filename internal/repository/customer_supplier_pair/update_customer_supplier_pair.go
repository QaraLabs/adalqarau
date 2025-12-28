package repository

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/common"
)

func (r *Repository) UpdateCustomerSupplierPair(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	query := `
		WITH updated AS (
			UPDATE customer_supplier_pairs
			SET status = $1::integer,
				assigned_to = CASE
					WHEN $1::integer = $8::integer THEN COALESCE($9, $5)
					WHEN $1::integer = $10::integer THEN NULL
					ELSE assigned_to
				END,
				reason = CASE WHEN $1::integer = $10::integer THEN NULL ELSE COALESCE($7, reason) END
			WHERE id = $2
			RETURNING id
		)
		INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
		SELECT $3, id, $4::integer, $5, $6, $7 FROM updated;
	`

	_, err := r.pool.Exec(ctx, query,
		updateRequest.Status,
		updateRequest.IndicatorID,
		updateRequest.Indicator,
		updateRequest.Status,
		updateRequest.Login,
		updateRequest.CreatedAt,
		updateRequest.Reason,
		common.InProgress,
		updateRequest.AssignedTo,
		common.InReview,
	)
	if err != nil {
		return fmt.Errorf(
			"failed to update customer_supplier_pair and insert indicator_event: %w",
			err,
		)
	}

	return nil
}
