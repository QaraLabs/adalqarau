package runtime

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("RUNTIME_TEST_HELPER") == "1" {
		if os.Getenv("RUNTIME_HELPER_MODE") == "gate" {
			signals := make(chan os.Signal, 1)
			signal.Notify(signals, syscall.SIGTERM)
			select {
			case <-signals:
				os.Exit(0)
			case <-time.After(30 * time.Second):
				os.Exit(0)
			}
		}
		delay, _ := time.ParseDuration(os.Getenv("RUNTIME_CHILD_EXIT_DELAY"))
		time.Sleep(delay)
		code, _ := strconv.Atoi(os.Getenv("RUNTIME_CHILD_EXIT_CODE"))
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func TestStartChildrenObservesAllSimultaneousExits(t *testing.T) {
	specs := []childSpec{
		{Name: "optional", Command: os.Args[0], Env: map[string]string{
			"RUNTIME_TEST_HELPER": "1", "RUNTIME_CHILD_EXIT_DELAY": "20ms", "RUNTIME_CHILD_EXIT_CODE": "0",
		}},
		{Name: "required", Command: os.Args[0], Env: map[string]string{
			"RUNTIME_TEST_HELPER": "1", "RUNTIME_CHILD_EXIT_DELAY": "20ms", "RUNTIME_CHILD_EXIT_CODE": "1",
		}, Required: true},
	}
	children, exits, err := startChildren(specs)
	if err != nil {
		t.Fatalf("startChildren() error = %v", err)
	}
	defer stopChildren(children, time.Second)

	for _, child := range children {
		select {
		case <-child.done:
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for %s to exit", child.spec.Name)
		}
	}

	observed := make(map[string]childExit, len(specs))
	for range specs {
		select {
		case exit := <-exits:
			observed[exit.name] = exit
		case <-time.After(5 * time.Second):
			t.Fatal("timed out draining child exit events")
		}
	}
	if len(observed) != len(specs) {
		t.Fatalf("observed %d exits, want %d", len(observed), len(specs))
	}
	if observed["optional"].err != nil {
		t.Fatalf("optional exit error = %v, want nil", observed["optional"].err)
	}
	if observed["required"].err == nil {
		t.Fatal("required exit error = nil, want exit failure")
	}
}

func TestWaitChildDeadlineBroadcasts(t *testing.T) {
	deadline := make(chan struct{})
	close(deadline)

	children := []*childProcess{
		{done: make(chan struct{})},
		{done: make(chan struct{})},
	}
	for i, child := range children {
		if waitChild(child, deadline) {
			t.Fatalf("waitChild(children[%d]) = true, want deadline", i)
		}
	}
}

func TestRunMigrationGateSuccessAndFailure(t *testing.T) {
	t.Setenv("MIGRATOR_COMMAND", os.Args[0])
	t.Setenv("RUNTIME_TEST_HELPER", "1")
	t.Setenv("RUNTIME_HELPER_MODE", "")
	t.Setenv("RUNTIME_CHILD_EXIT_DELAY", "1ms")
	t.Setenv("RUNTIME_CHILD_EXIT_CODE", "0")
	if err := runMigrationGate(context.Background()); err != nil {
		t.Fatalf("runMigrationGate() success error = %v", err)
	}

	t.Setenv("RUNTIME_CHILD_EXIT_CODE", "7")
	if err := runMigrationGate(context.Background()); err == nil || !strings.Contains(err.Error(), "migration gate") {
		t.Fatalf("runMigrationGate() failure error = %v, want migration gate error", err)
	}
}

func TestRunMigrationGatePreservesEnvironmentBoundary(t *testing.T) {
	base := []string{"DB_USER=u", "DB_PASSWORD=p", "DB_NAME=d", "DB_HOST=db", "DB_PORT=5432", "JWT_AUTH_KEY=secret"}
	got := migrationEnv(base)
	joined := strings.Join(got, "\n")
	if strings.Contains(joined, "JWT_AUTH_KEY") {
		t.Fatalf("migrationEnv() leaked application secret: %q", joined)
	}
	if !strings.Contains(joined, "DB_HOST=db") || !strings.Contains(joined, "DB_PORT=5432") {
		t.Fatalf("migrationEnv() = %q, missing database settings", joined)
	}
}

func TestRunMigrationGateCancellationIsGraceful(t *testing.T) {
	t.Setenv("MIGRATOR_COMMAND", os.Args[0])
	t.Setenv("RUNTIME_TEST_HELPER", "1")
	t.Setenv("RUNTIME_HELPER_MODE", "gate")
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	err := runMigrationGate(ctx)
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("runMigrationGate() error = %v, want context.Canceled", err)
	}
}
