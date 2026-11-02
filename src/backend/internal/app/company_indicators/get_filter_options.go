package companyindicators

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.GetFilterOptionsRequest],
) (*connect.Response[pb.GetFilterOptionsResponse], error) {
	const op = "company_indicators.Implementation.GetFilterOptions"

	years, err := impl.svc.ListFilterYears(ctx)
	if err != nil {
		return nil, apperror.Internal(err, apperror.ReasonAvailableYearsFailed)
	}
	options, err := handlers.BuildFilterOptions(ctx, op, years, []string{})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.GetFilterOptionsResponse{Options: options}), nil
}
