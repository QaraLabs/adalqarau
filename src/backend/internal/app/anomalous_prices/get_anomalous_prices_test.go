package anomalousprices

import (
	"testing"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/anomalous_prices/v1"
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
