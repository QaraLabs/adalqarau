package registry

import (
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

func TestJointBiddersAnalyticsRefreshUsesPipelineSpecificGate(t *testing.T) {
	t.Parallel()

	if err := requireJointBiddersAnalyticsRefreshEnabled(&config.Config{JointBiddersAnalyticsRefreshEnabled: true}); err != nil {
		t.Fatalf("enabled pipeline gate: %v", err)
	}
	if err := requireJointBiddersAnalyticsRefreshEnabled(&config.Config{}); err == nil {
		t.Fatal("disabled pipeline gate was ignored")
	}
}

func TestRunPublishedThenAnalyticsOrdersPipeline(t *testing.T) {
	t.Parallel()

	steps := make([]string, 0, 3)
	err := runPublishedThenAnalytics(
		func() (bool, error) {
			steps = append(steps, "published")
			return true, nil
		},
		func() error {
			steps = append(steps, "analytics")
			return nil
		},
		func() error {
			steps = append(steps, "marked")
			return nil
		},
	)
	if err != nil {
		t.Fatalf("run pipeline: %v", err)
	}
	if len(steps) != 3 || steps[0] != "published" || steps[1] != "analytics" || steps[2] != "marked" {
		t.Fatalf("pipeline steps = %v", steps)
	}
}

func TestRunPublishedThenAnalyticsSkipsWithoutPublication(t *testing.T) {
	t.Parallel()

	analyticsCalls := 0
	markedCalls := 0
	for _, test := range []struct {
		name      string
		published bool
		err       error
	}{
		{name: "no requested generation"},
		{name: "publication failed", err: errors.New("publish failed")},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := runPublishedThenAnalytics(
				func() (bool, error) { return test.published, test.err },
				func() error { analyticsCalls++; return nil },
				func() error { markedCalls++; return nil },
			)
			if !errors.Is(err, test.err) {
				t.Fatalf("pipeline error = %v, want %v", err, test.err)
			}
		})
	}
	if analyticsCalls != 0 || markedCalls != 0 {
		t.Fatalf("analytics calls = %d, marked calls = %d; want 0, 0", analyticsCalls, markedCalls)
	}
}

func TestRunPublishedThenAnalyticsRetriesFailedAnalytics(t *testing.T) {
	t.Parallel()

	analyticsErr := errors.New("analytics failed")
	marked := false
	err := runPublishedThenAnalytics(
		func() (bool, error) { return true, nil },
		func() error { return analyticsErr },
		func() error { marked = true; return nil },
	)
	if !errors.Is(err, analyticsErr) {
		t.Fatalf("pipeline error = %v, want %v", err, analyticsErr)
	}
	if marked {
		t.Fatal("failed analytics was marked complete")
	}
}
