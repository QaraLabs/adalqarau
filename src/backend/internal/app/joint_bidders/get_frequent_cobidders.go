package jointbidders

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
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

	filter, err := handlers.IndicatorFilter(ctx, handlers.FilterRequest{
		Operation:               op,
		Pagination:              req.Msg.GetPagination(),
		Sort:                    req.Msg.GetSort(),
		CommonFilters:           req.Msg.GetCommonFilters(),
		Indicator:               pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
		FilterBINs:              req.Msg.GetFilterBins(),
		ParticipantCount:        req.Msg.GetParticipantCount(),
		MinimumJointTenderCount: req.Msg.GetMinimumJointTenderCount(),
	})
	if err != nil {
		return nil, err
	}
	items, total, err := impl.svc.GetFrequentCobidders(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(op, err, "Не удалось получить контракты", human_error.Internal)
	}

	return connect.NewResponse(&pb.GetJointBiddersResponse{
		JointBidders: toProtoFrequentCobidders(toPublicJointBiddersEvidence(items, isAdmin)),
		Page:         handlers.BuildPageDescriptor(total, &filter),
		LastUpdated:  handlers.ResolveLastUpdated(ctx, impl.svc.GetLastUpdatedAt, op),
	}), nil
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
