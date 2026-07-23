package admin

import (
	"context"

	"connectrpc.com/connect"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	sharedpb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetRecentUserActions(
	ctx context.Context,
	req *connect.Request[pb.GetRecentUserActionsRequest],
) (*connect.Response[pb.GetRecentUserActionsResponse], error) {
	const op = "admin.Implementation.GetRecentUserActions"

	filter := admin.UserActionsFilter{
		Login: req.Msg.GetLogin(),
	}

	if req.Msg.GetPagination() != nil {
		filter.Page = req.Msg.GetPagination().GetPage()
		filter.Limit = req.Msg.GetPagination().GetLimit()
	}

	result, err := impl.svc.GetRecentUserActions(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить последние действия пользователей",
			human_error.Internal,
		)
	}

	actions := make([]*pb.UserAction, len(result.Actions))
	for idx, action := range result.Actions {
		actions[idx] = &pb.UserAction{
			Id:               action.ID,
			Login:            action.Login,
			FullName:         action.FullName,
			Indicator:        sortIndicatorFromLegacyEvent(action.Indicator),
			IndicatorId:      action.IndicatorID,
			Status:           sharedpb.IndicatorStatus(action.Status),
			Reason:           action.Reason,
			CreatedAt:        action.CreatedAt.Format("2006-01-02 15:04:05"),
			IsLatest:         action.IsLatest,
			JointBidderArity: pb.JointBidderArity(action.JointBidderArity),
		}
	}

	return connect.NewResponse(&pb.GetRecentUserActionsResponse{
		Actions: actions,
		Page: &sharedpb.PageDescriptor{
			CurrentPage:  result.CurrentPage,
			TotalPages:   result.TotalPages,
			TotalCount:   int32(result.TotalCount),
			CurrentLimit: result.Limit,
		},
	}), nil
}

func sortIndicatorFromLegacyEvent(eventID int32) sharedpb.SortIndicator {
	definition, ok := indicatormodel.LookupLegacyEvent(eventID)
	if !ok {
		return sharedpb.SortIndicator_SORT_INDICATOR_UNSPECIFIED
	}
	switch definition.Indicator {
	case indicatormodel.ContractSumIncrease:
		return sharedpb.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE
	case indicatormodel.PartnershipIntensity:
		return sharedpb.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY
	case indicatormodel.AcceleratedPayments:
		return sharedpb.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS
	case indicatormodel.SuperDumping:
		return sharedpb.SortIndicator_SORT_INDICATOR_SUPER_DUMPING
	case indicatormodel.MinimalDumping:
		return sharedpb.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING
	case indicatormodel.JointBidders:
		return sharedpb.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS
	case indicatormodel.AnomalousPrices:
		return sharedpb.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES
	case indicatormodel.ContractFragmentation:
		return sharedpb.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION
	case indicatormodel.SeasonalYearEndSpike:
		return sharedpb.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE
	case indicatormodel.DuplicatePlanCosts:
		return sharedpb.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS
	case indicatormodel.UnitQuantityAnomalies:
		return sharedpb.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES
	default:
		return sharedpb.SortIndicator_SORT_INDICATOR_UNSPECIFIED
	}
}
