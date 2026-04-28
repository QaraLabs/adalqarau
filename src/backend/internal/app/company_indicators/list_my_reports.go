package company_indicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
)

func (impl *Implementation) ListMyCompanyReports(
	ctx context.Context,
	req *connect.Request[pb.ListMyCompanyReportsRequest],
) (*connect.Response[pb.ListMyCompanyReportsResponse], error) {
	resp, err := impl.svc.ListMyCompanyReports(ctx, req.Msg)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
