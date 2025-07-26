package minimal_dumping_contracts

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) UpdateMinimalDumpingContract(
	ctx context.Context,
	req *pb.UpdateMinimalDumpingContractRequest,
) (*pb.UpdateMinimalDumpingContractResponse, error) {
	const op = "UpdateMinimalDumpingContract"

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
		models.IndicatorMinimalDumpingContracts,
		req.GetId(),
		int(req.GetStatus()),
		login,
		time.Now(),
		req.GetReason(),
	)

	err = i.svc.UpdateMinimalDumpingContract(ctx, updateRequest)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось обновить 'Сверх низкие демпинговые договора'",
			human_error.Internal,
		)
	}

	return &pb.UpdateMinimalDumpingContractResponse{}, nil
}
