package jobs

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

// repositoryConfig reads config.yaml without environment expansion.
func repositoryConfig(t *testing.T) *config.Config {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	require.True(t, ok)
	data, err := os.ReadFile(filepath.Join(filepath.Dir(filename), "../../../config/config.yaml"))
	require.NoError(t, err)
	var cfg config.Config
	require.NoError(t, yaml.Unmarshal(data, &cfg))
	return &cfg
}

func TestEveryConfiguredJobIsInTheCatalog(t *testing.T) {
	t.Parallel()

	cfg := repositoryConfig(t)
	jobs := reflect.ValueOf(cfg.Cron.Jobs)
	kinds := make(map[string]bool)
	for _, job := range scheduledJobs(cfg) {
		kinds[job.kind] = true
		args := job.args(time.Now())
		assert.Equal(t, job.kind, args.Kind(), "args of %s", job.kind)
	}
	for i := range jobs.NumField() {
		tag := jobs.Type().Field(i).Tag.Get("yaml")
		assert.Truef(t, kinds[tag], "config.yaml job %q has no catalog entry", tag)
	}
	assert.Len(t, kinds, jobs.NumField())
}

func TestPeriodicJobsSkipNightlyStepsAndDisabledJobs(t *testing.T) {
	t.Parallel()

	cfg := repositoryConfig(t)
	cfg.Cron.Jobs.MonitorOperations.Enabled = false
	periodic, err := periodicJobs(cfg, time.UTC)
	require.NoError(t, err)

	expected := 0
	for _, job := range scheduledJobs(cfg) {
		if !job.nightlyStep && job.config.IsEnabled() && job.config.GetSchedule() != "" {
			expected++
		}
		if job.nightlyStep {
			assert.Emptyf(t, job.config.GetSchedule(), "nightly step %s has its own schedule", job.kind)
		}
	}
	assert.Len(t, periodic, expected)
}

func TestScheduledJobsRunOneAtATime(t *testing.T) {
	t.Parallel()

	for _, job := range scheduledJobs(repositoryConfig(t)) {
		params := job.insert(time.Now())
		assert.Equal(t, job.queue, params.InsertOpts.Queue)
		assert.ElementsMatch(t, activeStates, params.InsertOpts.UniqueOpts.ByState, job.kind)
		assert.Positive(t, params.InsertOpts.MaxAttempts, job.kind)
	}
}
