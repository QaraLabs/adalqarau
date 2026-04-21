package company_indicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
)

func (i *Implementation) SearchCompanies(
	ctx context.Context,
	req *connect.Request[pb.SearchCompaniesRequest],
) (*connect.Response[pb.SearchCompaniesResponse], error) {
	return i.svc.SearchCompanies(ctx, req)
}
