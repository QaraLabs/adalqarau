package visualization

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetProcurementByTradeMethod(
	ctx context.Context,
	req *pb.GetProcurementByTradeMethodRequest,
) (*pb.GetProcurementByTradeMethodResponse, error) {
	const op = "GetProcurementByTradeMethod"

	fromYear := req.GetFromYear()
	if fromYear == 0 {
		fromYear = defaultFromYear
	}

	toYear := req.GetToYear()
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

	tradeMethods := make([]*pb.TradeMethodData, 0, len(result.TradeMethods))
	for _, tm := range result.TradeMethods {
		years := make([]*pb.YearCount, 0, len(tm.Years))
		for _, y := range tm.Years {
			years = append(years, &pb.YearCount{
				Year:  y.Year,
				Count: y.Count,
			})
		}
		tradeMethods = append(tradeMethods, &pb.TradeMethodData{
			TradeMethod: tm.TradeMethod,
			Years:       years,
		})
	}

	return &pb.GetProcurementByTradeMethodResponse{
		TradeMethods:          tradeMethods,
		AvailableTradeMethods: result.AvailableTradeMethods,
	}, nil
}
