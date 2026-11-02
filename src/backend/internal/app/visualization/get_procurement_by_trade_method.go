package visualization

import (
	"context"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	"github.com/samber/lo"
)

func (impl *Implementation) GetProcurementByTradeMethod(
	ctx context.Context,
	req *connect.Request[pb.GetProcurementByTradeMethodRequest],
) (*connect.Response[pb.GetProcurementByTradeMethodResponse], error) {
	const op = "visualization.Implementation.GetProcurementByTradeMethod"

	fromYear, toYear, err := resolveVisualizationYearRange(
		ctx,
		req.Msg.GetFromYear(),
		req.Msg.GetToYear(),
	)
	if err != nil {
		return nil, err
	}

	result, err := impl.svc.GetPartnershipByTradeMethod(ctx, fromYear, toYear)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonProcurementByTradeMethodFailed,
			apperror.Internal,
		)
	}

	tradeMethods := lo.Map(
		result.TradeMethods,
		func(tm homesvc.TradeMethodPartnershipData, _ int) *pb.TradeMethodData {
			return &pb.TradeMethodData{
				TradeMethod:   tm.TradeMethod,
				TradeMethodKk: tm.TradeMethodKk,
				Years: lo.Map(tm.Years, func(y homesvc.PartnershipYearData, _ int) *pb.YearCount {
					return &pb.YearCount{
						Year:  y.Year,
						Count: y.Count,
					}
				}),
			}
		},
	)

	return connect.NewResponse(&pb.GetProcurementByTradeMethodResponse{
		TradeMethods:          tradeMethods,
		AvailableTradeMethods: result.AvailableTradeMethods,
		LastUpdated: handlers.ResolveLastUpdated(
			ctx,
			impl.logger,
			impl.svc.GetAnalyticsLastUpdatedAt,
			op,
		),
	}), nil
}
