package contract_diff

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) UpdateContractDiff(
	ctx context.Context,
	req *pb.UpdateContractDiffRequest,
) (*pb.UpdateContractDiffResponse, error) {
	const op = "UpdateContractDiff"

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
		models.IndicatorContractDiff,
		req.GetId(),
		int(req.GetStatus()),
		login,
		time.Now(),
		req.GetReason(),
	)
	if err = i.svc.UpdateContractDiff(ctx, updateRequest); err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось обновить 'Увеличение суммы договора'",
			human_error.Internal,
		)
	}

	return &pb.UpdateContractDiffResponse{}, nil
}
