package runtime

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	childShutdownTimeout = 40 * time.Second
	logChunkSize         = 32 * 1024
	migrationGateWait    = 5 * time.Second
)

type childSpec struct {
	Name     string
	Command  string
	Env      map[string]string
	Required bool
}

type childProcess struct {
	spec childSpec
	cmd  *exec.Cmd
	done chan struct{}

	mu  sync.Mutex
	err error
}

type childExit struct {
	name     string
	required bool
	err      error
}

// Run starts and supervises all long-running backend processes.
func Run(ctx context.Context) error {
	if err := runMigrationGate(ctx); err != nil {
		if ctx.Err() != nil || errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	}

	children, exits, err := startChildren(childSpecs())
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			stopChildren(children, childShutdownTimeout)
			return nil
		case exit := <-exits:
			if !exit.required {
				_, _ = fmt.Fprintf(
					os.Stderr,
					"adalqarau-runtime: optional child %s exited: %v\n",
					exit.name,
					exit.err,
				)
				continue
			}

			stopChildren(children, childShutdownTimeout)
			if exit.err != nil {
				return fmt.Errorf("child %s exited: %w", exit.name, exit.err)
			}
			return fmt.Errorf("child %s exited", exit.name)
		}
	}
}

func runMigrationGate(ctx context.Context) error {
	command := envOrDefault("MIGRATOR_COMMAND", "./adalqarau-migrator")
	cmd := exec.CommandContext(ctx, command)
	cmd.WaitDelay = migrationGateWait
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return cmd.Process.Signal(syscall.SIGTERM)
	}
	cmd.Env = migrationEnv(os.Environ())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("migration gate canceled: %w", ctx.Err())
		}
		return fmt.Errorf("migration gate: %w", err)
	}
	if ctx.Err() != nil {
		return fmt.Errorf("migration gate canceled: %w", ctx.Err())
	}
	_, _ = fmt.Fprintln(os.Stdout, "adalqarau-runtime: migrations complete")
	return nil
}

func migrationEnv(base []string) []string {
	allowed := map[string]struct{}{
		"DB_USER": {}, "DB_PASSWORD": {}, "DB_NAME": {}, "DB_HOST": {}, "DB_PORT": {},
		"MIGRATION_PATH": {}, "MIGRATION_OVERALL_TIMEOUT": {}, "MIGRATION_CONNECT_TIMEOUT": {},
		"MIGRATION_DDL_LOCK_TIMEOUT": {}, "MIGRATION_LOCK_TIMEOUT": {}, "MIGRATION_STATEMENT_TIMEOUT": {},
		"MIGRATION_UNLOCK_TIMEOUT": {}, "MIGRATOR_COMMAND": {}, "RUNTIME_TEST_HELPER": {},
		"RUNTIME_HELPER_MODE": {}, "RUNTIME_HELPER_EXIT_CODE": {}, "RUNTIME_CHILD_EXIT_DELAY": {},
		"RUNTIME_CHILD_EXIT_CODE": {},
	}
	filtered := make([]string, 0, len(base))
	for _, item := range base {
		key, _, ok := strings.Cut(item, "=")
		if ok {
			if _, keep := allowed[key]; keep {
				filtered = append(filtered, item)
			}
		}
	}
	return mergeEnv(filtered, map[string]string{
		"DB_HOST": envOrDefault("MIGRATION_DB_HOST", envOrDefault("DB_HOST", "db")),
		"DB_PORT": envOrDefault("MIGRATION_DB_PORT", envOrDefault("DB_PORT", "5432")),
	})
}

func childSpecs() []childSpec {
	return []childSpec{
		{
			Name:    "api",
			Command: "./adalqarau-api",
			Env: map[string]string{
				"DB_HOST":      envOrDefault("API_DB_HOST", "pgbouncer"),
				"DB_MAX_CONNS": envOrDefault("API_DB_MAX_CONNS", "8"),
			},
			Required: true,
		},
		{
			Name:    "sync-worker",
			Command: "./adalqarau-sync-worker",
			Env: map[string]string{
				"DB_HOST":      envOrDefault("SYNC_DB_HOST", "db"),
				"DB_MAX_CONNS": envOrDefault("SYNC_DB_MAX_CONNS", "4"),
			},
			Required: true,
		},
		{
			Name:    "cron-scheduler",
			Command: "./adalqarau-cron-scheduler",
			Env: map[string]string{
				"DB_HOST":      envOrDefault("CRON_DB_HOST", "db"),
				"DB_MAX_CONNS": envOrDefault("CRON_DB_MAX_CONNS", "8"),
			},
			Required: true,
		},
		{
			Name:    "telegram-bot",
			Command: "./adalqarau-telegram-bot",
			Env: map[string]string{
				"DB_HOST":      envOrDefault("BOT_DB_HOST", "pgbouncer"),
				"DB_MAX_CONNS": envOrDefault("BOT_DB_MAX_CONNS", "2"),
			},
			Required: envBoolDefault("TELEGRAM_BOT_REQUIRED", true),
		},
	}
}

func startChildren(specs []childSpec) ([]*childProcess, <-chan childExit, error) {
	exits := make(chan childExit, len(specs))
	children := make([]*childProcess, 0, len(specs))
	for _, spec := range specs {
		child, err := startChild(spec, exits)
		if err != nil {
			stopChildren(children, childShutdownTimeout)
			return nil, nil, err
		}
		children = append(children, child)
	}

	return children, exits, nil
}

func startChild(spec childSpec, exits chan<- childExit) (*childProcess, error) {
	return startChildWithOutput(spec, exits, os.Stdout)
}

func startChildWithOutput(
	spec childSpec,
	exits chan<- childExit,
	output io.Writer,
) (*childProcess, error) {
	logs := &lockedWriter{writer: output}
	stdout := newChunkedLogWriter(spec.Name, logs)
	stderr := newChunkedLogWriter(spec.Name, logs)

	cmd := exec.Command(spec.Command)
	cmd.Env = mergeEnv(os.Environ(), spec.Env)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", spec.Name, err)
	}

	child := &childProcess{
		spec: spec,
		cmd:  cmd,
		done: make(chan struct{}),
	}

	go func() {
		defer close(child.done)

		// Wait joins exec's stdout and stderr copy goroutines before the tails are flushed.
		waitErr := cmd.Wait()
		stdout.flushTail()
		stderr.flushTail()
		child.setErr(waitErr)
		exits <- childExit{name: spec.Name, required: spec.Required, err: waitErr}
	}()

	_, _ = fmt.Fprintf(logs, "adalqarau-runtime: started %s\n", spec.Name)
	return child, nil
}

func (c *childProcess) setErr(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.err = err
}

func (c *childProcess) wait() error {
	<-c.done
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

func stopChildren(children []*childProcess, timeout time.Duration) {
	for _, child := range children {
		if childDone(child) {
			continue
		}
		if err := child.cmd.Process.Signal(
			syscall.SIGTERM,
		); err != nil &&
			!errors.Is(err, os.ErrProcessDone) {
			_, _ = fmt.Fprintf(
				os.Stderr,
				"adalqarau-runtime: signal %s: %v\n",
				child.spec.Name,
				err,
			)
		}
	}

	waitCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	for _, child := range children {
		if waitChild(child, waitCtx.Done()) {
			continue
		}
		if err := child.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			_, _ = fmt.Fprintf(
				os.Stderr,
				"adalqarau-runtime: kill %s: %v\n",
				child.spec.Name,
				err,
			)
		}
		_ = child.wait()
	}
}

func waitChild(child *childProcess, deadline <-chan struct{}) bool {
	select {
	case <-child.done:
		return true
	case <-deadline:
		return false
	}
}

func childDone(child *childProcess) bool {
	select {
	case <-child.done:
		return true
	default:
		return false
	}
}

type lockedWriter struct {
	mu     sync.Mutex
	writer io.Writer
}

func (w *lockedWriter) Write(data []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	_, _ = w.writer.Write(data)
	return len(data), nil
}

func (w *lockedWriter) writeLine(prefix []byte, payload []byte) {
	w.mu.Lock()
	defer w.mu.Unlock()

	_, _ = w.writer.Write(prefix)
	_, _ = w.writer.Write(payload)
	_, _ = w.writer.Write([]byte{'\n'})
}

type chunkedLogWriter struct {
	output  *lockedWriter
	prefix  []byte
	pending []byte
}

func newChunkedLogWriter(name string, output *lockedWriter) *chunkedLogWriter {
	return &chunkedLogWriter{
		output:  output,
		prefix:  []byte("[" + name + "] "),
		pending: make([]byte, 0, logChunkSize),
	}
}

func (w *chunkedLogWriter) Write(data []byte) (int, error) {
	total := len(data)
	for len(data) > 0 {
		if len(w.pending) == logChunkSize {
			w.flushLine(false)
			if data[0] == '\n' {
				data = data[1:]
				continue
			}
		}

		available := logChunkSize - len(w.pending)
		newline := bytes.IndexByte(data, '\n')
		if newline >= 0 && newline <= available {
			w.pending = append(w.pending, data[:newline]...)
			data = data[newline+1:]
			w.flushLine(true)
			continue
		}

		if len(data) < available {
			available = len(data)
		}
		w.pending = append(w.pending, data[:available]...)
		data = data[available:]
	}

	return total, nil
}

func (w *chunkedLogWriter) flushTail() {
	if len(w.pending) > 0 {
		w.flushLine(false)
	}
}

func (w *chunkedLogWriter) flushLine(trimCarriageReturn bool) {
	payload := w.pending
	if trimCarriageReturn && len(payload) > 0 && payload[len(payload)-1] == '\r' {
		payload = payload[:len(payload)-1]
	}
	w.output.writeLine(w.prefix, payload)
	w.pending = w.pending[:0]
}

func mergeEnv(base []string, overrides map[string]string) []string {
	merged := make(map[string]string, len(base)+len(overrides))
	for _, item := range base {
		key, value, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		merged[key] = value
	}
	for key, value := range overrides {
		merged[key] = value
	}

	result := make([]string, 0, len(merged))
	for key, value := range merged {
		result = append(result, key+"="+value)
	}

	return result
}

func envOrDefault(name string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return value
}

func envBoolDefault(name string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}

	switch strings.ToLower(value) {
	case "1", "t", "true", "yes", "y", "on":
		return true
	case "0", "f", "false", "no", "n", "off":
		return false
	default:
		return fallback
	}
}
