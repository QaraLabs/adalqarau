package joint_bidders

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

// UpdateFrequentCobidder updates the status and reason for a frequent co-bidder group.
// The table is selected based on updateRequest.ParticipantCount (2, 3, or 4).
func (r *Repository) UpdateFrequentCobidder(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "joint_bidders.Repository.UpdateFrequentCobidder"

	// Select table based on participant count
	tableName := "partnerships.joint_bidders_2_years"
	if updateRequest.ParticipantCount == common.ParticipantCountTriples {
		tableName = "partnerships.joint_bidders_3_years"
	} else if updateRequest.ParticipantCount == common.ParticipantCountQuadruples {
		tableName = "partnerships.joint_bidders_4_years"
	}

	query := fmt.Sprintf(`
		WITH updated AS (
			UPDATE %s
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
		),
		last_event AS (
			SELECT status, reason FROM indicator_events
			WHERE indicator = $4 AND indicator_id = $3
			ORDER BY id DESC LIMIT 1
		)
		INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
		SELECT $4, updated.id, $5::integer, $6, $7, $8 FROM updated
		WHERE NOT EXISTS (
			SELECT 1 FROM last_event
			WHERE last_event.status = $5::integer
			AND COALESCE(last_event.reason, '') = COALESCE($8, '')
		);
	`, tableName)

	_, err := r.pool.Exec(ctx, query,
		int(updateRequest.Status),
		updateRequest.Reason,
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
		return fmt.Errorf("%s: failed to update %s: %w", op, tableName, err)
	}

	return nil
}
