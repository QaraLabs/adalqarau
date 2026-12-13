package build

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// errDropped distinguishes a build removed by retention from one that never
// existed, so its identifier is not reused for different data.
var errDropped = errors.New("build was dropped")

type buildRow struct {
	BuildID     string     `ch:"build_id"`
	Status      string     `ch:"status"`
	CreatedAt   time.Time  `ch:"created_at"`
	PublishedAt *time.Time `ch:"published_at"`
}

func (row buildRow) build() Build {
	return Build{
		ID:          row.BuildID,
		Status:      Status(row.Status),
		CreatedAt:   row.CreatedAt,
		PublishedAt: row.PublishedAt,
	}
}

type stepRow struct {
	Step       string     `ch:"step"`
	Status     string     `ch:"status"`
	Rows       uint64     `ch:"rows"`
	StartedAt  time.Time  `ch:"started_at"`
	FinishedAt *time.Time `ch:"finished_at"`
	Error      string     `ch:"error"`
}

func (m *Manager) load(ctx context.Context, buildID string) (Build, error) {
	var builds []buildRow
	const buildQuery = `
SELECT build_id, status, created_at, published_at
FROM builds FINAL
WHERE build_id = ?`
	if err := m.db.Select(ctx, &builds, buildQuery, buildID); err != nil {
		return Build{}, fmt.Errorf("load build %s: %w", buildID, err)
	}
	if len(builds) == 0 {
		return Build{}, ErrNotFound
	}
	loaded := builds[0].build()
	if loaded.Status == statusDropped {
		return Build{}, errDropped
	}

	steps, err := m.loadSteps(ctx, buildID)
	if err != nil {
		return Build{}, err
	}
	loaded.Steps = steps
	return loaded, nil
}

func (m *Manager) loadSteps(ctx context.Context, buildID string) ([]StepResult, error) {
	var steps []stepRow
	const stepQuery = `
SELECT step, status, rows, started_at, finished_at, error
FROM build_steps FINAL
WHERE build_id = ?`
	if err := m.db.Select(ctx, &steps, stepQuery, buildID); err != nil {
		return nil, fmt.Errorf("load steps of build %s: %w", buildID, err)
	}
	recorded := make(map[string]stepRow, len(steps))
	for _, row := range steps {
		recorded[row.Step] = row
	}
	// Steps are reported in declaration order, which is also a valid run order.
	result := make([]StepResult, 0, len(steps))
	for _, name := range m.stepOrder {
		row, ok := recorded[name]
		if !ok {
			continue
		}
		result = append(result, StepResult{
			Step:       row.Step,
			Status:     StepStatus(row.Status),
			Rows:       row.Rows,
			StartedAt:  row.StartedAt,
			FinishedAt: row.FinishedAt,
			Error:      row.Error,
		})
	}
	return result, nil
}

func (m *Manager) saveBuild(ctx context.Context, b Build) error {
	const insert = `
INSERT INTO builds (build_id, status, created_at, published_at, version)
VALUES (?, ?, ?, ?, ?)`
	err := m.db.Exec(ctx, insert, b.ID, string(b.Status), b.CreatedAt, b.PublishedAt, m.version())
	if err != nil {
		return fmt.Errorf("save build %s: %w", b.ID, err)
	}
	return nil
}

func (m *Manager) saveStep(ctx context.Context, buildID string, result StepResult) error {
	const insert = `
INSERT INTO build_steps (build_id, step, status, rows, started_at, finished_at, error, version)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	err := m.db.Exec(ctx, insert,
		buildID, result.Step, string(result.Status), result.Rows,
		result.StartedAt, result.FinishedAt, result.Error, m.version(),
	)
	if err != nil {
		return fmt.Errorf("save step %s of build %s: %w", result.Step, buildID, err)
	}
	return nil
}

// version orders registry rows of the same key; the latest write wins.
func (m *Manager) version() uint64 {
	return uint64(m.now().UnixNano())
}

// prune drops published builds beyond the retention count and open builds
// older than the abandonment TTL. The caller holds mu.
func (m *Manager) prune(ctx context.Context) error {
	var rows []buildRow
	const query = `
SELECT build_id, status, created_at, published_at
FROM builds FINAL
WHERE status != 'dropped'
ORDER BY published_at DESC, build_id DESC`
	if err := m.db.Select(ctx, &rows, query); err != nil {
		return fmt.Errorf("list builds: %w", err)
	}

	var expired []Build
	published := 0
	for _, row := range rows {
		candidate := row.build()
		switch candidate.Status {
		case StatusPublished:
			published++
			if published > m.retention {
				expired = append(expired, candidate)
			}
		case StatusOpen:
			if m.openBuildTTL > 0 && m.now().Sub(candidate.CreatedAt) > m.openBuildTTL {
				expired = append(expired, candidate)
			}
		}
	}

	var failures []error
	for _, candidate := range expired {
		// The registry row is written first: a build marked dropped whose
		// database survives a crash is unreachable, never half-readable.
		candidate.Status = statusDropped
		if err := m.saveBuild(ctx, candidate); err != nil {
			failures = append(failures, err)
			continue
		}
		if err := m.db.Exec(ctx, m.db.Render("DROP DATABASE IF EXISTS ${build}", candidate.ID)); err != nil {
			failures = append(failures, fmt.Errorf("drop database of build %s: %w", candidate.ID, err))
			continue
		}
		m.logger.InfoContext(ctx, "dropped build", slog.String("build_id", candidate.ID))
	}
	if len(expired) > 0 {
		m.clearPublishedByID()
	}
	return errors.Join(failures...)
}
