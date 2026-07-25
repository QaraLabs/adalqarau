package jointbidders

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

// UpdateFrequentCobidder updates the status and reason for a frequent co-bidder group.
func (r *Repository) Update(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "joint_bidders.Service.UpdateFrequentCobidder"

	switch updateRequest.ParticipantCount {
	case 0, common.ParticipantCountPairs:
		if err := r.queries.UpdateJointBiddersPairStatus(
			ctx,
			buildUpdateJointBiddersPairStatusParams(ctx, updateRequest),
		); err != nil {
			return fmt.Errorf("%s: update pairs: %w", op, err)
		}
	case common.ParticipantCountTriples:
		if err := r.queries.UpdateJointBiddersTripleStatus(
			ctx,
			buildUpdateJointBiddersTripleStatusParams(ctx, updateRequest),
		); err != nil {
			return fmt.Errorf("%s: update triples: %w", op, err)
		}
	default:
		return fmt.Errorf(
			"%s: unsupported participant count %d",
			op,
			updateRequest.ParticipantCount,
		)
	}

	return nil
}
func buildUpdateJointBiddersPairStatusParams(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) db.UpdateJointBiddersPairStatusParams {
	return db.UpdateJointBiddersPairStatusParams{
		Status:           int32(updateRequest.Status),
		InReviewStatus:   int32(common.InReview),
		Reason:           updateRequest.Reason,
		InProgressStatus: int32(common.InProgress),
		AssignedTo:       updateRequest.AssignedTo,
		Login:            updateRequest.Login,
		ID:               updateRequest.IndicatorID,
		Indicator:        int32(updateRequest.Indicator),
		CreatedAt:        timestamptz(updateRequest.CreatedAt),
		E2eRunID:         context_info.E2ERunIDPtr(ctx),
	}
}

func buildUpdateJointBiddersTripleStatusParams(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) db.UpdateJointBiddersTripleStatusParams {
	return db.UpdateJointBiddersTripleStatusParams{
		Status:           int32(updateRequest.Status),
		InReviewStatus:   int32(common.InReview),
		Reason:           updateRequest.Reason,
		InProgressStatus: int32(common.InProgress),
		AssignedTo:       updateRequest.AssignedTo,
		Login:            updateRequest.Login,
		ID:               updateRequest.IndicatorID,
		Indicator:        int32(updateRequest.Indicator),
		CreatedAt:        timestamptz(updateRequest.CreatedAt),
		E2eRunID:         context_info.E2ERunIDPtr(ctx),
	}
}
