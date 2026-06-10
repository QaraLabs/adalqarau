package suspiciouscontracts

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetIndicatorWeights(
	ctx context.Context,
	_ *connect.Request[pb.GetIndicatorWeightsRequest],
) (*connect.Response[pb.GetIndicatorWeightsResponse], error) {
	const op = "suspicious_contracts.Implementation.GetIndicatorWeights"

	items, err := impl.svc.GetIndicatorWeights(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить веса индикаторов",
			human_error.Internal,
		)
	}

	respItems := make([]*pb.IndicatorWeightInfo, 0, len(items))
	for _, item := range items {
		respItems = append(respItems, &pb.IndicatorWeightInfo{
			IndicatorId:   item.IndicatorID,
			Label:         item.Label,
			BaseWeight:    item.BaseWeight,
			LearnedWeight: item.LearnedWeight,
			FeedbackCount: int32(item.FeedbackCount),
			Precision:     item.Precision,
			Phase:         toProtoLearningPhase(item.Phase),
			Trend:         toProtoWeightTrend(item.Trend),
			UpdatedAt:     timestamppb.New(item.UpdatedAt),
		})
	}

	return connect.NewResponse(&pb.GetIndicatorWeightsResponse{Items: respItems}), nil
}
