package dumping_contracts

import (
	"context"
	"errors"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/tools/context_info"

	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateDumpingContract(
	ctx context.Context,
	req *pb.UpdateDumpingContractRequest,
) (*pb.UpdateDumpingContractResponse, error) {
	const op = "UpdateDumpingContract"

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
			Reason:     req.Reason,     //nolint:protogetter // Reason is *string, GetReason() returns string
			AssignedTo: req.AssignedTo, //nolint:protogetter // AssignedTo is *string
		},
		export.IndicatorDumpingContracts,
		i.svc.UpdateDumpingContract,
		func() *pb.UpdateDumpingContractResponse {
			return &pb.UpdateDumpingContractResponse{}
		},
		"Не удалось обновить 'Сверх демпинговый договор'",
	)
}
