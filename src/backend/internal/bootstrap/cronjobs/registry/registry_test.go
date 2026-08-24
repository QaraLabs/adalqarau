package registry

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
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
	if len(jobs) != 13 {
		t.Fatalf("All() returned %d jobs, want 13", len(jobs))
	}

	expected := []struct {
		name       string
		configType any
		handler    string
	}{
		{"cleanup_expired_cache", config.ConfigCronJobsCleanupExpiredCache{}, "cleanupExpiredCache"},
		{"collect_enstru_prices", config.ConfigCronJobsCollectEnstruPrices{}, "maintenanceJobs.func1"},
		{"process_anomalous_prices", config.ConfigCronJobsProcessAnomalousPrices{}, "analysisJobs.func1"},
		{"process_contract_diff", config.ConfigCronJobsProcessContractDiff{}, "analysisJobs.func2"},
		{"process_contract_fragmentation", config.ConfigCronJobsProcessContractFragmentation{}, "analysisJobs.func3"},
		{"process_dumping_contracts", config.ConfigCronJobsProcessDumpingContracts{}, "analysisJobs.func4"},
		{"process_joint_bidders", config.ConfigCronJobsProcessJointBidders{}, "analysisJobs.func5"},
		{"process_minimal_dumping_contracts", config.ConfigCronJobsProcessMinimalDumpingContracts{}, "analysisJobs.func6"},
		{"process_pairs", config.ConfigCronJobsProcessPairs{}, "analysisJobs.func7"},
		{"process_problematic_contracts", config.ConfigCronJobsProcessProblematicContracts{}, "analysisJobs.func8"},
		{"process_suspicious_contracts", config.ConfigCronJobsProcessSuspiciousContracts{}, "analysisJobs.func9"},
		{"process_risk_indicators", config.ConfigCronJobsProcessRiskIndicators{}, "analysisJobs.func10"},
		{"sync_contracts", config.ConfigCronJobsSyncContracts{}, "enqueueIncrementalContractSync"},
	}

	for index, want := range expected {
		got := jobs[index]
		if got.Name != want.name {
			t.Errorf("job[%d].Name = %q, want %q", index, got.Name, want.name)
		}
		if reflect.TypeOf(got.Config) != reflect.TypeOf(want.configType) {
			t.Errorf("job %q config type = %T, want %T", got.Name, got.Config, want.configType)
		}
		if got.Handler == nil {
			t.Errorf("job %q has nil handler", got.Name)
			continue
		}
		actualHandler := runtime.FuncForPC(reflect.ValueOf(got.Handler).Pointer()).Name()
		if !hasSuffix(actualHandler, want.handler) {
			t.Errorf("job %q handler = %q, want suffix %q", got.Name, actualHandler, want.handler)
		}
	}

	wantNames := make([]string, len(expected))
	for index := range expected {
		wantNames[index] = expected[index].name
	}
	sort.Strings(wantNames)
	if got := Names(cfg); !reflect.DeepEqual(got, wantNames) {
		t.Fatalf("Names() = %v, want %v", got, wantNames)
	}
	for _, name := range wantNames {
		if job, err := Find(cfg, name); err != nil || job.Name != name {
			t.Errorf("Find(%q) = (%q, %v)", name, job.Name, err)
		}
	}
	if _, err := Find(cfg, "unknown"); err == nil {
		t.Fatal("Find(unknown) returned nil error")
	}
}

func hasSuffix(value, suffix string) bool {
	return len(value) >= len(suffix) && value[len(value)-len(suffix):] == suffix
}

func TestHeavyJobsRunAtNightInDependencyOrder(t *testing.T) {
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
	if cfg.Cron.Scheduler.Timezone != "Asia/Almaty" || cfg.Cron.Scheduler.MaxConcurrentJobs != 1 {
		t.Fatalf("scheduler = (%q, %d), want (Asia/Almaty, 1)", cfg.Cron.Scheduler.Timezone, cfg.Cron.Scheduler.MaxConcurrentJobs)
	}

	jobs := []struct {
		name     string
		enabled  bool
		schedule string
	}{
		{"collect_enstru_prices", cfg.Cron.Jobs.CollectEnstruPrices.Enabled, cfg.Cron.Jobs.CollectEnstruPrices.Schedule},
		{"process_anomalous_prices", cfg.Cron.Jobs.ProcessAnomalousPrices.Enabled, cfg.Cron.Jobs.ProcessAnomalousPrices.Schedule},
		{"process_contract_diff", cfg.Cron.Jobs.ProcessContractDiff.Enabled, cfg.Cron.Jobs.ProcessContractDiff.Schedule},
		{"process_contract_fragmentation", cfg.Cron.Jobs.ProcessContractFragmentation.Enabled, cfg.Cron.Jobs.ProcessContractFragmentation.Schedule},
		{"process_pairs", cfg.Cron.Jobs.ProcessPairs.Enabled, cfg.Cron.Jobs.ProcessPairs.Schedule},
		{"process_joint_bidders", cfg.Cron.Jobs.ProcessJointBidders.Enabled, cfg.Cron.Jobs.ProcessJointBidders.Schedule},
		{"process_problematic_contracts", cfg.Cron.Jobs.ProcessProblematicContracts.Enabled, cfg.Cron.Jobs.ProcessProblematicContracts.Schedule},
		{"process_dumping_contracts", cfg.Cron.Jobs.ProcessDumpingContracts.Enabled, cfg.Cron.Jobs.ProcessDumpingContracts.Schedule},
		{"process_minimal_dumping_contracts", cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Enabled, cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Schedule},
		{"process_risk_indicators", cfg.Cron.Jobs.ProcessRiskIndicators.Enabled, cfg.Cron.Jobs.ProcessRiskIndicators.Schedule},
		{"process_suspicious_contracts", cfg.Cron.Jobs.ProcessSuspiciousContracts.Enabled, cfg.Cron.Jobs.ProcessSuspiciousContracts.Schedule},
	}

	location, err := time.LoadLocation(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	parser := robfigcron.NewParser(robfigcron.Second | robfigcron.Minute | robfigcron.Hour | robfigcron.Dom | robfigcron.Month | robfigcron.Dow)
	reference := time.Date(2026, time.August, 23, 19, 0, 0, 0, location) // Sunday before the weekly snapshot.
	var previous time.Time
	for _, job := range jobs {
		if !job.enabled {
			continue
		}
		schedule, parseErr := parser.Parse(job.schedule)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", job.name, parseErr)
		}
		next := schedule.Next(reference).In(location)
		if next.Hour() < 20 && next.Hour() >= 8 {
			t.Errorf("%s next runs at %s, outside 20:00-08:00", job.name, next)
		}
		if !previous.IsZero() && !previous.Before(next) {
			t.Errorf("%s at %s does not follow previous job at %s", job.name, next, previous)
		}
		previous = next
	}
}
