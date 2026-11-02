package anomalousprices

import (
	"log/slog"
	"testing"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/require"
)

func TestToProtoPreservesOptionalPricesAndCompanyNames(t *testing.T) {
	t.Parallel()

	for _, value := range []*float64{nil, new(float64)} {
		result := toProto(anomalousprices.AnomalousPrice{
			EnstruMedianPrice: value, EnstruDeviationPct: value,
			GoszakupMedianPrice: value, GoszakupDeviationPct: value,
			Customer: &company.Company{BIN: "customer", NameRu: "Заказчик", NameKk: "Тапсырыс беруші"},
			Supplier: &company.Company{BIN: "supplier", NameRu: "Поставщик", NameKk: "Өнім беруші"},
		})
		require.Equal(t, value, result.EnstruMedianPrice)
		require.Equal(t, value, result.EnstruDeviationPercentage)
		require.Equal(t, value, result.GoszakupMedianPrice)
		require.Equal(t, value, result.GoszakupDeviationPercentage)
		require.Equal(t, "Тапсырыс беруші", result.Customer.GetNameKk())
		require.Equal(t, "Өнім беруші", result.Supplier.GetNameKk())
	}
	result := toProto(anomalousprices.AnomalousPrice{CustomerBin: "customer", SupplierBin: "supplier"})
	require.Equal(t, "customer", result.Customer.GetBin())
	require.Equal(t, "supplier", result.Supplier.GetBin())
}

func TestBuildParamsCombinesCommonSearchFilters(t *testing.T) {
	t.Parallel()

	params, err := buildParams(&pb.GetAnomalousPricesRequest{CommonFilters: &pbshared.CommonFilters{
		Search: &pbshared.SearchFilter{
			Customer: "customer", CustomerBin: "customer-bin",
			Supplier: "supplier", SupplierBin: "supplier-bin",
			Id: "indicator-id", ContractId: "contract-id", TenderId: "ignored-without-relation",
		},
	}})
	require.NoError(t, err)

	require.Equal(t, "customer", params.CustomerSearch)
	require.Equal(t, "customer-bin", params.CustomerBIN)
	require.Equal(t, "supplier", params.SupplierSearch)
	require.Equal(t, "supplier-bin", params.SupplierBIN)
	require.Equal(t, "indicator-id", params.IDSearch)
	require.Equal(t, "contract-id", params.ContractID)
}

func TestBuildParamsMapsDeviationRange(t *testing.T) {
	t.Parallel()

	minDeviation, maxDeviation := 15.0, 250.0
	params, err := buildParams(&pb.GetAnomalousPricesRequest{
		MinDeviation: &minDeviation,
		MaxDeviation: &maxDeviation,
	})
	require.NoError(t, err)

	if params.MinDeviation == nil || *params.MinDeviation != minDeviation {
		t.Fatal("expected minimum deviation")
	}
	if params.MaxDeviation == nil || *params.MaxDeviation != maxDeviation {
		t.Fatal("expected maximum deviation")
	}
}

func TestBuildParamsBoundsPagination(t *testing.T) {
	t.Parallel()

	params, err := buildParams(&pb.GetAnomalousPricesRequest{Pagination: &pbshared.PaginationRequest{
		Page: 2, Limit: 1001,
	}})
	require.NoError(t, err)
	require.Equal(t, 2, params.Page)
	require.Equal(t, 1000, params.Limit)
}

func TestBuildParamsRejectsOffsetOverflow(t *testing.T) {
	t.Parallel()

	_, err := buildParams(&pb.GetAnomalousPricesRequest{Pagination: &pbshared.PaginationRequest{
		Page: 1<<31 - 1, Limit: 2,
	}})
	require.Error(t, err)
}

func TestGetAnomalousPricesMapsOffsetOverflowToInvalidArgument(t *testing.T) {
	t.Parallel()

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Username: "viewer", Regions: region.Regions{region.Astana},
	})
	_, err := (&Implementation{logger: slog.New(slog.DiscardHandler)}).GetAnomalousPrices(ctx, connect.NewRequest(
		&pb.GetAnomalousPricesRequest{Pagination: &pbshared.PaginationRequest{
			Page: 1<<31 - 1, Limit: 2,
		}},
	))
	require.Error(t, err)
	var got *apperror.Error
	require.ErrorAs(t, err, &got)
	require.Equal(t, apperror.CategoryInvalidArgument, got.Category())
	require.Equal(t, apperror.ReasonInvalidPagination, got.Reason())
}
