package dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/export"

	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateDumpingContract(
	ctx context.Context,
	req *pb.UpdateDumpingContractRequest,
) (*pb.UpdateDumpingContractResponse, error) {
	const op = "UpdateDumpingContract"

	return handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:     req.GetId(),
			Status: int32(req.GetStatus()),
			Reason: req.Reason,
		},
		export.IndicatorDumpingContracts,
		i.svc.UpdateDumpingContract,
		func() *pb.UpdateDumpingContractResponse {
			return &pb.UpdateDumpingContractResponse{}
		},
		"Не удалось обновить 'Сверх демпинговый договор'",
	)
}
