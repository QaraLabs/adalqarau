package minimal_dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/export"

	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateMinimalDumpingContract(
	ctx context.Context,
	req *pb.UpdateMinimalDumpingContractRequest,
) (*pb.UpdateMinimalDumpingContractResponse, error) {
	const op = "UpdateMinimalDumpingContract"

	return handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:     req.GetId(),
			Status: int32(req.GetStatus()),
			Reason: req.Reason,
		},
		export.IndicatorMinimalDumpingContracts,
		i.svc.UpdateMinimalDumpingContract,
		func() *pb.UpdateMinimalDumpingContractResponse {
			return &pb.UpdateMinimalDumpingContractResponse{}
		},
		"Не удалось обновить 'Сверх низкие демпинговые договора'",
	)
}
