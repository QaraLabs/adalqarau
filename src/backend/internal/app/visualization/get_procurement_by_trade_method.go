package visualization

import (
	"context"

	"connectrpc.com/connect"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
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
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить данные по способам закупки",
			human_error.Internal,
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
			impl.svc.GetAnalyticsLastUpdatedAt,
			op,
		),
	}), nil
}
