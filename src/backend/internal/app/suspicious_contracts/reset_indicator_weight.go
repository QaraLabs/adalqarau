package suspiciouscontracts

import (
	"context"
	"strings"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) ResetIndicatorWeight(
	ctx context.Context,
	req *connect.Request[pb.ResetIndicatorWeightRequest],
) (*connect.Response[pb.ResetIndicatorWeightResponse], error) {
	const op = "suspicious_contracts.Implementation.ResetIndicatorWeight"

	indicatorID := strings.TrimSpace(req.Msg.GetIndicatorId())
	if indicatorID == "" {
		return nil, human_error.BadRequest(nil, "indicatorId не может быть пустым")
	}

	item, err := impl.svc.ResetIndicatorWeight(ctx, indicatorID)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось сбросить вес индикатора",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.ResetIndicatorWeightResponse{
		Item: &pb.IndicatorWeightInfo{
			IndicatorId:   item.IndicatorID,
			Label:         item.Label,
			BaseWeight:    item.BaseWeight,
			LearnedWeight: item.LearnedWeight,
			FeedbackCount: int32(item.FeedbackCount),
			Precision:     item.Precision,
			Phase:         toProtoLearningPhase(item.Phase),
			Trend:         toProtoWeightTrend(item.Trend),
			UpdatedAt:     timestamppb.New(item.UpdatedAt),
		},
	}), nil
}
