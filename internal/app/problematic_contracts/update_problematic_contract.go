package problematic_contracts

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) UpdateProblematicContract(
	ctx context.Context,
	req *pb.UpdateProblematicContractRequest,
) (*pb.UpdateProblematicContractResponse, error) {
	const op = "UpdateProblematicContract"

	ctxInfo, err := contextinfo.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить информацию о контексте запроса",
			human_error.Internal,
		)
	}
	login := ctxInfo.Username
	updateRequest := models.GetUpdateRequest(
		models.IndicatorProblematicContracts,
		req.GetId(),
		int(req.GetStatus()),
		login,
		time.Now(),
		req.GetReason(),
	)
	if err = i.svc.UpdateProblematicContract(ctx, updateRequest); err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось обновить 'Ускоренное согласование оплаты'",
			human_error.Internal,
		)
	}

	return &pb.UpdateProblematicContractResponse{}, nil
}
