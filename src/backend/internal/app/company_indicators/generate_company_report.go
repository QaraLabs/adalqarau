package company_indicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GenerateCompanyReport(
	ctx context.Context,
	req *connect.Request[pb.GenerateCompanyReportRequest],
) (*connect.Response[pb.GenerateCompanyReportResponse], error) {
	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}

	resp, err := impl.svc.GenerateCompanyReport(ctx, req.Msg)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
