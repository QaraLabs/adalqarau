package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/export"

	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateProblematicContract(
	ctx context.Context,
	req *pb.UpdateProblematicContractRequest,
) (*pb.UpdateProblematicContractResponse, error) {
	const op = "UpdateProblematicContract"

	return handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:     req.GetId(),
			Status: int32(req.GetStatus()),
			Reason: req.Reason,
		},
		export.IndicatorProblematicContracts,
		i.svc.UpdateProblematicContract,
		func() *pb.UpdateProblematicContractResponse {
			return &pb.UpdateProblematicContractResponse{}
		},
		"Не удалось обновить 'Ускоренное согласование оплаты'",
	)
}
