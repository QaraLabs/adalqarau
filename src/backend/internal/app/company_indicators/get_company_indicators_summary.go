package company_indicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
)

func (impl *Implementation) GetCompanyIndicatorsSummary(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyIndicatorsSummaryRequest],
) (*connect.Response[pb.GetCompanyIndicatorsSummaryResponse], error) {
	resp, err := impl.svc.GetCompanyIndicatorsSummary(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}
