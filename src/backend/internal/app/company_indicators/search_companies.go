package company_indicators

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
)

func (impl *Implementation) SearchCompanies(
	ctx context.Context,
	req *connect.Request[pb.SearchCompaniesRequest],
) (*connect.Response[pb.SearchCompaniesResponse], error) {
	const op = "company_indicators.Implementation.SearchCompanies"

	resp, err := impl.svc.SearchCompanies(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return resp, nil
}
