package registry

import (
	"os"
	"path/filepath"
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
	if len(jobs) != 25 {
		t.Fatalf("All() returned %d jobs, want 25", len(jobs))
	}

	expectedNames := []string{
		"cleanup_expired_cache",
		"cleanup_expired_exports",
		"collect_enstru_prices",
		"compare_ows_journal_shadow",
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
	if got, want := len(expectedNames)-8, len(indicatormodel.Catalog()); got != want {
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
		} else if job.Config == nil || job.Handler == nil {
			t.Errorf("Find(%q) returned incomplete job", name)
		}
	}
	if _, err := Find(cfg, "unknown"); err == nil {
		t.Fatal("Find(unknown) returned nil error")
	}
}

func TestCronJobsStayInOperationalWindows(t *testing.T) {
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

	nightJobs := []struct {
		name     string
		enabled  bool
		schedule string
	}{
		{"collect_enstru_prices", cfg.Cron.Jobs.CollectEnstruPrices.Enabled, cfg.Cron.Jobs.CollectEnstruPrices.Schedule},
		{"process_seasonal_year_end_spike", cfg.Cron.Jobs.ProcessSeasonalYearEndSpike.Enabled, cfg.Cron.Jobs.ProcessSeasonalYearEndSpike.Schedule},
		{"process_duplicate_plan_costs", cfg.Cron.Jobs.ProcessDuplicatePlanCosts.Enabled, cfg.Cron.Jobs.ProcessDuplicatePlanCosts.Schedule},
		{"process_unit_quantity_anomalies", cfg.Cron.Jobs.ProcessUnitQuantityAnomalies.Enabled, cfg.Cron.Jobs.ProcessUnitQuantityAnomalies.Schedule},
		{"process_direct_award_concentration", cfg.Cron.Jobs.ProcessDirectAwardConcentration.Enabled, cfg.Cron.Jobs.ProcessDirectAwardConcentration.Schedule},
		{"process_repeated_need", cfg.Cron.Jobs.ProcessRepeatedNeed.Enabled, cfg.Cron.Jobs.ProcessRepeatedNeed.Schedule},
		{"process_multi_supplier_fragmentation", cfg.Cron.Jobs.ProcessMultiSupplierFragmentation.Enabled, cfg.Cron.Jobs.ProcessMultiSupplierFragmentation.Schedule},
		{"process_payment_without_act", cfg.Cron.Jobs.ProcessPaymentWithoutAct.Enabled, cfg.Cron.Jobs.ProcessPaymentWithoutAct.Schedule},
		{"process_shared_supplier_contacts", cfg.Cron.Jobs.ProcessSharedSupplierContacts.Enabled, cfg.Cron.Jobs.ProcessSharedSupplierContacts.Schedule},
		{"process_anomalous_prepayment", cfg.Cron.Jobs.ProcessAnomalousPrepayment.Enabled, cfg.Cron.Jobs.ProcessAnomalousPrepayment.Schedule},
		{"process_contract_sum_increase", cfg.Cron.Jobs.ProcessContractDiff.Enabled, cfg.Cron.Jobs.ProcessContractDiff.Schedule},
		{"process_contract_fragmentation", cfg.Cron.Jobs.ProcessContractFragmentation.Enabled, cfg.Cron.Jobs.ProcessContractFragmentation.Schedule},
		{"process_partnership_intensity", cfg.Cron.Jobs.ProcessPairs.Enabled, cfg.Cron.Jobs.ProcessPairs.Schedule},
		{"process_joint_bidders", cfg.Cron.Jobs.ProcessJointBidders.Enabled, cfg.Cron.Jobs.ProcessJointBidders.Schedule},
		{"process_accelerated_payments", cfg.Cron.Jobs.ProcessProblematicContracts.Enabled, cfg.Cron.Jobs.ProcessProblematicContracts.Schedule},
		{"process_super_dumping", cfg.Cron.Jobs.ProcessDumpingContracts.Enabled, cfg.Cron.Jobs.ProcessDumpingContracts.Schedule},
		{"process_minimal_dumping", cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Enabled, cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Schedule},
		{"process_anomalous_prices", cfg.Cron.Jobs.ProcessAnomalousPrices.Enabled, cfg.Cron.Jobs.ProcessAnomalousPrices.Schedule},
		{"process_suspicious_contracts", cfg.Cron.Jobs.ProcessSuspiciousContracts.Enabled, cfg.Cron.Jobs.ProcessSuspiciousContracts.Schedule},
	}

	location, err := time.LoadLocation(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	parser := robfigcron.NewParser(robfigcron.Second | robfigcron.Minute | robfigcron.Hour | robfigcron.Dom | robfigcron.Month | robfigcron.Dow)
	reference := time.Date(2026, time.August, 23, 22, 0, 0, 0, location) // Sunday before the weekly snapshot.
	var previous time.Time
	for _, job := range nightJobs {
		if !job.enabled {
			continue
		}
		schedule, parseErr := parser.Parse(job.schedule)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", job.name, parseErr)
		}
		next := schedule.Next(reference).In(location)
		if next.Hour() >= 7 && next.Hour() < 23 {
			t.Errorf("%s next runs at %s, outside 23:00-07:00", job.name, next)
		}
		if !previous.IsZero() && !previous.Before(next) {
			t.Errorf("%s at %s does not follow previous job at %s", job.name, next, previous)
		}
		previous = next
	}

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
