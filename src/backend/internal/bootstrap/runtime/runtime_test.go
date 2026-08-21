package runtime

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("RUNTIME_TEST_HELPER") == "1" {
		switch os.Getenv("RUNTIME_HELPER_MODE") {
		case "gate":
			signals := make(chan os.Signal, 1)
			signal.Notify(signals, syscall.SIGTERM)
			select {
			case <-signals:
				os.Exit(0)
			case <-time.After(30 * time.Second):
				os.Exit(0)
			}
		case "large-output":
			os.Exit(runLargeOutputHelper())
		}
		delay, _ := time.ParseDuration(os.Getenv("RUNTIME_CHILD_EXIT_DELAY"))
		time.Sleep(delay)
		code, _ := strconv.Atoi(os.Getenv("RUNTIME_CHILD_EXIT_CODE"))
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func TestStartChildDrainsConcurrentLongRecords(t *testing.T) {
	const outputSize = 1<<20 + 12345

	spec := childSpec{
		Name:    "large-output",
		Command: os.Args[0],
		Env: map[string]string{
			"RUNTIME_TEST_HELPER": "1",
			"RUNTIME_HELPER_MODE": "large-output",
		},
		Required: true,
	}
	exits := make(chan childExit, 1)
	var output bytes.Buffer
	child, err := startChildWithOutput(spec, exits, &output)
	if err != nil {
		t.Fatalf("startChildWithOutput() error = %v", err)
	}
	defer stopChildren([]*childProcess{child}, time.Second)

	select {
	case <-child.done:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for child with concurrent long records")
	}
	if waitErr := child.wait(); waitErr != nil {
		t.Fatalf("child.wait() error = %v", waitErr)
	}

	select {
	case exit := <-exits:
		if exit.err != nil {
			t.Fatalf("child exit error = %v", exit.err)
		}
	default:
		t.Fatal("child.done closed before its exit event was published")
	}

	if got := bytes.Count(output.Bytes(), []byte{'x'}); got != outputSize {
		t.Errorf("stdout payload size = %d, want %d", got, outputSize)
	}
	if got := bytes.Count(output.Bytes(), []byte{'y'}); got != outputSize {
		t.Errorf("stderr payload size = %d, want %d", got, outputSize)
	}

	prefix := []byte("[large-output] ")
	for _, line := range bytes.Split(output.Bytes(), []byte{'\n'}) {
		if len(line) == 0 || bytes.HasPrefix(line, []byte("adalqarau-runtime:")) {
			continue
		}
		if !bytes.HasPrefix(line, prefix) {
			t.Fatalf("log line has no child prefix: %q", line)
		}
		payload := line[len(prefix):]
		if len(payload) > logChunkSize {
			t.Fatalf("log payload size = %d, want at most %d", len(payload), logChunkSize)
		}
		if bytes.IndexFunc(payload, func(r rune) bool { return r != 'x' && r != 'y' }) >= 0 {
			t.Fatalf("log payload contains unexpected data: %q", payload)
		}
	}
}

func TestChunkedLogWriterDoesNotAddBoundaryLine(t *testing.T) {
	var output bytes.Buffer
	logs := &lockedWriter{writer: &output}
	writer := newChunkedLogWriter("child", logs)

	data := bytes.Repeat([]byte{'x'}, logChunkSize)
	data = append(data, '\n')
	if _, err := writer.Write(data); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	writer.flushTail()

	want := append([]byte("[child] "), data[:logChunkSize]...)
	want = append(want, '\n')
	if !bytes.Equal(output.Bytes(), want) {
		t.Fatalf("output = %q, want %q", output.Bytes(), want)
	}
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

func runLargeOutputHelper() int {
	const outputSize = 1<<20 + 12345

	start := make(chan struct{})
	writers := []io.Writer{os.Stdout, os.Stderr}
	values := []byte{'x', 'y'}
	errs := make([]error, len(writers))
	var wg sync.WaitGroup
	wg.Add(len(writers))
	for i, writer := range writers {
		go func() {
			defer wg.Done()
			<-start
			errs[i] = writeRepeatedByte(writer, values[i], outputSize)
		}()
	}
	close(start)
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return 2
		}
	}
	return 0
}

func writeRepeatedByte(writer io.Writer, value byte, count int) error {
	chunk := bytes.Repeat([]byte{value}, 16*1024)
	for count > 0 {
		writeSize := len(chunk)
		if count < writeSize {
			writeSize = count
		}
		written, err := writer.Write(chunk[:writeSize])
		if err != nil {
			return err
		}
		if written != writeSize {
			return io.ErrShortWrite
		}
		count -= written
	}
	return nil
}
