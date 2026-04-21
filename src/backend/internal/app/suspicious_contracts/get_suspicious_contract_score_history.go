package suspicious_contracts

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetSuspiciousContractScoreHistory(
	ctx context.Context,
	req *connect.Request[pb.GetSuspiciousContractScoreHistoryRequest],
) (*connect.Response[pb.GetSuspiciousContractScoreHistoryResponse], error) {
	if req.Msg.GetContractId() <= 0 {
		return nil, human_error.BadRequest(nil, "contractId должен быть положительным")
	}

	fromDate, hasFromDate, err := parseOptionalDate(req.Msg.GetFromDate())
	if err != nil {
		return nil, human_error.BadRequest(err, "Некорректный fromDate")
	}
	toDate, hasToDate, err := parseOptionalDate(req.Msg.GetToDate())
	if err != nil {
		return nil, human_error.BadRequest(err, "Некорректный toDate")
	}

	var fromDatePtr *time.Time
	if hasFromDate {
		fromDatePtr = &fromDate
	}
	var toDatePtr *time.Time
	if hasToDate {
		toDatePtr = &toDate
	}

	ctxInfo, ctxErr := context_info.GetContextInfo(ctx)
	if ctxErr != nil {
		return nil, human_error.Internal(ctxErr, "Не удалось получить данные пользователя")
	}

	allowedRegionIDs, hasAllRegionsAccess := allowedRegionIDsFromContext(ctxInfo.Regions)
	if hasAllRegionsAccess {
		allowedRegionIDs = nil
	}

	items, err := i.svc.GetScoreHistory(
		ctx,
		req.Msg.GetContractId(),
		fromDatePtr,
		toDatePtr,
		int(req.Msg.GetLimit()),
		allowedRegionIDs,
	)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить историю suspicious score")
	}

	respItems := make([]*pb.SuspiciousContractScoreHistoryItem, 0, len(items))
	for _, item := range items {
		respItems = append(respItems, &pb.SuspiciousContractScoreHistoryItem{
			Score:        int32(item.Score),
			RiskLevel:    item.RiskLevel,
			CalculatedAt: timestamppb.New(item.CalculatedAt),
		})
	}

	return connect.NewResponse(&pb.GetSuspiciousContractScoreHistoryResponse{Items: respItems}), nil
}
