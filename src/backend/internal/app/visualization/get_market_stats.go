package visualization

import (
	"context"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	"github.com/samber/lo"
)

func (impl *Implementation) GetMarketStats(
	ctx context.Context,
	req *connect.Request[pb.GetMarketStatsRequest],
) (*connect.Response[pb.GetMarketStatsResponse], error) {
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
		return nil, apperror.Wrap(err, apperror.ReasonMarketStatsFailed, apperror.Internal)
	}

	years := lo.Map(result.Years, func(y home.MarketYearStats, _ int) *pb.MarketYearStats {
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
		LastUpdated:    request.ResolveLastUpdated(ctx, impl.logger, impl.svc.GetAnalyticsLastUpdatedAt),
	}), nil
}
