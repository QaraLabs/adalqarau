package companyindicators

import (
	"context"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
)

func (impl *Implementation) ListMyCompanyReports(
	ctx context.Context,
	_ *connect.Request[pb.ListMyCompanyReportsRequest],
) (*connect.Response[pb.ListMyCompanyReportsResponse], error) {
	resp, err := impl.svc.ListMyCompanyReports(ctx)
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonUserReportsFailed, apperror.Internal)
	}

	return connect.NewResponse(toProtoUserReports(resp)), nil
}
