package home

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/pb/home/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetMarketStatsByYear(
	ctx context.Context,
	req *pb.GetMarketStatsByYearRequest,
) (*pb.GetMarketStatsByYearResponse, error) {
	const op = "GetMarketStatsByYear"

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

	data, err := i.svc.GetMarketStatsByYear(ctx, fromYear, toYear)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить статистику рынка",
			human_error.Internal,
		)
	}

	// Convert to proto
	years := make([]*pb.MarketYearStats, 0, len(data.Years))
	for _, y := range data.Years {
		years = append(years, &pb.MarketYearStats{
			Year:            y.Year,
			ContractCount:   y.ContractCount,
			UniqueSuppliers: y.UniqueSuppliers,
			UniqueCustomers: y.UniqueCustomers,
		})
	}

	return &pb.GetMarketStatsByYearResponse{
		Years:          years,
		TotalContracts: data.TotalContracts,
		TotalCustomers: data.TotalCustomers,
		TotalSuppliers: data.TotalSuppliers,
	}, nil
}
