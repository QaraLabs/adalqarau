package job_failure

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/DACA-Project/daca-api/internal/adapter/telegram"
	"github.com/DACA-Project/daca-api/internal/tools/formatters"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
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
	failures        map[string][]*FailureRecord // key: jobName
	summaries       map[string]*FailureSummary  // key: jobName
	telegramAdapter *telegram.Adapter
	summaryInterval time.Duration
	maxFailureCount int
	deadLetterJobs  map[string]bool // key: jobName
}

// Config holds configuration for the failure tracker.
type Config struct {
	TelegramAdapter *telegram.Adapter
	SummaryInterval time.Duration // How often to send summary notifications
	MaxFailureCount int           // Max failures before dead-lettering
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

	return &FailureTracker{
		failures:        make(map[string][]*FailureRecord),
		summaries:       make(map[string]*FailureSummary),
		telegramAdapter: cfg.TelegramAdapter,
		summaryInterval: cfg.SummaryInterval,
		maxFailureCount: cfg.MaxFailureCount,
		deadLetterJobs:  make(map[string]bool),
	}
}

// RecordFailure records a job failure and determines if the job should be dead-lettered.
func (ft *FailureTracker) RecordFailure(ctx context.Context, record *FailureRecord) bool {
	ft.mu.Lock()
	defer ft.mu.Unlock()

	// Check if job is already dead-lettered
	if ft.deadLetterJobs[record.JobName] {
		logger.Warn(ctx, "Job is already dead-lettered, ignoring failure",
			logger.WithString("job", record.JobName))
		return true
	}

	// Add failure record
	if ft.failures[record.JobName] == nil {
		ft.failures[record.JobName] = make([]*FailureRecord, 0)
	}
	ft.failures[record.JobName] = append(ft.failures[record.JobName], record)

	// Update summary
	ft.updateSummary(record)

	// Check if we should dead-letter this job
	summary := ft.summaries[record.JobName]
	if summary.FailureCount >= ft.maxFailureCount && !summary.DeadLetterred {
		ft.deadLetterJob(ctx, record.JobName)
		return true
	}

	// Log the failure
	logger.Error(ctx, "Job failure recorded",
		logger.WithString("job", record.JobName),
		logger.WithString("job_id", record.JobID),
		logger.WithInt("attempt", record.AttemptNum),
		logger.WithInt("failure_count", summary.FailureCount),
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

	logger.Error(ctx, "Job dead-lettered due to excessive failures",
		logger.WithString("job", jobName),
		logger.WithInt("failure_count", summary.FailureCount),
		logger.WithInt("max_failures", ft.maxFailureCount))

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
				logger.WithString("job", jobName),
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
	ft.mu.Lock()
	defer ft.mu.Unlock()

	delete(ft.failures, jobName)
	delete(ft.summaries, jobName)
	delete(ft.deadLetterJobs, jobName)

	logger.Info(ctx, "Job failure tracking reset",
		logger.WithString("job", jobName))
}

// SendPeriodicSummary sends a summary of all job failures via Telegram.
func (ft *FailureTracker) SendPeriodicSummary(ctx context.Context) error {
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

	return ft.telegramAdapter.SendMessageWithFormat(ctx, message, nil, "Markdown")
}

// StartPeriodicSummary starts a background goroutine that sends periodic summaries.
func (ft *FailureTracker) StartPeriodicSummary(ctx context.Context) {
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
						logger.WithError(err))
				}
			}
		}
	}()

	logger.Info(ctx, "Periodic job failure summary started",
		logger.WithString("interval", ft.summaryInterval.String()))
}
