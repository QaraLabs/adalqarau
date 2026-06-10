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

func (impl *Implementation) GetMarketStats(
	ctx context.Context,
	req *connect.Request[pb.GetMarketStatsRequest],
) (*connect.Response[pb.GetMarketStatsResponse], error) {
	const op = "visualization.Implementation.GetMarketStats"

	fromYear, toYear, err := resolveVisualizationYearRange(
		ctx,
		req.Msg.GetFromYear(),
		req.Msg.GetToYear(),
	)
	if err != nil {
		return nil, err
	}

	result, err := impl.svc.GetMarketStatsByYear(ctx, fromYear, toYear)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить статистику рынка",
			human_error.Internal,
		)
	}

	years := lo.Map(result.Years, func(y homesvc.MarketYearStats, _ int) *pb.MarketYearStats {
		return &pb.MarketYearStats{
			Year:                 y.Year,
			ContractCount:        y.ContractCount,
			UniqueSuppliers:      y.UniqueSuppliers,
			UniqueCustomers:      y.UniqueCustomers,
			Contracts_10MCount:   y.Contracts10MCount,
			DirectContractsCount: y.DirectContractsCount,
			Items_100KCount:      y.Items100KCount,
			UniquePairsCount:     y.UniquePairsCount,
		}
	})

	return connect.NewResponse(&pb.GetMarketStatsResponse{
		Years:          years,
		TotalContracts: result.TotalContracts,
		TotalCustomers: result.TotalCustomers,
		TotalSuppliers: result.TotalSuppliers,
		LastUpdated:    handlers.ResolveLastUpdated(ctx, impl.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
