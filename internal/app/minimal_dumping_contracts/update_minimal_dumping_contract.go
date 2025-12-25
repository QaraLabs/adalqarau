package minimal_dumping_contracts

import (
	"context"
	"errors"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/tools/context_info"

	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateMinimalDumpingContract(
	ctx context.Context,
	req *pb.UpdateMinimalDumpingContractRequest,
) (*pb.UpdateMinimalDumpingContractResponse, error) {
	const op = "UpdateMinimalDumpingContract"

	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, errors.New("доступ запрещён: роль 'viewer' разрешает только чтение")
	}

	return handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:         req.GetId(),
			Status:     int32(req.GetStatus()),
			Reason:     req.Reason,     //nolint:protogetter // optional field, nil is valid
			AssignedTo: req.AssignedTo, //nolint:protogetter // optional field, nil is valid
		},
		export.IndicatorMinimalDumpingContracts,
		i.svc.UpdateMinimalDumpingContract,
		func() *pb.UpdateMinimalDumpingContractResponse {
			return &pb.UpdateMinimalDumpingContractResponse{}
		},
		"Не удалось обновить 'Сверх низкие демпинговые договора'",
	)
}
