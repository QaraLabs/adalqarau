package companyindicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetCompanyIndicatorsSummary(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyIndicatorsSummaryRequest],
) (*connect.Response[pb.GetCompanyIndicatorsSummaryResponse], error) {
	const op = "company_indicators.Implementation.GetCompanyIndicatorsSummary"

	resp, err := impl.svc.GetCompanyIndicatorsSummary(ctx, req.Msg)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить сводку по компании",
			human_error.Internal,
		)
	}
	return connect.NewResponse(resp), nil
}
