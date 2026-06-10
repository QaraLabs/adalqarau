package suspiciouscontracts

import (
	"context"
	"fmt"
	"strings"

	"connectrpc.com/connect"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) SetContractVerdict(
	ctx context.Context,
	req *connect.Request[pb.SetContractVerdictRequest],
) (*connect.Response[pb.SetContractVerdictResponse], error) {
	const op = "suspicious_contracts.Implementation.SetContractVerdict"

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить данные пользователя",
			human_error.Internal,
		)
	}

	if req.Msg.GetContractId() <= 0 {
		return nil, human_error.BadRequest(nil, "contractId должен быть больше 0")
	}

	verdict := fromProtoContractVerdict(req.Msg.GetVerdict())
	if verdict == "" {
		return nil, human_error.BadRequest(nil, "Нужно выбрать статус")
	}

	indicatorVerdicts := make(
		[]model.ContractIndicatorFeedback,
		0,
		len(req.Msg.GetIndicatorVerdicts()),
	)
	seen := make(map[string]struct{}, len(req.Msg.GetIndicatorVerdicts()))
	for _, item := range req.Msg.GetIndicatorVerdicts() {
		indicatorID := normalizeIndicatorID(item.GetIndicatorId())
		if indicatorID == "" {
			return nil, human_error.BadRequest(nil, "indicatorId не может быть пустым")
		}
		if _, ok := seen[indicatorID]; ok {
			return nil, human_error.BadRequest(
				nil,
				fmt.Sprintf("indicatorId %q передан дважды", indicatorID),
			)
		}
		seen[indicatorID] = struct{}{}

		indicatorVerdict := fromProtoIndicatorVerdict(item.GetVerdict())
		if indicatorVerdict == "" {
			return nil, human_error.BadRequest(nil, "Для каждого индикатора нужен verdict")
		}
		indicatorVerdicts = append(indicatorVerdicts, model.ContractIndicatorFeedback{
			IndicatorID: indicatorID,
			Verdict:     indicatorVerdict,
		})
	}

	allowedRegionIDs, _ := ctxInfo.Regions.AccessFilterInt64s()

	contract, err := impl.svc.SetContractVerdict(ctx, model.ContractVerdictUpdate{
		ContractID:        req.Msg.GetContractId(),
		Verdict:           verdict,
		Comment:           strings.TrimSpace(req.Msg.GetComment()),
		IndicatorVerdicts: indicatorVerdicts,
		CreatedBy:         int64(ctxInfo.UserID),
		CreatedByName:     strings.TrimSpace(ctxInfo.Name),
	}, allowedRegionIDs)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось сохранить статус договора",
			human_error.Internal,
		)
	}

	return connect.NewResponse(
		&pb.SetContractVerdictResponse{Contract: toProtoContract(*contract)},
	), nil
}
