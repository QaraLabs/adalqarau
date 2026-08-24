package runtime

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRunComponentsStopsOnRequiredFailure(t *testing.T) {
	wantErr := errors.New("boom")
	stopped := make(chan struct{})
	components := []component{
		{name: "required", required: true, run: func(context.Context) error { return wantErr }},
		{name: "peer", required: true, run: func(ctx context.Context) error {
			<-ctx.Done()
			close(stopped)
			return nil
		}},
	}

	err := runComponents(context.Background(), components)
	if !errors.Is(err, wantErr) || !strings.Contains(err.Error(), "required") {
		t.Fatalf("runComponents() error = %v, want required failure", err)
	}
	<-stopped
}

func TestRunComponentsAllowsOptionalExit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	components := []component{
		{name: "optional", run: func(context.Context) error { return errors.New("disabled") }},
		{name: "required", required: true, run: func(ctx context.Context) error {
			cancel()
			<-ctx.Done()
			return nil
		}},
	}

	if err := runComponents(ctx, components); err != nil {
		t.Fatalf("runComponents() error = %v", err)
	}
}

func TestEnvBoolDefault(t *testing.T) {
	t.Setenv("RUNTIME_BOOL", "off")
	if envBoolDefault("RUNTIME_BOOL", true) {
		t.Fatal("envBoolDefault() = true, want false")
	}
}
