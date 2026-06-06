package job_failure

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultSummaryInterval = 1 * time.Hour
	defaultMaxFailureCount = 5
	maxErrorsStored        = 5
)

// FailureRecord represents a job failure instance.
type FailureRecord struct {
	JobName    string
	JobID      string
	Error      error
	Timestamp  time.Time
	AttemptNum int
	MaxRetries int
	IsFinal    bool
}

// FailureSummary represents aggregated failure information.
type FailureSummary struct {
	JobName       string
	FailureCount  int
	FirstFailure  time.Time
	LastFailure   time.Time
	Errors        []string
	DeadLetterred bool
}

// FailureTracker manages job failure tracking and dead-letter parking.
type FailureTracker struct {
	mu              sync.RWMutex
	failures        map[string][]*FailureRecord // key: jobName (in-memory cache)
	summaries       map[string]*FailureSummary  // key: jobName (in-memory cache)
	telegramAdapter *telegram.Adapter
	summaryInterval time.Duration
	maxFailureCount int
	deadLetterJobs  map[string]bool // key: jobName (in-memory cache)
	repository      *Repository     // persistent storage
	persistent      bool            // whether persistence is enabled
}

// Config holds configuration for the failure tracker.
type Config struct {
	TelegramAdapter *telegram.Adapter
	SummaryInterval time.Duration // How often to send summary notifications
	MaxFailureCount int           // Max failures before dead-lettering
	Pool            *pgxpool.Pool // Database pool for persistence (optional)
}

// DefaultConfig returns a default configuration.
func DefaultConfig() *Config {
	return &Config{
		SummaryInterval: defaultSummaryInterval,
		MaxFailureCount: defaultMaxFailureCount,
	}
}

// NewFailureTracker creates a new failure tracker.
func NewFailureTracker(cfg *Config) *FailureTracker {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	ft := &FailureTracker{
		failures:        make(map[string][]*FailureRecord),
		summaries:       make(map[string]*FailureSummary),
		telegramAdapter: cfg.TelegramAdapter,
		summaryInterval: cfg.SummaryInterval,
		maxFailureCount: cfg.MaxFailureCount,
		deadLetterJobs:  make(map[string]bool),
		persistent:      cfg.Pool != nil,
	}

	if cfg.Pool != nil {
		ft.repository = NewRepository(cfg.Pool)
	}

	return ft
}

// LoadStateFromDB loads failure state from the database on startup.
// This should be called once when the scheduler starts.
func (ft *FailureTracker) LoadStateFromDB(ctx context.Context) error {
	const op = "job_failure.FailureTracker.LoadStateFromDB"

	if !ft.persistent || ft.repository == nil {
		return nil
	}

	state, err := ft.repository.LoadState(ctx)
	if err != nil {
		return fmt.Errorf("%s: failed to load failure state from DB: %w", op, err)
	}

	ft.mu.Lock()
	defer ft.mu.Unlock()

	for jobName, record := range state {
		// Restore dead-letter status
		if record.DeadLettered {
			ft.deadLetterJobs[jobName] = true
		}

		// Restore summary
		ft.summaries[jobName] = &FailureSummary{
			JobName:       record.JobName,
			FailureCount:  record.FailureCount,
			FirstFailure:  record.FirstFailureAt,
			LastFailure:   record.LastFailureAt,
			Errors:        []string{record.ErrorMessage},
			DeadLetterred: record.DeadLettered,
		}
	}

	logger.Info(ctx, "Loaded job failure state from database",
		slog.String("operation", op),
		slog.Int("dead_lettered_count", len(ft.deadLetterJobs)),
		slog.Int("failure_summaries", len(ft.summaries)))

	return nil
}

// RecordFailure records a job failure and determines if the job should be dead-lettered.
func (ft *FailureTracker) RecordFailure(ctx context.Context, record *FailureRecord) bool {
	const op = "job_failure.FailureTracker.RecordFailure"

	ft.mu.Lock()
	defer ft.mu.Unlock()

	// Check if job is already dead-lettered
	if ft.deadLetterJobs[record.JobName] {
		logger.Warn(ctx, "Job is already dead-lettered, ignoring failure",
			slog.String("operation", op),
			slog.String("job", record.JobName))
		return true
	}

	// Persist to database if enabled
	var failureCount int
	if ft.persistent && ft.repository != nil {
		errorMsg := ""
		if record.Error != nil {
			errorMsg = record.Error.Error()
		}
		dbRecord, err := ft.repository.RecordFailure(ctx, record.JobName, record.JobID, errorMsg)
		if err != nil {
			logger.Error(ctx, "Failed to persist job failure to database",
				slog.String("operation", op),
				slog.String("job", record.JobName),
				logger.WithError(err))
		} else {
			failureCount = dbRecord.FailureCount
		}
	}

	// Add failure record to in-memory cache
	ft.failures[record.JobName] = append(ft.failures[record.JobName], record)

	// Update summary
	ft.updateSummary(record)

	// Use database failure count if available
	summary := ft.summaries[record.JobName]
	if ft.persistent && failureCount > 0 {
		summary.FailureCount = failureCount
	}

	// Check if we should dead-letter this job
	if summary.FailureCount >= ft.maxFailureCount && !summary.DeadLetterred {
		ft.deadLetterJob(ctx, record.JobName)
		return true
	}

	// Log the failure
	logger.Error(ctx, "Job failure recorded",
		slog.String("operation", op),
		slog.String("job", record.JobName),
		slog.String("job_id", record.JobID),
		slog.Int("attempt", record.AttemptNum),
		slog.Int("failure_count", summary.FailureCount),
		logger.WithError(record.Error))

	return false
}

// updateSummary updates the failure summary for a job.
func (ft *FailureTracker) updateSummary(record *FailureRecord) {
	summary, exists := ft.summaries[record.JobName]
	if !exists {
		summary = &FailureSummary{
			JobName:      record.JobName,
			FailureCount: 0,
			FirstFailure: record.Timestamp,
			Errors:       make([]string, 0),
		}
		ft.summaries[record.JobName] = summary
	}

	summary.FailureCount++
	summary.LastFailure = record.Timestamp

	// Add unique errors only
	errorStr := record.Error.Error()
	found := false
	for _, existingError := range summary.Errors {
		if existingError == errorStr {
			found = true
			break
		}
	}
	if !found {
		summary.Errors = append(summary.Errors, errorStr)
		// Limit error list size
		if len(summary.Errors) > maxErrorsStored {
			summary.Errors = summary.Errors[:maxErrorsStored]
		}
	}
}

// deadLetterJob marks a job as dead-lettered and sends notification.
func (ft *FailureTracker) deadLetterJob(ctx context.Context, jobName string) {
	ft.deadLetterJobs[jobName] = true
	summary := ft.summaries[jobName]
	summary.DeadLetterred = true

	// Persist to database if enabled
	if ft.persistent && ft.repository != nil {
		if err := ft.repository.MarkDeadLettered(ctx, jobName); err != nil {
			logger.Error(ctx, "Failed to persist dead-letter status to database",
				slog.String("job", jobName),
				logger.WithError(err))
		}
	}

	logger.Error(ctx, "Job dead-lettered due to excessive failures",
		slog.String("job", jobName),
		slog.Int("failure_count", summary.FailureCount),
		slog.Int("max_failures", ft.maxFailureCount))

	// Send Telegram notification if available
	if ft.telegramAdapter != nil {
		message := fmt.Sprintf(
			"🚨 *Job Dead-Lettered*\n\n"+
				"Job: `%s`\n"+
				"Failure Count: %d\n"+
				"Max Allowed: %d\n"+
				"Time Range: %s - %s\n\n"+
				"Recent Errors:\n%s",
			jobName,
			summary.FailureCount,
			ft.maxFailureCount,
			formatters.FormatTimeInKazakhstanTZ(summary.FirstFailure),
			formatters.FormatTimeInKazakhstanTZ(summary.LastFailure),
			ft.formatErrors(summary.Errors),
		)

		err := ft.telegramAdapter.SendMessageWithFormat(ctx, message, nil, "Markdown")
		if err != nil {
			logger.Error(ctx, "Failed to send dead-letter notification",
				slog.String("job", jobName),
				logger.WithError(err))
		}
	}
}

// formatErrors formats error list for display.
func (ft *FailureTracker) formatErrors(errors []string) string {
	result := ""
	for i, err := range errors {
		if i > 0 {
			result += "\n"
		}
		result += fmt.Sprintf("• `%s`", err)
	}
	return result
}

// IsDeadLettered checks if a job is dead-lettered.
func (ft *FailureTracker) IsDeadLettered(jobName string) bool {
	ft.mu.RLock()
	defer ft.mu.RUnlock()
	return ft.deadLetterJobs[jobName]
}

// GetSummary returns the failure summary for a job.
func (ft *FailureTracker) GetSummary(jobName string) *FailureSummary {
	ft.mu.RLock()
	defer ft.mu.RUnlock()
	summary, exists := ft.summaries[jobName]
	if !exists {
		return nil
	}
	// Return a copy to avoid race conditions
	copyErrors := make([]string, len(summary.Errors))
	copy(copyErrors, summary.Errors)
	return &FailureSummary{
		JobName:       summary.JobName,
		FailureCount:  summary.FailureCount,
		FirstFailure:  summary.FirstFailure,
		LastFailure:   summary.LastFailure,
		Errors:        copyErrors,
		DeadLetterred: summary.DeadLetterred,
	}
}

// GetAllSummaries returns all failure summaries.
func (ft *FailureTracker) GetAllSummaries() map[string]*FailureSummary {
	ft.mu.RLock()
	defer ft.mu.RUnlock()

	result := make(map[string]*FailureSummary)
	for jobName, summary := range ft.summaries {
		copyErrors := make([]string, len(summary.Errors))
		copy(copyErrors, summary.Errors)
		result[jobName] = &FailureSummary{
			JobName:       summary.JobName,
			FailureCount:  summary.FailureCount,
			FirstFailure:  summary.FirstFailure,
			LastFailure:   summary.LastFailure,
			Errors:        copyErrors,
			DeadLetterred: summary.DeadLetterred,
		}
	}
	return result
}

// ResetJob resets the failure tracking for a job (useful for manual recovery).
func (ft *FailureTracker) ResetJob(ctx context.Context, jobName string) {
	const op = "job_failure.FailureTracker.ResetJob"

	ft.mu.Lock()
	defer ft.mu.Unlock()

	// Persist reset to database if enabled
	if ft.persistent && ft.repository != nil {
		if err := ft.repository.ResetJob(ctx, jobName); err != nil {
			logger.Error(ctx, "Failed to persist job reset to database",
				slog.String("operation", op),
				slog.String("job", jobName),
				logger.WithError(err))
		}
	}

	delete(ft.failures, jobName)
	delete(ft.summaries, jobName)
	delete(ft.deadLetterJobs, jobName)

	logger.Info(ctx, "Job failure tracking reset",
		slog.String("operation", op),
		slog.String("job", jobName))
}

// SendPeriodicSummary sends a summary of all job failures via Telegram.
func (ft *FailureTracker) SendPeriodicSummary(ctx context.Context) error {
	const op = "job_failure.FailureTracker.SendPeriodicSummary"

	if ft.telegramAdapter == nil {
		return nil
	}

	ft.mu.RLock()
	summaries := ft.GetAllSummaries()
	ft.mu.RUnlock()

	if len(summaries) == 0 {
		return nil
	}

	message := "📊 *Job Failure Summary*\n\n"
	hasFailures := false

	for jobName, summary := range summaries {
		if summary.FailureCount > 0 {
			hasFailures = true
			status := "⚠️"
			if summary.DeadLetterred {
				status = "💀"
			}
			message += fmt.Sprintf(
				"%s `%s`: %d failures\n",
				status, jobName, summary.FailureCount,
			)
		}
	}

	if !hasFailures {
		message += "✅ No job failures in the last period"
	}

	if err := ft.telegramAdapter.SendMessageWithFormat(ctx, message, nil, "Markdown"); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// StartPeriodicSummary starts a background goroutine that sends periodic summaries.
func (ft *FailureTracker) StartPeriodicSummary(ctx context.Context) {
	const op = "job_failure.FailureTracker.StartPeriodicSummary"

	if ft.telegramAdapter == nil || ft.summaryInterval <= 0 {
		return
	}

	go func() {
		ticker := time.NewTicker(ft.summaryInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := ft.SendPeriodicSummary(ctx); err != nil {
					logger.Error(ctx, "Failed to send periodic job failure summary",
						slog.String("operation", op),
						logger.WithError(err))
				}
			}
		}
	}()

	logger.Info(ctx, "Periodic job failure summary started",
		slog.String("operation", op),
		slog.String("interval", ft.summaryInterval.String()))
}
