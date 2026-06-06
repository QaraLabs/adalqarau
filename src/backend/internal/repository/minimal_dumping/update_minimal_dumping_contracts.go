package minimal_dumping

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (r *Repository) UpdateMinimalDumpingContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "minimal_dumping.Repository.UpdateMinimalDumpingContract"

	query := `
		WITH updated AS (
			UPDATE indicators.minimal_dumping
			SET status = $1::integer,
				reason = CASE WHEN $1::integer = $8::integer THEN NULL ELSE COALESCE($2, reason) END,
				assigned_to = CASE
					WHEN $1::integer = $7::integer THEN COALESCE($9, $5)
					WHEN $1::integer = $8::integer THEN NULL
					ELSE assigned_to
				END
			WHERE id = $3
			RETURNING id
		),
		last_event AS (
			SELECT status, reason FROM indicator_events
			WHERE indicator = $4 AND indicator_id = $3
			ORDER BY id DESC LIMIT 1
		)
		INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
		SELECT $4, updated.id, $1::integer, $5, $6, $2 FROM updated
		WHERE NOT EXISTS (
			SELECT 1 FROM last_event
			WHERE last_event.status = $1::integer
			AND COALESCE(last_event.reason, '') = COALESCE($2, '')
		);
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		int(updateRequest.Status),
		updateRequest.Reason,
		updateRequest.IndicatorID,
		updateRequest.Indicator,
		updateRequest.Login,
		updateRequest.CreatedAt,
		int(common.InProgress),
		int(common.InReview),
		updateRequest.AssignedTo,
	)
	if err != nil {
		return fmt.Errorf("%s: failed to update minimal dumping contract: %w", op, err)
	}

	return nil
}
