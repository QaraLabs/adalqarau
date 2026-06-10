package companyindicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetCompanyIndicators(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyIndicatorsRequest],
) (*connect.Response[pb.GetCompanyIndicatorsResponse], error) {
	const op = "company_indicators.Implementation.GetCompanyIndicators"

	resp, err := impl.svc.GetCompanyIndicators(ctx, req.Msg)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить индикаторы компании",
			human_error.Internal,
		)
	}
	return connect.NewResponse(resp), nil
}
