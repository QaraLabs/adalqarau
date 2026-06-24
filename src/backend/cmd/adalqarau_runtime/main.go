package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

const shutdownTimeout = 30 * time.Second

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

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "adalqarau-runtime: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stopSignals := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stopSignals()

	children, exits, err := startChildren(childSpecs())
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			stopChildren(children, shutdownTimeout)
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

			stopChildren(children, shutdownTimeout)
			if exit.err != nil {
				return fmt.Errorf("child %s exited: %w", exit.name, exit.err)
			}
			return fmt.Errorf("child %s exited", exit.name)
		}
	}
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
			Name:    "hatchet-worker",
			Command: "./adalqarau-hatchet-worker",
			Env: map[string]string{
				"DB_HOST":      envOrDefault("WORKER_DB_HOST", "db"),
				"DB_MAX_CONNS": envOrDefault("WORKER_DB_MAX_CONNS", "10"),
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
	exits := make(chan childExit, 1)
	children := make([]*childProcess, 0, len(specs))
	for _, spec := range specs {
		child, err := startChild(spec, exits)
		if err != nil {
			stopChildren(children, shutdownTimeout)
			return nil, nil, err
		}
		children = append(children, child)
	}

	return children, exits, nil
}

func startChild(spec childSpec, exits chan<- childExit) (*childProcess, error) {
	cmd := exec.Command(spec.Command)
	cmd.Env = mergeEnv(os.Environ(), spec.Env)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("%s stdout pipe: %w", spec.Name, err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("%s stderr pipe: %w", spec.Name, err)
	}

	if err = cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", spec.Name, err)
	}

	child := &childProcess{
		spec: spec,
		cmd:  cmd,
		done: make(chan struct{}),
	}

	go logPipe(spec.Name, stdout)
	go logPipe(spec.Name, stderr)
	go func() {
		waitErr := cmd.Wait()
		child.setErr(waitErr)
		close(child.done)

		select {
		case exits <- childExit{name: spec.Name, required: spec.Required, err: waitErr}:
		default:
		}
	}()

	_, _ = fmt.Fprintf(os.Stdout, "adalqarau-runtime: started %s\n", spec.Name)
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

	deadline := time.NewTimer(timeout)
	defer deadline.Stop()

	for _, child := range children {
		if waitChild(child, deadline.C) {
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

func waitChild(child *childProcess, deadline <-chan time.Time) bool {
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

func logPipe(name string, reader io.Reader) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		_, _ = fmt.Fprintf(os.Stdout, "[%s] %s\n", name, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "[%s] log pipe: %v\n", name, err)
	}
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
