package anomalousprices

import (
	"testing"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/anomalous_prices/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/require"
)

func TestBuildParamsKeepsExtremeDeviationThreshold(t *testing.T) {
	t.Parallel()

	threshold := 1234.0
	params := buildParams(&pb.GetAnomalousPricesRequest{
		ExtremeDeviationThreshold: &threshold,
	})

	if params.ExtremeDeviationThreshold == nil {
		t.Fatal("expected extreme deviation threshold")
	}

	if got := *params.ExtremeDeviationThreshold; got != threshold {
		t.Fatalf("threshold = %v, want %v", got, threshold)
	}
}

func TestBuildParamsCombinesCommonSearchFilters(t *testing.T) {
	t.Parallel()

	params := buildParams(&pb.GetAnomalousPricesRequest{CommonFilters: &pbshared.CommonFilters{
		Search: &pbshared.SearchFilter{
			Customer: "customer", CustomerBin: "customer-bin",
			Supplier: "supplier", SupplierBin: "supplier-bin",
			Id: "indicator-id", ContractId: "contract-id", TenderId: "ignored-without-relation",
		},
	}})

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
	params := buildParams(&pb.GetAnomalousPricesRequest{
		MinDeviation: &minDeviation,
		MaxDeviation: &maxDeviation,
	})

	if params.MinDeviation == nil || *params.MinDeviation != minDeviation {
		t.Fatal("expected minimum deviation")
	}
	if params.MaxDeviation == nil || *params.MaxDeviation != maxDeviation {
		t.Fatal("expected maximum deviation")
	}
}
