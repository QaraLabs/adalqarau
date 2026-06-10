package companyindicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GenerateCompanyReport(
	ctx context.Context,
	req *connect.Request[pb.GenerateCompanyReportRequest],
) (*connect.Response[pb.GenerateCompanyReportResponse], error) {
	const op = "company_indicators.Implementation.GenerateCompanyReport"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Роль 'viewer' разрешает только чтение",
			human_error.AccessDenied,
		)
	}

	resp, err := impl.svc.GenerateCompanyReport(ctx, req.Msg)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось сформировать отчет по компании",
			human_error.Internal,
		)
	}

	return connect.NewResponse(resp), nil
}
