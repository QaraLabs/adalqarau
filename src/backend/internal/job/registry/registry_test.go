package registry

import (
	"reflect"
	"runtime"
	"sort"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

func TestRegistryContract(t *testing.T) {
	cfg := &config.Config{}
	jobs := All(cfg)
	if len(jobs) != 16 {
		t.Fatalf("All() returned %d jobs, want 16", len(jobs))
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
		{"process_frequent_cobidders_pairs", config.ConfigCronJobsProcessFrequentCobiddersPairs{}, "analysisJobs.func5"},
		{"process_frequent_cobidders_triples", config.ConfigCronJobsProcessFrequentCobiddersTriples{}, "analysisJobs.func6"},
		{"process_minimal_dumping_contracts", config.ConfigCronJobsProcessMinimalDumpingContracts{}, "analysisJobs.func7"},
		{"process_pairs", config.ConfigCronJobsProcessPairs{}, "analysisJobs.func8"},
		{"process_problematic_contracts", config.ConfigCronJobsProcessProblematicContracts{}, "analysisJobs.func9"},
		{"process_suspicious_contracts", config.ConfigCronJobsProcessSuspiciousContracts{}, "analysisJobs.func10"},
		{"process_risk_indicators", config.ConfigCronJobsProcessRiskIndicators{}, "analysisJobs.func11"},
		{"process_unload_requests", config.ConfigCronJobsProcessUnloadRequests{}, "workflowJobs.func2"},
		{"process_analytics", config.ConfigCronJobsProcessAnalytics{}, "workflowJobs.func3"},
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
