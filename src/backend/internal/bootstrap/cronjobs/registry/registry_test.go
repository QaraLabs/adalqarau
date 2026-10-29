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
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	robfigcron "github.com/robfig/cron/v3"
	"gopkg.in/yaml.v3"
)

func TestRegistryContract(t *testing.T) {
	cfg := &config.Config{}
	jobs := All(cfg)
	if len(jobs) != 28 {
		t.Fatalf("All() returned %d jobs, want 28", len(jobs))
	}

	expectedNames := []string{
		"cleanup_expired_cache",
		"cleanup_expired_exports",
		"collect_enstru_prices",
		"compare_ows_journal_shadow",
		"maintain_analysis_tables",
		"monitor_operations",
		"nightly_analysis",
		"process_accelerated_payments",
		"process_anomalous_prepayment",
		"process_anomalous_prices",
		"process_contract_sum_increase",
		"process_contract_fragmentation",
		"process_direct_award_concentration",
		"process_super_dumping",
		"process_duplicate_plan_costs",
		"process_joint_bidders",
		"process_minimal_dumping",
		"process_multi_supplier_fragmentation",
		"process_partnership_intensity",
		"process_payment_without_act",
		"process_repeated_need",
		"process_seasonal_year_end_spike",
		"process_shared_supplier_contacts",
		"process_suspicious_contracts",
		"process_unit_quantity_anomalies",
		"sync_contracts",
		"sync_active_tenders",
		"sync_rnu_registry",
	}
	if got, want := len(expectedNames)-11, len(indicatormodel.Catalog()); got != want {
		t.Fatalf("indicator cron jobs = %d, catalog indicators = %d", got, want)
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

func TestNightlyPipelineOrdersAnalysisAfterItsInputs(t *testing.T) {
	cfg := loadRepositoryConfig(t)
	// The file is read without environment expansion; an unset ARGUS_URL
	// means the pipeline has no Argus build.
	cfg.Argus.Url = ""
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
	// Two analysis lanes is what the database is sized for; more ran every
	// step several times slower when it was tried.
	if cfg.Cron.Scheduler.AnalysisWorkers != 2 || cfg.Cron.Scheduler.IngestWorkers < 1 {
		t.Fatalf("lanes = (%d analysis, %d ingest), want (2, >=1)",
			cfg.Cron.Scheduler.AnalysisWorkers, cfg.Cron.Scheduler.IngestWorkers)
	}

	indicators := 0
	for _, job := range All(cfg) {
		if job.Queue != QueueAnalysis {
			continue
		}
		indicators++
		if job.Nightly == nil {
			t.Errorf("%s is an analysis job outside the nightly pipeline", job.Name)
		}
		if job.Config.GetSchedule() != "" {
			t.Errorf("%s has its own schedule %q; pipeline steps start from dependencies", job.Name, job.Config.GetSchedule())
		}
	}
	if want := len(indicatormodel.Catalog()) + 1; indicators != want {
		t.Fatalf("analysis steps = %d, want %d (every indicator plus scoring)", indicators, want)
	}

	for _, night := range []struct {
		weekday     time.Weekday
		wantSteps   int
		priceInputs []string
	}{
		{time.Sunday, indicators + 2, []string{"collect_enstru_prices"}},
		{time.Wednesday, indicators + 1, []string{}},
	} {
		steps := NightlySteps(cfg, night.weekday)
		if len(steps) != night.wantSteps {
			t.Errorf("%s night has %d steps, want %d", night.weekday, len(steps), night.wantSteps)
		}
		byName := make(map[string][]string, len(steps))
		for _, step := range steps {
			byName[step.JobName] = step.DependsOn
		}
		if !slices.Equal(byName["process_anomalous_prices"], night.priceInputs) {
			t.Errorf("%s night: anomalous prices wait for %v, want %v",
				night.weekday, byName["process_anomalous_prices"], night.priceInputs)
		}
		if got := len(byName["process_suspicious_contracts"]); got != indicators-1 {
			t.Errorf("%s night: scoring waits for %d steps, want every indicator (%d)",
				night.weekday, got, indicators-1)
		}
		if !slices.Equal(byName["maintain_analysis_tables"], []string{"process_suspicious_contracts"}) {
			t.Errorf("%s night: table maintenance waits for %v, want scoring",
				night.weekday, byName["maintain_analysis_tables"])
		}
		for name, dependencies := range byName {
			for _, dependency := range dependencies {
				if _, ok := byName[dependency]; !ok {
					t.Errorf("%s night: %s waits for %s, which is not part of the night",
						night.weekday, name, dependency)
				}
			}
		}
	}

	for _, stateful := range []string{"process_joint_bidders", "process_contract_fragmentation", "process_suspicious_contracts"} {
		job, err := Find(cfg, stateful)
		if err != nil {
			t.Fatal(err)
		}
		if job.Nightly.SkipUnchanged {
			t.Errorf("%s keeps progress between runs and must not be skipped on unchanged inputs", stateful)
		}
	}
}

func TestArgusBuildJoinsTheNightOnlyWhenArgusIsConfigured(t *testing.T) {
	cfg := loadRepositoryConfig(t)
	cfg.Argus.Url = ""
	if _, err := Find(cfg, "build_argus"); err == nil {
		t.Fatal("build_argus is registered although Argus is not configured")
	}

	cfg.Argus.Url = "http://argus:7100"
	job, err := Find(cfg, "build_argus")
	if err != nil {
		t.Fatal(err)
	}
	if job.Queue != QueueAnalysis || job.Nightly == nil {
		t.Fatalf("build_argus must be a step of the nightly analysis pipeline, got queue %q", job.Queue)
	}
	if !slices.Equal(job.Nightly.After, []string{"collect_enstru_prices"}) {
		t.Errorf("build_argus waits for %v; it reads what Argus ingested, including that night's reference prices",
			job.Nightly.After)
	}
	if !job.Nightly.SkipUnchanged {
		t.Error("build_argus recomputes from unchanged facts; it should be skippable")
	}

	scoring, err := Find(cfg, "process_suspicious_contracts")
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(scoring.Nightly.After, "build_argus") {
		t.Error("scoring reads PostgreSQL indicators and must not wait for the Argus build")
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
