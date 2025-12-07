package cron

import (
	"context"
	"testing"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewJobRegistry(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()

	require.NotNil(t, registry)
	assert.NotNil(t, registry.jobs)
	assert.NotNil(t, registry.validator)
	assert.Empty(t, registry.jobs)
}

func TestJobRegistry_RegisterJob_Success(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}
	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Schedule: "0 */5 * * * *",
		Timeout:  "5m",
		Enabled:  true,
	}

	metadata, err := registry.RegisterJob(ctx, "test-job", handler, jobConfig)

	require.NoError(t, err)
	require.NotNil(t, metadata)
	assert.Equal(t, "test-job", metadata.Name)
	assert.NotEmpty(t, metadata.ID)
	assert.True(t, metadata.Enabled)
	assert.Equal(t, 5*time.Minute, metadata.Timeout)
	assert.NotNil(t, metadata.Schedule)
	assert.NotNil(t, metadata.Handler)
	assert.NotZero(t, metadata.RegisteredAt)
}

func TestJobRegistry_RegisterJob_EmptyName(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}
	jobConfig := config.ConfigCronJobsProcessContractDiff{}

	metadata, err := registry.RegisterJob(ctx, "", handler, jobConfig)

	require.Error(t, err)
	assert.Nil(t, metadata)
	assert.Contains(t, err.Error(), "job name cannot be empty")
}

func TestJobRegistry_RegisterJob_NilHandler(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	jobConfig := config.ConfigCronJobsProcessContractDiff{}

	metadata, err := registry.RegisterJob(ctx, "test-job", nil, jobConfig)

	require.Error(t, err)
	assert.Nil(t, metadata)
	assert.Contains(t, err.Error(), "job handler cannot be nil")
}

func TestJobRegistry_RegisterJob_NilConfig(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}

	metadata, err := registry.RegisterJob(ctx, "test-job", handler, nil)

	require.Error(t, err)
	assert.Nil(t, metadata)
	assert.Contains(t, err.Error(), "job config cannot be nil")
}

func TestJobRegistry_RegisterJob_DuplicateName(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}
	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Schedule: "0 */5 * * * *",
	}

	// First registration
	_, err := registry.RegisterJob(ctx, "test-job", handler, jobConfig)
	require.NoError(t, err)

	// Duplicate registration
	metadata, err := registry.RegisterJob(ctx, "test-job", handler, jobConfig)

	require.Error(t, err)
	assert.Nil(t, metadata)
	assert.Contains(t, err.Error(), "already registered")
}

func TestJobRegistry_RegisterJob_InvalidSchedule(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}
	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Schedule: "invalid-schedule",
	}

	metadata, err := registry.RegisterJob(ctx, "test-job", handler, jobConfig)

	require.Error(t, err)
	assert.Nil(t, metadata)
	assert.Contains(t, err.Error(), "invalid schedule")
}

func TestJobRegistry_RegisterJob_NoSchedule(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}
	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Schedule: "",
		Enabled:  true,
	}

	metadata, err := registry.RegisterJob(ctx, "test-job", handler, jobConfig)

	require.NoError(t, err)
	require.NotNil(t, metadata)
	assert.Nil(t, metadata.Schedule)
}

func TestJobRegistry_GetJob_Exists(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}
	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Schedule: "0 */5 * * * *",
	}

	_, err := registry.RegisterJob(ctx, "test-job", handler, jobConfig)
	require.NoError(t, err)

	job, exists := registry.GetJob("test-job")

	assert.True(t, exists)
	assert.NotNil(t, job)
	assert.Equal(t, "test-job", job.Name)
}

func TestJobRegistry_GetJob_NotExists(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()

	job, exists := registry.GetJob("non-existent-job")

	assert.False(t, exists)
	assert.Nil(t, job)
}

func TestJobRegistry_GetAllJobs(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}

	jobs := []string{"job1", "job2", "job3"}
	for _, jobName := range jobs {
		jobConfig := config.ConfigCronJobsProcessContractDiff{
			Schedule: "0 */5 * * * *",
		}
		_, err := registry.RegisterJob(ctx, jobName, handler, jobConfig)
		require.NoError(t, err)
	}

	allJobs := registry.GetAllJobs()

	assert.Len(t, allJobs, 3)
	for _, jobName := range jobs {
		assert.Contains(t, allJobs, jobName)
	}
}

func TestJobRegistry_GetEnabledJobs(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}

	// Register enabled job
	enabledConfig := config.ConfigCronJobsProcessContractDiff{
		Schedule: "0 */5 * * * *",
		Enabled:  true,
	}
	_, err := registry.RegisterJob(ctx, "enabled-job", handler, enabledConfig)
	require.NoError(t, err)

	// Register disabled job
	disabledConfig := config.ConfigCronJobsProcessContractDiff{
		Schedule: "0 */5 * * * *",
		Enabled:  false,
	}
	_, err = registry.RegisterJob(ctx, "disabled-job", handler, disabledConfig)
	require.NoError(t, err)

	enabledJobs := registry.GetEnabledJobs()

	assert.Len(t, enabledJobs, 1)
	assert.Contains(t, enabledJobs, "enabled-job")
	assert.NotContains(t, enabledJobs, "disabled-job")
}

func TestJobRegistry_UnregisterJob_Success(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}
	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Schedule: "0 */5 * * * *",
	}

	_, err := registry.RegisterJob(ctx, "test-job", handler, jobConfig)
	require.NoError(t, err)

	err = registry.UnregisterJob(ctx, "test-job")

	require.NoError(t, err)

	job, exists := registry.GetJob("test-job")
	assert.False(t, exists)
	assert.Nil(t, job)
}

func TestJobRegistry_UnregisterJob_NotFound(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()

	err := registry.UnregisterJob(ctx, "non-existent-job")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestJobRegistry_ValidateAllSchedules_Success(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}

	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Schedule: "0 */5 * * * *",
	}
	_, err := registry.RegisterJob(ctx, "test-job", handler, jobConfig)
	require.NoError(t, err)

	err = registry.ValidateAllSchedules()

	require.NoError(t, err)
}

func TestJobRegistry_ValidateAllSchedules_Empty(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()

	err := registry.ValidateAllSchedules()

	require.NoError(t, err)
}

func TestJobRegistry_GetJobsCount(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}

	assert.Equal(t, 0, registry.GetJobsCount())

	for i := range 3 {
		jobConfig := config.ConfigCronJobsProcessContractDiff{
			Schedule: "0 */5 * * * *",
		}
		_, err := registry.RegisterJob(ctx, "job-"+string(rune('A'+i)), handler, jobConfig)
		require.NoError(t, err)
	}

	assert.Equal(t, 3, registry.GetJobsCount())
}

func TestJobRegistry_GetEnabledJobsCount(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()
	handler := func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {}

	// Register 2 enabled and 1 disabled
	for i := range 2 {
		enabledConfig := config.ConfigCronJobsProcessContractDiff{
			Schedule: "0 */5 * * * *",
			Enabled:  true,
		}
		_, err := registry.RegisterJob(ctx, "enabled-"+string(rune('A'+i)), handler, enabledConfig)
		require.NoError(t, err)
	}

	disabledConfig := config.ConfigCronJobsProcessContractDiff{
		Schedule: "0 */5 * * * *",
		Enabled:  false,
	}
	_, err := registry.RegisterJob(ctx, "disabled", handler, disabledConfig)
	require.NoError(t, err)

	assert.Equal(t, 2, registry.GetEnabledJobsCount())
}

func TestJobRegistry_getJobSchedule_AllJobTypes(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()

	testCases := []struct {
		name           string
		config         config.JobConfig
		expectSchedule string
	}{
		{
			name:           "ProcessContractDiff",
			config:         config.ConfigCronJobsProcessContractDiff{Schedule: "0 */5 * * * *"},
			expectSchedule: "0 */5 * * * *",
		},
		{
			name:           "ProcessDumpingContracts",
			config:         config.ConfigCronJobsProcessDumpingContracts{Schedule: "0 */10 * * * *"},
			expectSchedule: "0 */10 * * * *",
		},
		{
			name:           "ProcessFrequentCobidders",
			config:         config.ConfigCronJobsProcessFrequentCobidders{Schedule: "0 0 * * * *"},
			expectSchedule: "0 0 * * * *",
		},
		{
			name:           "ProcessMinimalDumpingContracts",
			config:         config.ConfigCronJobsProcessMinimalDumpingContracts{Schedule: "0 */15 * * * *"},
			expectSchedule: "0 */15 * * * *",
		},
		{
			name:           "ProcessPairs",
			config:         config.ConfigCronJobsProcessPairs{Schedule: "0 */20 * * * *"},
			expectSchedule: "0 */20 * * * *",
		},
		{
			name:           "ProcessProblematicContracts",
			config:         config.ConfigCronJobsProcessProblematicContracts{Schedule: "0 */30 * * * *"},
			expectSchedule: "0 */30 * * * *",
		},
		{
			name:           "ProcessUnloadRequests",
			config:         config.ConfigCronJobsProcessUnloadRequests{Schedule: "0 */2 * * * *"},
			expectSchedule: "0 */2 * * * *",
		},
		{
			name:           "SyncContracts",
			config:         config.ConfigCronJobsSyncContracts{Schedule: "0 0 0 * * *"},
			expectSchedule: "0 0 0 * * *",
		},
		{
			name:           "TelegramBot no schedule",
			config:         config.ConfigCronJobsTelegramBot{},
			expectSchedule: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			schedule := registry.getJobSchedule(tc.config)

			assert.Equal(t, tc.expectSchedule, schedule)
		})
	}
}

func TestJobRegistry_parseTimeout_AllJobTypes(t *testing.T) {
	t.Parallel()

	registry := NewJobRegistry()
	ctx := context.Background()

	testCases := []struct {
		name          string
		config        config.JobConfig
		expectTimeout time.Duration
	}{
		{
			name:          "ProcessContractDiff",
			config:        config.ConfigCronJobsProcessContractDiff{Timeout: "5m"},
			expectTimeout: 5 * time.Minute,
		},
		{
			name:          "ProcessDumpingContracts",
			config:        config.ConfigCronJobsProcessDumpingContracts{Timeout: "10m"},
			expectTimeout: 10 * time.Minute,
		},
		{
			name:          "ProcessFrequentCobidders",
			config:        config.ConfigCronJobsProcessFrequentCobidders{Timeout: "15m"},
			expectTimeout: 15 * time.Minute,
		},
		{
			name:          "ProcessMinimalDumpingContracts",
			config:        config.ConfigCronJobsProcessMinimalDumpingContracts{Timeout: "20m"},
			expectTimeout: 20 * time.Minute,
		},
		{
			name:          "ProcessPairs",
			config:        config.ConfigCronJobsProcessPairs{Timeout: "30m"},
			expectTimeout: 30 * time.Minute,
		},
		{
			name:          "ProcessProblematicContracts",
			config:        config.ConfigCronJobsProcessProblematicContracts{Timeout: "1h"},
			expectTimeout: time.Hour,
		},
		{
			name:          "ProcessUnloadRequests",
			config:        config.ConfigCronJobsProcessUnloadRequests{Timeout: "2h"},
			expectTimeout: 2 * time.Hour,
		},
		{
			name:          "ResyncContracts",
			config:        config.ConfigCronJobsResyncContracts{Timeout: "4h"},
			expectTimeout: 4 * time.Hour,
		},
		{
			name:          "SyncContracts",
			config:        config.ConfigCronJobsSyncContracts{Timeout: "3h"},
			expectTimeout: 3 * time.Hour,
		},
		{
			name:          "Empty timeout",
			config:        config.ConfigCronJobsProcessContractDiff{Timeout: ""},
			expectTimeout: 0,
		},
		{
			name:          "Invalid timeout format",
			config:        config.ConfigCronJobsProcessContractDiff{Timeout: "invalid"},
			expectTimeout: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			timeout := registry.parseTimeout(ctx, tc.config)

			assert.Equal(t, tc.expectTimeout, timeout)
		})
	}
}

func TestJobMetadata_Fields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	schedule := &ValidatedSchedule{
		Original: "0 */5 * * * *",
	}

	metadata := &JobMetadata{
		ID:           "test-id",
		Name:         "test-job",
		Handler:      nil,
		Config:       config.ConfigCronJobsProcessContractDiff{},
		Schedule:     schedule,
		Timeout:      5 * time.Minute,
		Enabled:      true,
		RegisteredAt: now,
	}

	assert.Equal(t, "test-id", metadata.ID)
	assert.Equal(t, "test-job", metadata.Name)
	assert.Equal(t, schedule, metadata.Schedule)
	assert.Equal(t, 5*time.Minute, metadata.Timeout)
	assert.True(t, metadata.Enabled)
	assert.Equal(t, now, metadata.RegisteredAt)
}
