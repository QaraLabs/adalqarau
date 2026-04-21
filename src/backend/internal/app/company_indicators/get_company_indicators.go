package company_indicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
)

func (i *Implementation) GetCompanyIndicators(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyIndicatorsRequest],
) (*connect.Response[pb.GetCompanyIndicatorsResponse], error) {
	resp, err := i.svc.GetCompanyIndicators(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}
