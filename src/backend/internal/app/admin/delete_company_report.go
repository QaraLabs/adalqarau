package admin

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) DeleteCompanyReport(
	ctx context.Context,
	req *connect.Request[pb.DeleteCompanyReportRequest],
) (*connect.Response[pb.DeleteCompanyReportResponse], error) {
	const op = "admin.Implementation.DeleteCompanyReport"

	err := impl.svc.DeleteCompanyReport(ctx, req.Msg.GetId())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось удалить файл отчета компании",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.DeleteCompanyReportResponse{
		Message: "Отчет успешно удален",
	}), nil
}
