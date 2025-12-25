package problematic_contracts

import (
	"context"
	"errors"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/tools/context_info"

	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateProblematicContract(
	ctx context.Context,
	req *pb.UpdateProblematicContractRequest,
) (*pb.UpdateProblematicContractResponse, error) {
	const op = "UpdateProblematicContract"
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
		export.IndicatorProblematicContracts,
		i.svc.UpdateProblematicContract,
		func() *pb.UpdateProblematicContractResponse {
			return &pb.UpdateProblematicContractResponse{}
		},
		"Не удалось обновить 'Ускоренное согласование оплаты'",
	)
}
