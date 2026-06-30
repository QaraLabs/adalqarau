package anomalousprices

import (
	"testing"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/anomalous_prices/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func TestBuildParamsDefaultsStatusToInReview(t *testing.T) {
	t.Parallel()

	params := buildParams(&pb.GetAnomalousPricesRequest{})

	if params.Status == nil {
		t.Fatal("expected default status")
	}

	if got, want := *params.Status, int(
		pbshared.IndicatorStatus_INDICATOR_STATUS_IN_REVIEW,
	); got != want {
		t.Fatalf("status = %d, want %d", got, want)
	}
}

func TestBuildParamsKeepsExplicitStatus(t *testing.T) {
	t.Parallel()

	params := buildParams(&pb.GetAnomalousPricesRequest{
		Status: pbshared.IndicatorStatus_INDICATOR_STATUS_DONE,
	})

	if params.Status == nil {
		t.Fatal("expected explicit status")
	}

	if got, want := *params.Status, int(
		pbshared.IndicatorStatus_INDICATOR_STATUS_DONE,
	); got != want {
		t.Fatalf("status = %d, want %d", got, want)
	}
}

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

func TestBuildParamsMapsLegacyHideExtremeDeviations(t *testing.T) {
	t.Parallel()

	params := buildParams(&pb.GetAnomalousPricesRequest{
		HideExtremeDeviations: true,
	})

	if params.ExtremeDeviationThreshold == nil {
		t.Fatal("expected legacy extreme deviation threshold")
	}

	if got := *params.ExtremeDeviationThreshold; got != legacyExtremeDeviationThreshold {
		t.Fatalf("threshold = %v, want %v", got, float64(legacyExtremeDeviationThreshold))
	}
}
