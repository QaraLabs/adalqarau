package riskindicators

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
)

func (i *Implementation) GetUnitQuantityAnomalyComparison(
	ctx context.Context,
	req *connect.Request[pb.GetUnitQuantityAnomalyComparisonRequest],
) (*connect.Response[pb.GetUnitQuantityAnomalyComparisonResponse], error) {
	ctxInfo, err := request.GetContextInfoSafely(ctx)
	if err != nil {
		return nil, err
	}
	page, limit := int32(1), int32(50)
	if pagination := req.Msg.GetPagination(); pagination != nil {
		if pagination.GetPage() > 0 {
			page = pagination.GetPage()
		}
		if pagination.GetLimit() > 0 {
			limit = min(pagination.GetLimit(), 200)
		}
	}
	var regionIDs []int32
	allowedRegionIDs, hasAllRegionsAccess := ctxInfo.Regions.AccessFilterInt64s()
	if !hasAllRegionsAccess {
		regionIDs = make([]int32, 0, len(allowedRegionIDs))
		for _, regionID := range allowedRegionIDs {
			regionIDs = append(regionIDs, int32(regionID))
		}
	}
	anomaly, positions, total, err := i.svc.GetUnitQuantityAnomalyComparison(
		ctx,
		req.Msg.GetAnomalyId(),
		page,
		limit,
		regionIDs,
	)
	if err != nil {
		return nil, listError(err)
	}
	return connect.NewResponse(&pb.GetUnitQuantityAnomalyComparisonResponse{
		Anomaly:   unitQuantityAnomalyToProto(anomaly),
		Positions: comparisonPositionsToProto(positions),
		Page:      protomapping.PageDescriptor(page, limit, total),
	}), nil
}
