package contract_fragmentation

import (
	"context"
	"errors"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/tools/context_info"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_fragmentation/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateContractFragmentation(
	ctx context.Context,
	req *pb.UpdateContractFragmentationRequest,
) (*pb.UpdateContractFragmentationResponse, error) {
	const op = "UpdateContractFragmentation"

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
			Reason:     req.Reason,     //nolint:protogetter // Reason is *string
			AssignedTo: req.AssignedTo, //nolint:protogetter // AssignedTo is *string
		},
		export.IndicatorContractFragmentation,
		i.svc.UpdateContractFragmentation,
		func() *pb.UpdateContractFragmentationResponse {
			return &pb.UpdateContractFragmentationResponse{}
		},
		"Не удалось обновить 'Фрагментация договора'",
	)
}
