package suspiciouscontracts

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetSuspiciousContractScoreHistory(
	ctx context.Context,
	req *connect.Request[pb.GetSuspiciousContractScoreHistoryRequest],
) (*connect.Response[pb.GetSuspiciousContractScoreHistoryResponse], error) {
	const op = "suspicious_contracts.Implementation.GetSuspiciousContractScoreHistory"

	if req.Msg.GetContractId() <= 0 {
		return nil, human_error.BadRequest(nil, "contractId должен быть положительным")
	}

	fromDate, toDate, err := handlers.ParseInclusiveCalendarDateRange(
		req.Msg.GetFromDate(),
		req.Msg.GetToDate(),
	)
	if err != nil {
		return nil, human_error.BadRequest(err, "Некорректный диапазон дат")
	}

	ctxInfo, ctxErr := context_info.GetContextInfo(ctx)
	if ctxErr != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			ctxErr,
			"Не удалось получить данные пользователя",
			human_error.Internal,
		)
	}

	allowedRegionIDs, _ := ctxInfo.Regions.AccessFilterInt64s()

	items, err := impl.svc.GetScoreHistory(
		ctx,
		req.Msg.GetContractId(),
		fromDate,
		toDate,
		int(req.Msg.GetLimit()),
		allowedRegionIDs,
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить историю suspicious score",
			human_error.Internal,
		)
	}

	respItems := make([]*pb.SuspiciousContractScoreHistoryItem, 0, len(items))
	for _, item := range items {
		respItems = append(respItems, &pb.SuspiciousContractScoreHistoryItem{
			Score:            int32(item.Score),
			RiskLevel:        item.RiskLevel,
			CalculatedAt:     timestamppb.New(item.CalculatedAt),
			AlgorithmVersion: int32(item.AlgorithmVersion),
		})
	}

	return connect.NewResponse(&pb.GetSuspiciousContractScoreHistoryResponse{Items: respItems}), nil
}
