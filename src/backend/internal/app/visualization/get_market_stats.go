package visualization

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/DACA-Project/daca/src/backend/internal/model/contract"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetMarketStats(
	ctx context.Context,
	req *connect.Request[pb.GetMarketStatsRequest],
) (*connect.Response[pb.GetMarketStatsResponse], error) {
	const op = "GetMarketStats"

	fromYear := req.Msg.GetFromYear()
	if fromYear == 0 {
		fromYear = contract.MinFinYear
	}

	toYear := req.Msg.GetToYear()
	if toYear == 0 {
		toYear = int32(time.Now().Year())
	}

	result, err := i.svc.GetMarketStatsByYear(ctx, fromYear, toYear)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить статистику рынка",
			human_error.Internal,
		)
	}

	years := make([]*pb.MarketYearStats, 0, len(result.Years))
	for _, y := range result.Years {
		years = append(years, &pb.MarketYearStats{
			Year:                 y.Year,
			ContractCount:        y.ContractCount,
			UniqueSuppliers:      y.UniqueSuppliers,
			UniqueCustomers:      y.UniqueCustomers,
			Contracts_10MCount:   y.Contracts10MCount,
			DirectContractsCount: y.DirectContractsCount,
			Items_100KCount:      y.Items100KCount,
			UniquePairsCount:     y.UniquePairsCount,
		})
	}

	return connect.NewResponse(&pb.GetMarketStatsResponse{
		Years:          years,
		TotalContracts: result.TotalContracts,
		TotalCustomers: result.TotalCustomers,
		TotalSuppliers: result.TotalSuppliers,
		LastUpdated:    handlers.ResolveLastUpdated(ctx, i.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
