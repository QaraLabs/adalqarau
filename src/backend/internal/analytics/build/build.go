// Package build manages builds: self-contained databases of read models that
// become visible to queries only when published.
//
// A build is created open, filled step by step, and published once every
// step has succeeded. Publishing changes which build queries resolve; it
// never modifies a build that readers are using, so a reader always sees one
// consistent night of data.
package build

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
)

var (
	// ErrInvalid marks a request the caller must fix before retrying.
	ErrInvalid = errors.New("invalid build request")
	// ErrNotFound means the build does not exist or was dropped by retention.
	ErrNotFound = errors.New("build not found")
	// ErrNotOpen means the build is published and can no longer change.
	ErrNotOpen = errors.New("build is not open")
	// ErrStepRunning means the same step of the same build is already running.
	ErrStepRunning = errors.New("step is already running")
	// ErrPrerequisite means a step this one depends on has not succeeded.
	ErrPrerequisite = errors.New("prerequisite step has not succeeded")
	// ErrIncomplete means the build cannot be published yet.
	ErrIncomplete = errors.New("build has steps that have not succeeded")
	// ErrNothingPublished means no build has been published yet.
	ErrNothingPublished = errors.New("no build has been published")
)

// Status is the lifecycle state of a build.
type Status string

const (
	// StatusOpen means steps may still run.
	StatusOpen Status = "open"
	// StatusPublished means the build is, or was, the one queries read.
	StatusPublished Status = "published"
	// statusDropped means retention removed the build's database.
	statusDropped Status = "dropped"
)

// StepStatus is the outcome of the latest run of a step.
type StepStatus string

// Step outcomes.
const (
	StepRunning   StepStatus = "running"
	StepSucceeded StepStatus = "succeeded"
	StepFailed    StepStatus = "failed"
)

// Build is one build and the latest run of each of its steps.
type Build struct {
	ID          string
	Status      Status
	CreatedAt   time.Time
	PublishedAt *time.Time
	Steps       []StepResult
}

// StepResult is the latest run of one step.
type StepResult struct {
	Step       string
	Status     StepStatus
	Rows       uint64
	StartedAt  time.Time
	FinishedAt *time.Time
	Error      string
}

// StepSpec declares a step every build must complete before it is published.
type StepSpec struct {
	Name string
	// Requires lists steps that must have succeeded before this one runs.
	Requires []string
	// Publish, when set, runs as the build is published, before queries can
	// see it. It records what must outlive the build, such as a history
	// across builds. It must be safe to run again for the same build: a
	// publish that fails is retried.
	Publish func(ctx context.Context, buildID string, publishedAt time.Time) error
}

// Options configure a Manager.
type Options struct {
	// Steps are all steps of a build. Publishing requires each to succeed.
	Steps []StepSpec
	// Retention is how many published builds are kept, the current one
	// included. Older builds are dropped when a new one is published.
	Retention int
	// OpenBuildTTL is how long an unpublished build is kept before it is
	// treated as abandoned and dropped.
	OpenBuildTTL time.Duration
	Logger       *slog.Logger
}

// Manager owns the build registry. It assumes it is the only writer: The analytics service
// runs as a single instance.
type Manager struct {
	db           *chdb.DB
	steps        map[string]StepSpec
	stepOrder    []string
	retention    int
	openBuildTTL time.Duration
	logger       *slog.Logger
	now          func() time.Time

	// mu serializes registry changes and guards running.
	mu      sync.Mutex
	running map[stepKey]struct{}

	publishedMu sync.Mutex
	published   *Build
	publishedAt time.Time
}

type stepKey struct {
	buildID string
	step    string
}

// publishedCacheTTL bounds how long a query may keep resolving the previous
// build after another process publishes. Publishing through this Manager
// refreshes the cache immediately.
const publishedCacheTTL = 5 * time.Second

var buildIDPattern = regexp.MustCompile(`^[a-z0-9_]{1,40}$`)

// NewManager returns a Manager over the registry in the base database of db.
func NewManager(db *chdb.DB, opts Options) (*Manager, error) {
	if opts.Retention < 1 {
		return nil, fmt.Errorf("new build manager: retention must be at least 1, got %d", opts.Retention)
	}
	steps := make(map[string]StepSpec, len(opts.Steps))
	order := make([]string, 0, len(opts.Steps))
	for _, spec := range opts.Steps {
		if _, duplicate := steps[spec.Name]; duplicate {
			return nil, fmt.Errorf("new build manager: duplicate step %q", spec.Name)
		}
		steps[spec.Name] = spec
		order = append(order, spec.Name)
	}
	for _, spec := range opts.Steps {
		for _, required := range spec.Requires {
			if _, known := steps[required]; !known {
				return nil, fmt.Errorf("new build manager: step %q requires unknown step %q", spec.Name, required)
			}
		}
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Manager{
		db:           db,
		steps:        steps,
		stepOrder:    order,
		retention:    opts.Retention,
		openBuildTTL: opts.OpenBuildTTL,
		logger:       logger,
		now:          time.Now,
		running:      make(map[stepKey]struct{}),
	}, nil
}

// Start creates an open build, or returns the existing build with this id.
func (m *Manager) Start(ctx context.Context, buildID string) (Build, error) {
	if !buildIDPattern.MatchString(buildID) {
		return Build{}, fmt.Errorf("%w: build id %q must be 1-40 lowercase letters, digits, or underscores", ErrInvalid, buildID)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	existing, err := m.load(ctx, buildID)
	switch {
	case err == nil:
		return existing, nil
	case errors.Is(err, errDropped):
		return Build{}, fmt.Errorf("%w: build id %q was already used", ErrInvalid, buildID)
	case !errors.Is(err, ErrNotFound):
		return Build{}, fmt.Errorf("start build: %w", err)
	}

	if err = m.db.Exec(ctx, m.db.Render("CREATE DATABASE IF NOT EXISTS ${build}", buildID)); err != nil {
		return Build{}, fmt.Errorf("start build: create database: %w", err)
	}
	created := Build{ID: buildID, Status: StatusOpen, CreatedAt: m.now().UTC()}
	if err = m.saveBuild(ctx, created); err != nil {
		return Build{}, fmt.Errorf("start build: %w", err)
	}
	return created, nil
}

// Get returns a build and its steps.
func (m *Manager) Get(ctx context.Context, buildID string) (Build, error) {
	found, err := m.load(ctx, buildID)
	if errors.Is(err, errDropped) {
		return Build{}, ErrNotFound
	}
	if err != nil {
		return Build{}, fmt.Errorf("get build: %w", err)
	}
	return found, nil
}

// RunStep runs one step of an open build and records its outcome. run
// receives a context that is cancelled with ctx and must replace any output
// of an earlier run of the same step.
func (m *Manager) RunStep(
	ctx context.Context,
	buildID, step string,
	run func(ctx context.Context) (rows uint64, err error),
) (StepResult, error) {
	spec, known := m.steps[step]
	if !known {
		return StepResult{}, fmt.Errorf("%w: unknown step %q", ErrInvalid, step)
	}

	key := stepKey{buildID: buildID, step: step}
	result := StepResult{Step: step, Status: StepRunning, StartedAt: m.now().UTC()}

	if err := m.beginStep(ctx, key, spec, result); err != nil {
		return StepResult{}, err
	}
	defer func() {
		m.mu.Lock()
		delete(m.running, key)
		m.mu.Unlock()
	}()

	rows, runErr := run(ctx)

	finishedAt := m.now().UTC()
	result.FinishedAt = &finishedAt
	if runErr != nil {
		result.Status = StepFailed
		result.Error = runErr.Error()
	} else {
		result.Status = StepSucceeded
		result.Rows = rows
	}
	// The outcome is recorded even when the caller has gone away, so the
	// registry does not keep showing a step as running.
	if err := m.saveStep(context.WithoutCancel(ctx), buildID, result); err != nil {
		return StepResult{}, errors.Join(fmt.Errorf("run step %s: record outcome: %w", step, err), runErr)
	}
	if runErr != nil {
		return result, fmt.Errorf("run step %s: %w", step, runErr)
	}
	return result, nil
}

func (m *Manager) beginStep(ctx context.Context, key stepKey, spec StepSpec, result StepResult) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, busy := m.running[key]; busy {
		return ErrStepRunning
	}
	current, err := m.load(ctx, key.buildID)
	if errors.Is(err, errDropped) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("run step %s: %w", key.step, err)
	}
	if current.Status != StatusOpen {
		return ErrNotOpen
	}
	for _, required := range spec.Requires {
		if stepStatus(current, required) != StepSucceeded {
			return fmt.Errorf("%w: %s requires %s", ErrPrerequisite, key.step, required)
		}
	}
	if err = m.saveStep(ctx, key.buildID, result); err != nil {
		return fmt.Errorf("run step %s: %w", key.step, err)
	}
	m.running[key] = struct{}{}
	return nil
}

// Publish makes a build the one queries read. Publishing an already
// published build changes nothing.
func (m *Manager) Publish(ctx context.Context, buildID string) (Build, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	current, err := m.load(ctx, buildID)
	if errors.Is(err, errDropped) {
		return Build{}, ErrNotFound
	}
	if err != nil {
		return Build{}, fmt.Errorf("publish build: %w", err)
	}
	if current.Status == StatusPublished {
		return current, nil
	}
	for _, name := range m.stepOrder {
		if stepStatus(current, name) != StepSucceeded {
			return Build{}, fmt.Errorf("%w: %s", ErrIncomplete, name)
		}
	}

	publishedAt := m.now().UTC()
	for _, name := range m.stepOrder {
		if spec := m.steps[name]; spec.Publish != nil {
			if err = spec.Publish(ctx, buildID, publishedAt); err != nil {
				return Build{}, fmt.Errorf("publish build: %s: %w", name, err)
			}
		}
	}
	current.Status = StatusPublished
	current.PublishedAt = &publishedAt
	if err = m.saveBuild(ctx, current); err != nil {
		return Build{}, fmt.Errorf("publish build: %w", err)
	}
	m.setPublished(&current)

	// Retention is housekeeping: the publish already happened, so a failure
	// here is reported but does not fail the call.
	if err = m.prune(context.WithoutCancel(ctx)); err != nil {
		m.logger.ErrorContext(ctx, "prune builds", slog.String("error", err.Error()))
	}
	return current, nil
}

// Published returns the build queries read.
func (m *Manager) Published(ctx context.Context) (Build, error) {
	m.publishedMu.Lock()
	cached, cachedAt := m.published, m.publishedAt
	m.publishedMu.Unlock()
	if cached != nil && m.now().Sub(cachedAt) < publishedCacheTTL {
		return *cached, nil
	}

	var rows []buildRow
	const query = `
SELECT build_id, status, created_at, published_at
FROM builds FINAL
WHERE status = 'published'
ORDER BY published_at DESC, build_id DESC
LIMIT 1`
	if err := m.db.Select(ctx, &rows, query); err != nil {
		return Build{}, fmt.Errorf("resolve published build: %w", err)
	}
	if len(rows) == 0 {
		return Build{}, ErrNothingPublished
	}
	found := rows[0].build()
	m.setPublished(&found)
	return found, nil
}

func (m *Manager) setPublished(published *Build) {
	m.publishedMu.Lock()
	m.published, m.publishedAt = published, m.now()
	m.publishedMu.Unlock()
}

func stepStatus(b Build, step string) StepStatus {
	for _, result := range b.Steps {
		if result.Step == step {
			return result.Status
		}
	}
	return ""
}
