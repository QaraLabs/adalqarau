package frequent_cobidders

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/common"
)

// UpdateFrequentCobidder updates the status and reason for a frequent co-bidder pair.
func (r *Repository) UpdateFrequentCobidder(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "Repository.UpdateFrequentCobidder"

	query := `
		WITH updated AS (
			UPDATE frequent_cobidders
			SET status = $1::integer,
				reason = CASE WHEN $1::integer = $11::integer THEN NULL ELSE COALESCE($2, reason) END,
				assigned_to = CASE
					WHEN $1::integer = $9::integer THEN COALESCE($10, $6)
					WHEN $1::integer = $11::integer THEN NULL
					ELSE assigned_to
				END,
				updated_at = CURRENT_TIMESTAMP
			WHERE id = $3
			RETURNING id
		)
		INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
		SELECT $4, id, $5::integer, $6, $7, $8 FROM updated;
	`

	_, err := r.pool.Exec(ctx, query,
		updateRequest.Status,
		updateRequest.Reason,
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
		return fmt.Errorf("%s: failed to update frequent_cobidder: %w", op, err)
	}

	return nil
}
