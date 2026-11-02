package admin

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
)

func (impl *Implementation) DeleteCompanyReport(
	ctx context.Context,
	req *connect.Request[pb.DeleteCompanyReportRequest],
) (*connect.Response[pb.DeleteCompanyReportResponse], error) {
	const op = "admin.Implementation.DeleteCompanyReport"

	err := impl.svc.DeleteCompanyReport(ctx, req.Msg.GetId())
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonCompanyReportDeleteFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.DeleteCompanyReportResponse{
		Message: "Отчет успешно удален",
	}), nil
}
