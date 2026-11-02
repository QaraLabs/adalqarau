package registry

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	robfigcron "github.com/robfig/cron/v3"
	"gopkg.in/yaml.v3"
)

func TestRegistryContract(t *testing.T) {
	cfg := &config.Config{}
	jobs := All(cfg)
	expectedNames := []string{
		"build_analytics",
		"cleanup_expired_cache",
		"cleanup_expired_exports",
		"collect_enstru_prices",
		"compare_ows_journal_shadow",
		"monitor_operations",
		"nightly_analysis",
		"sync_contracts",
		"sync_active_tenders",
		"sync_rnu_registry",
	}
	sort.Strings(expectedNames)
	actualNames := make([]string, 0, len(jobs))
	for _, job := range jobs {
		actualNames = append(actualNames, job.Name)
	}
	sort.Strings(actualNames)
	if !slices.Equal(actualNames, expectedNames) {
		t.Fatalf("job names = %v, want %v", actualNames, expectedNames)
	}
	for _, name := range expectedNames {
		if job, err := Find(cfg, name); err != nil || job.Name != name {
			t.Errorf("Find(%q) = (%q, %v)", name, job.Name, err)
		} else if job.Config == nil || job.Handler == nil || job.Queue == "" {
			t.Errorf("Find(%q) returned incomplete job", name)
		}
	}
	if _, err := Find(cfg, "unknown"); err == nil {
		t.Fatal("Find(unknown) returned nil error")
	}
}

func loadRepositoryConfig(t *testing.T) *config.Config {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test file path")
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(filename), "../../../../config/config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg config.Config
	if err = yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	return &cfg
}

func TestNightlyPipelineBuildsAnalyticsAfterReferencePrices(t *testing.T) {
	cfg := loadRepositoryConfig(t)
	// The order is a property of the catalog, so it is checked with every
	// job on, including those production has switched off.
	for _, job := range reflect.ValueOf(&cfg.Cron.Jobs).Elem().Fields() {
		if enabled := job.FieldByName("Enabled"); enabled.IsValid() && enabled.Kind() == reflect.Bool {
			enabled.SetBool(true)
		}
	}
	if cfg.Cron.Scheduler.Timezone != "Asia/Almaty" {
		t.Fatalf("scheduler timezone = %q, want Asia/Almaty", cfg.Cron.Scheduler.Timezone)
	}

	for _, job := range All(cfg) {
		if job.Queue != QueueAnalysis {
			continue
		}
		if job.Nightly == nil {
			t.Errorf("%s is an analysis job outside the nightly pipeline", job.Name)
		}
		if job.Config.GetSchedule() != "" {
			t.Errorf("%s has its own schedule %q; pipeline steps start from dependencies", job.Name, job.Config.GetSchedule())
		}
	}

	for _, night := range []struct {
		weekday     time.Weekday
		wantSteps   int
		priceInputs []string
	}{
		{time.Sunday, 2, []string{"collect_enstru_prices"}},
		{time.Wednesday, 1, []string{}},
	} {
		steps := NightlySteps(cfg, night.weekday)
		if len(steps) != night.wantSteps {
			t.Errorf("%s night has %d steps, want %d", night.weekday, len(steps), night.wantSteps)
		}
		byName := make(map[string][]string, len(steps))
		for _, step := range steps {
			byName[step.JobName] = step.DependsOn
		}
		if !slices.Equal(byName["build_analytics"], night.priceInputs) {
			t.Errorf("%s night: the analytics build waits for %v, want %v",
				night.weekday, byName["build_analytics"], night.priceInputs)
		}
	}

	job, err := Find(cfg, "build_analytics")
	if err != nil {
		t.Fatal(err)
	}
	if !job.Nightly.SkipUnchanged {
		t.Error("build_analytics recomputes from unchanged facts; it should be skippable")
	}
}

func TestScheduledJobsStayInOperationalWindows(t *testing.T) {
	cfg := loadRepositoryConfig(t)
	location, err := time.LoadLocation(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	parser := robfigcron.NewParser(robfigcron.Second | robfigcron.Minute | robfigcron.Hour | robfigcron.Dom | robfigcron.Month | robfigcron.Dow)
	reference := time.Date(2026, time.August, 23, 22, 0, 0, 0, location)

	pipeline, err := parser.Parse(cfg.Cron.Jobs.NightlyAnalysis.Schedule)
	if err != nil {
		t.Fatalf("parse nightly_analysis: %v", err)
	}
	if start := pipeline.Next(reference).In(location); start.Hour() != 23 {
		t.Errorf("nightly analysis starts at %s, want 23:00 after daytime ingestion stops", start)
	}

	// Ingestion must not change the data while the pipeline reads it.
	dayJobs := []struct {
		name     string
		schedule string
	}{
		{"cleanup_expired_cache", cfg.Cron.Jobs.CleanupExpiredCache.Schedule},
		{"compare_ows_journal_shadow", cfg.Cron.Jobs.CompareOwsJournalShadow.Schedule},
		{"sync_contracts", cfg.Cron.Jobs.SyncContracts.Schedule},
		{"sync_active_tenders", cfg.Cron.Jobs.SyncActiveTenders.Schedule},
		{"sync_rnu_registry", cfg.Cron.Jobs.SyncRnuRegistry.Schedule},
	}
	for _, job := range dayJobs {
		schedule, parseErr := parser.Parse(job.schedule)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", job.name, parseErr)
		}
		next := reference
		for range 32 {
			next = schedule.Next(next).In(location)
			if next.Hour() < 7 || next.Hour() >= 23 {
				t.Errorf("%s runs at %s, outside 07:00-23:00", job.name, next)
			}
		}
	}
}
