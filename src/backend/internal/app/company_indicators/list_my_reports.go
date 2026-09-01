package companyindicators

import (
	"context"

	"connectrpc.com/connect"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) ListMyCompanyReports(
	ctx context.Context,
	_ *connect.Request[pb.ListMyCompanyReportsRequest],
) (*connect.Response[pb.ListMyCompanyReportsResponse], error) {
	const op = "company_indicators.Implementation.ListMyCompanyReports"

	resp, err := impl.svc.ListMyCompanyReports(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить отчеты пользователя",
			human_error.Internal,
		)
	}

	return connect.NewResponse(toProtoUserReports(resp)), nil
}
