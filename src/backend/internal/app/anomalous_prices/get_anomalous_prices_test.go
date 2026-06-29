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

func TestBuildParamsKeepsHideExtremeDeviations(t *testing.T) {
	t.Parallel()

	params := buildParams(&pb.GetAnomalousPricesRequest{
		HideExtremeDeviations: true,
	})

	if !params.HideExtremeDeviations {
		t.Fatal("expected hide extreme deviations")
	}
}
