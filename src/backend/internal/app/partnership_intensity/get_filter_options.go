package partnershipintensity

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.PartnershipIntensityServiceGetFilterOptionsRequest],
) (*connect.Response[pb.PartnershipIntensityServiceGetFilterOptionsResponse], error) {
	const op = "partnership_intensity.Implementation.GetFilterOptions"

	years, err := impl.svc.GetAvailableYears(ctx)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить доступные годы")
	}
	options, err := handlers.BuildFilterOptions(ctx, op, years, []string{})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.PartnershipIntensityServiceGetFilterOptionsResponse{Options: options}), nil
}
