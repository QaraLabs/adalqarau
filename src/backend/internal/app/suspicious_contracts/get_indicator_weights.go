package suspiciouscontracts

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
)

func (impl *Implementation) GetIndicatorWeights(
	ctx context.Context,
	_ *connect.Request[pb.GetIndicatorWeightsRequest],
) (*connect.Response[pb.GetIndicatorWeightsResponse], error) {
	const op = "suspicious_contracts.Implementation.GetIndicatorWeights"

	items, err := impl.svc.GetIndicatorWeights(ctx)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonIndicatorWeightsFailed,
			apperror.Internal,
		)
	}

	respItems := make([]*pb.IndicatorWeightInfo, 0, len(items))
	for _, item := range items {
		respItems = append(respItems, &pb.IndicatorWeightInfo{
			IndicatorId:   item.IndicatorID,
			Label:         item.Label,
			BaseWeight:    item.BaseWeight,
			LearnedWeight: item.LearnedWeight,
			UpdatedAt:     timestamppb.New(item.UpdatedAt),
		})
	}

	return connect.NewResponse(&pb.GetIndicatorWeightsResponse{Items: respItems}), nil
}
