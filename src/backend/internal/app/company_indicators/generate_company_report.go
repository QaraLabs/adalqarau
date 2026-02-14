package company_indicators

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/company_indicators/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
)

func (i *Implementation) GenerateCompanyReport(
	ctx context.Context,
	req *connect.Request[pb.GenerateCompanyReportRequest],
) (*connect.Response[pb.GenerateCompanyReportResponse], error) {
	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, errors.New("доступ запрещён: роль 'viewer' разрешает только чтение")
	}

	resp, err := i.svc.GenerateCompanyReport(ctx, req.Msg)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
