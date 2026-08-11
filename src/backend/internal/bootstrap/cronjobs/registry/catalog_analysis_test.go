package registry

import (
	"errors"
	"testing"
)

func TestRunThenAnalyticsSequencesSuccessfulMaterialization(t *testing.T) {
	var calls []string
	err := runThenAnalytics(func() error {
		calls = append(calls, "process")
		return nil
	}, func() error {
		calls = append(calls, "analytics")
		return nil
	})
	if err != nil || len(calls) != 2 || calls[0] != "process" || calls[1] != "analytics" {
		t.Fatalf("calls=%v err=%v", calls, err)
	}

	want := errors.New("process failed")
	calls = nil
	err = runThenAnalytics(func() error { return want }, func() error {
		calls = append(calls, "analytics")
		return nil
	})
	if !errors.Is(err, want) || len(calls) != 0 {
		t.Fatalf("analytics ran after failed process: calls=%v err=%v", calls, err)
	}
}
