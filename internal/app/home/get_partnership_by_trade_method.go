package home

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/pb/home/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetPartnershipByTradeMethod(
	ctx context.Context,
	req *pb.GetPartnershipByTradeMethodRequest,
) (*pb.GetPartnershipByTradeMethodResponse, error) {
	const op = "GetPartnershipByTradeMethod"

	// Set default year range
	fromYear := req.GetFromYear()
	if fromYear == 0 {
		fromYear = defaultFromYear
	}

	toYear := req.GetToYear()
	if toYear == 0 {
		toYear = int32(time.Now().Year())
	}

	// Validate year range
	if fromYear > toYear {
		return nil, human_error.GetHumanErrorOrWrap(
			op, nil,
			"Начальный год не может быть больше конечного",
			human_error.BadRequest,
		)
	}

	data, err := i.svc.GetPartnershipByTradeMethod(ctx, fromYear, toYear)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить данные о партнерстве по типам закупок",
			human_error.Internal,
		)
	}

	// Convert to proto
	tradeMethods := make([]*pb.TradeMethodPartnershipData, 0, len(data.TradeMethods))
	for _, tm := range data.TradeMethods {
		years := make([]*pb.PartnershipYearData, 0, len(tm.Years))
		for _, y := range tm.Years {
			years = append(years, &pb.PartnershipYearData{
				Year:  y.Year,
				Count: y.Count,
			})
		}
		tradeMethods = append(tradeMethods, &pb.TradeMethodPartnershipData{
			TradeMethod: tm.TradeMethod,
			Years:       years,
		})
	}

	return &pb.GetPartnershipByTradeMethodResponse{
		TradeMethods:          tradeMethods,
		AvailableTradeMethods: data.AvailableTradeMethods,
	}, nil
}
