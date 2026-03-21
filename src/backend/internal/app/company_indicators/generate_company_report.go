package company_indicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/company_indicators/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) GenerateCompanyReport(
	ctx context.Context,
	req *connect.Request[pb.GenerateCompanyReportRequest],
) (*connect.Response[pb.GenerateCompanyReportResponse], error) {
	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}

	resp, err := i.svc.GenerateCompanyReport(ctx, req.Msg)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
