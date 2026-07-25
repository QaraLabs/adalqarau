package partnershipintensity

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func (r *Repository) Update(ctx context.Context, req common.UpdateRequest) error {
	const op = "service.Service.Update"

	err := r.queries.UpdatePartnershipIntensityStatus(
		ctx,
		db.UpdatePartnershipIntensityStatusParams{
			Status:      int32(req.Status),
			ID:          req.IndicatorID,
			Indicator:   int32(req.Indicator),
			EventStatus: int32(req.Status),
			Login:       req.Login,
			CreatedAt:   timestamptz(req.CreatedAt),
			Reason:      req.Reason,
			InProgress:  int32(common.InProgress),
			AssignedTo:  req.AssignedTo,
			InReview:    int32(common.InReview),
			E2eRunID:    context_info.E2ERunIDPtr(ctx),
		},
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
