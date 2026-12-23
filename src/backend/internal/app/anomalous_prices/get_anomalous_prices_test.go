package anomalousprices

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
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

func TestToProtoCarriesTheGroupAndTheBoundary(t *testing.T) {
	t.Parallel()

	result := toProto(anomalousprices.AnomalousPrice{
		ComparedPrice: new(3200.0), EnstruMedianPrice: new(4000.0), EnstruDeviationPct: new(-20.0),
		GoszakupMedianPrice: new(200.0), GoszakupDeviationPct: new(1500.0),
		GoszakupLowerQuartile: new(100.0), GoszakupUpperQuartile: new(400.0),
		GoszakupBoundaryPrice: new(3200.0), GoszakupGroupSize: new(int64(30)),
	})
	require.InDelta(t, 100, result.GetGoszakupLowerQuartile(), 0)
	require.InDelta(t, 400, result.GetGoszakupUpperQuartile(), 0)
	require.InDelta(t, 3200, result.GetGoszakupBoundaryPrice(), 0)
	require.Equal(t, int64(30), result.GetGoszakupGroupSize())
	// Released fields keep their meaning: one basis is left, and the deviation
	// from the reference price is an absolute value.
	require.Equal(t, "goszakup", result.GetComparedToSource())
	require.InDelta(t, 20, result.GetEnstruDeviationPercentage(), 0)
}

// comparisons is a repository that answers a comparison only.
type comparisons struct {
	anomalousprices.Repository
	comparison anomalousprices.PriceComparison
	err        error
}

func (c comparisons) Comparison(context.Context, int64) (anomalousprices.PriceComparison, error) {
	return c.comparison, c.err
}

func TestGetAnomalousPriceComparison(t *testing.T) {
	t.Parallel()

	get := func(repository comparisons) (*pb.GetAnomalousPriceComparisonResponse, error) {
		implementation := &Implementation{svc: anomalousprices.NewService(repository, nil, nil)}
		response, err := implementation.GetAnomalousPriceComparison(t.Context(),
			connect.NewRequest(&pb.GetAnomalousPriceComparisonRequest{Id: 7}))
		if err != nil {
			return nil, err
		}
		return response.Msg, nil
	}

	message, err := get(comparisons{comparison: anomalousprices.PriceComparison{
		MedianPrice: 200, DeviationPercentage: 1500, LowerQuartile: new(100.0), UpperQuartile: new(400.0),
		BoundaryPrice: new(3200.0), GroupSize: new(int64(30)),
		Actual: anomalousprices.PriceContract{SignedVersion: true}, Median: &anomalousprices.PriceContract{},
	}})
	require.NoError(t, err)
	require.Equal(t, "goszakup", message.GetComparedToSource())
	require.InDelta(t, 100, message.GetLowerQuartile(), 0)
	require.InDelta(t, 400, message.GetUpperQuartile(), 0)
	require.InDelta(t, 3200, message.GetBoundaryPrice(), 0)
	require.Equal(t, int64(30), message.GetGroupSize())
	require.True(t, message.GetActual().GetSignedVersion())
	require.False(t, message.GetMedian().GetSignedVersion())

	for _, test := range []struct {
		cause    error
		category apperror.Category
		reason   apperror.Reason
	}{
		{fmt.Errorf("anomalous price 7: %w", indicator.ErrRiskIndicatorNotFound), apperror.CategoryNotFound, apperror.ReasonAnomalyNotFound},
		{errors.New("connection refused"), apperror.CategoryInternal, apperror.ReasonAnomalousPriceComparisonFailed},
	} {
		_, err = get(comparisons{err: test.cause})
		var got *apperror.Error
		require.ErrorAs(t, err, &got)
		require.Equal(t, test.category, got.Category())
		require.Equal(t, test.reason, got.Reason())
	}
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

	ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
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
