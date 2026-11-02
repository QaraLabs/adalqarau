package home

import (
	"context"

	"connectrpc.com/connect"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (impl *Implementation) GetIndicatorsSummary(
	ctx context.Context,
	req *connect.Request[pb.GetIndicatorsSummaryRequest],
) (*connect.Response[pb.GetIndicatorsSummaryResponse], error) {
	const op = "home.Implementation.GetIndicatorsSummary"

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUserInformationFailed,
			apperror.Unauthorized,
		)
	}

	year := req.Msg.GetYear()
	if year <= 0 {
		return nil, apperror.BadRequest(nil, apperror.ReasonReportYearRequired)
	}
	access, err := impl.resolveIndicatorAccess(ctx, ctxInfo)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonIndicatorAccessCheckFailed,
			apperror.Internal,
		)
	}

	result, err := impl.svc.GetIndicatorsSummary(ctx, ctxInfo.Regions, year)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonIndicatorStatsFailed,
			apperror.Internal,
		)
	}

	indicators := lo.Map(
		lo.Filter(result.Indicators, func(ind home.IndicatorSummary, _ int) bool {
			return access.CanViewAssignedScope(ind.Indicator)
		}),
		func(ind home.IndicatorSummary, _ int) *pb.IndicatorSummary {
			summary := &pb.IndicatorSummary{
				Indicator: ind.Indicator,
				Label:     ind.Label,
				Route:     ind.Route,
				Total:     ind.Total,
			}
			if ind.LastUpdated != nil {
				summary.LastUpdated = timestamppb.New(*ind.LastUpdated)
			}
			return summary
		},
	)

	return connect.NewResponse(&pb.GetIndicatorsSummaryResponse{
		Indicators:     indicators,
		AvailableYears: result.AvailableYears,
	}), nil
}
