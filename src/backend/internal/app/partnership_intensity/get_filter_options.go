package partnershipintensity

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.PartnershipIntensityServiceGetFilterOptionsRequest],
) (*connect.Response[pb.PartnershipIntensityServiceGetFilterOptionsResponse], error) {
	const op = "partnership_intensity.Implementation.GetFilterOptions"

	years, err := impl.svc.GetAvailableYears(ctx)
	if err != nil {
		return nil, apperror.Internal(err, apperror.ReasonAvailableYearsFailed)
	}
	options, err := handlers.BuildFilterOptions(ctx, op, years, []string{})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.PartnershipIntensityServiceGetFilterOptionsResponse{Options: options}), nil
}
