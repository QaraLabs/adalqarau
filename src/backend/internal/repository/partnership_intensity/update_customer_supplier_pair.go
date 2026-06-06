package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (r *Repository) UpdateCustomerSupplierPair(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "repository.Repository.UpdateCustomerSupplierPair"

	query := `
		WITH updated AS (
			UPDATE partnerships.partnership_intensity_years
			SET status = $1::integer,
				assigned_to = CASE
					WHEN $1::integer = $8::integer THEN COALESCE($9, $5)
					WHEN $1::integer = $10::integer THEN NULL
					ELSE assigned_to
				END,
				reason = CASE WHEN $1::integer = $10::integer THEN NULL ELSE COALESCE($7, reason) END
			WHERE id = $2
			RETURNING id
		),
		last_event AS (
			SELECT status, reason FROM indicator_events
			WHERE indicator = $3 AND indicator_id = $2
			ORDER BY id DESC LIMIT 1
		)
		INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
		SELECT $3, updated.id, $4::integer, $5, $6, $7 FROM updated
		WHERE NOT EXISTS (
			SELECT 1 FROM last_event
			WHERE last_event.status = $4::integer
			AND COALESCE(last_event.reason, '') = COALESCE($7, '')
		);
	`

	_, err := r.pool.Exec(ctx, query,
		int(updateRequest.Status),
		updateRequest.IndicatorID,
		updateRequest.Indicator,
		int(updateRequest.Status),
		updateRequest.Login,
		updateRequest.CreatedAt,
		updateRequest.Reason,
		int(common.InProgress),
		updateRequest.AssignedTo,
		int(common.InReview),
	)
	if err != nil {
		return fmt.Errorf(
			"%s: failed to update customer_supplier_pair and insert indicator_event: %w",
			op,
			err,
		)
	}

	return nil
}
