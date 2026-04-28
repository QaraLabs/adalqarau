package company_indicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
)

func (impl *Implementation) GetCompanyIndicators(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyIndicatorsRequest],
) (*connect.Response[pb.GetCompanyIndicatorsResponse], error) {
	resp, err := impl.svc.GetCompanyIndicators(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}
