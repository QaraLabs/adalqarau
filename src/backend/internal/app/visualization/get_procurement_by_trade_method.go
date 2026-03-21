package visualization

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/DACA-Project/daca/src/backend/internal/model/contract"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/visualization/v1"
	homesvc "github.com/DACA-Project/daca/src/backend/internal/service/home"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/samber/lo"
)

func (i *Implementation) GetProcurementByTradeMethod(
	ctx context.Context,
	req *connect.Request[pb.GetProcurementByTradeMethodRequest],
) (*connect.Response[pb.GetProcurementByTradeMethodResponse], error) {
	const op = "GetProcurementByTradeMethod"

	fromYear := req.Msg.GetFromYear()
	if fromYear == 0 {
		fromYear = contract.MinFinYear
	}

	toYear := req.Msg.GetToYear()
	if toYear == 0 {
		toYear = int32(time.Now().Year())
	}

	result, err := i.svc.GetPartnershipByTradeMethod(ctx, fromYear, toYear)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить данные по способам закупки",
			human_error.Internal,
		)
	}

	tradeMethods := lo.Map(result.TradeMethods, func(tm homesvc.TradeMethodPartnershipData, _ int) *pb.TradeMethodData {
		return &pb.TradeMethodData{
			TradeMethod: tm.TradeMethod,
			Years: lo.Map(tm.Years, func(y homesvc.PartnershipYearData, _ int) *pb.YearCount {
				return &pb.YearCount{
					Year:  y.Year,
					Count: y.Count,
				}
			}),
		}
	})

	return connect.NewResponse(&pb.GetProcurementByTradeMethodResponse{
		TradeMethods:          tradeMethods,
		AvailableTradeMethods: result.AvailableTradeMethods,
		LastUpdated: handlers.ResolveLastUpdated(
			ctx,
			i.svc.GetAnalyticsLastUpdatedAt,
			op,
		),
	}), nil
}
