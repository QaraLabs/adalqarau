package jointbidders

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/joint_bidders/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetJointBidders(
	ctx context.Context,
	req *connect.Request[pb.GetJointBiddersRequest],
) (*connect.Response[pb.GetJointBiddersResponse], error) {
	const op = "joint_bidders.Implementation.GetJointBidders"
	ctxInfo, ctxErr := handlers.GetContextInfoSafely(ctx, op)
	if ctxErr != nil {
		return nil, ctxErr
	}
	isAdmin := ctxInfo.Roles.IsAdmin()

	response, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			Pagination:              req.Msg.GetPagination(),
			Sort:                    req.Msg.GetSort(),
			CommonFilters:           req.Msg.GetCommonFilters(),
			FilterBINs:              req.Msg.GetFilterBins(),
			ParticipantCount:        req.Msg.GetParticipantCount(),
			MinimumJointTenderCount: req.Msg.GetMinimumJointTenderCount(),
		},
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
		impl.svc.GetFrequentCobidders,
		func(items []analysis.FrequentCobidder) []*pb.JointBidder {
			return new(analysis.FrequentCobidder).ToProtoSlice(
				toPublicJointBiddersEvidence(items, isAdmin),
			)
		},
		func(pbCobidders []*pb.JointBidder, page *pbshared.PageDescriptor) *pb.GetJointBiddersResponse {
			return &pb.GetJointBiddersResponse{
				JointBidders: pbCobidders,
				Page:         page,
				LastUpdated:  handlers.ResolveLastUpdated(ctx, impl.svc.GetLastUpdatedAt, op),
			}
		},
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(response), nil
}

func toPublicJointBiddersEvidence(
	items []analysis.FrequentCobidder,
	isAdmin bool,
) []analysis.FrequentCobidder {
	if isAdmin {
		return items
	}

	result := make([]analysis.FrequentCobidder, 0, len(items))
	for _, item := range items {
		filtered := item
		filtered.CollusionDistinctWinnerCount = nil
		filtered.CollusionWinnerSwitchCount = nil
		filtered.CollusionDistinctCustomerCount = nil
		filtered.CollusionSingleCustomer = nil
		filtered.CollusionMarketENSTRUFamily = nil
		filtered.CollusionMarketTenderCount = nil
		filtered.CollusionMarketSupplierCount = nil
		result = append(result, filtered)
	}

	return result
}
