package api

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type sharedLatencyPolicy struct {
	Version                     int   `json:"version"`
	P95TargetMS                 int64 `json:"p95TargetMs"`
	RegisteredUnaryServiceCount int   `json:"registeredUnaryServiceCount"`
	RegisteredUnaryRPCCount     int   `json:"registeredUnaryRpcCount"`
	Classes                     struct {
		Interactive            int `json:"interactive"`
		JobStart               int `json:"jobStart"`
		LongCompletionExcluded int `json:"longCompletionExcluded"`
	} `json:"classes"`
	Auth struct {
		OptionalProcedureCount  int      `json:"optionalProcedureCount"`
		ProtectedProcedureCount int      `json:"protectedProcedureCount"`
		OptionalProcedures      []string `json:"optionalProcedures"`
	} `json:"auth"`
	JobStartProcedures       []string          `json:"jobStartProcedures"`
	LongCompletionExclusions map[string]string `json:"longCompletionExclusions"`
	Infrastructure           []struct {
		Surface  string          `json:"surface"`
		Class    rpcLatencyClass `json:"class"`
		TargetMS int64           `json:"targetMs"`
		Scope    string          `json:"scope"`
	} `json:"infrastructure"`
}

func TestRPCLatencyInventoryCoversEveryRegisteredUnaryMethod(t *testing.T) {
	wantServices := map[string]struct{}{
		"active_tenders.v1.ActiveTendersService":             {},
		"indicators.v1.AcceleratedPaymentsService":           {},
		"admin.v1.AdminService":                              {},
		"indicators.v1.AnomalousPricesService":               {},
		"auth.v1.AuthService":                                {},
		"company_indicators.v1.CompanyIndicatorsService":     {},
		"indicators.v1.ContractFragmentationService":         {},
		"indicators.v1.ContractSumIncreaseService":           {},
		"home.v1.HomeService":                                {},
		"indicators.v1.JointBiddersService":                  {},
		"indicators.v1.MinimalDumpingService":                {},
		"indicators.v1.PartnershipIntensityService":          {},
		"indicators.v1.SuperDumpingService":                  {},
		"indicators.v1.SeasonalYearEndSpikeService":          {},
		"indicators.v1.DuplicatePlanCostsService":            {},
		"indicators.v1.UnitQuantityAnomaliesService":         {},
		"indicators.v1.DirectAwardConcentrationService":      {},
		"indicators.v1.RepeatedNeedService":                  {},
		"indicators.v1.MultiSupplierFragmentationService":    {},
		"indicators.v1.PaymentWithoutActService":             {},
		"indicators.v1.SharedSupplierContactsService":        {},
		"indicators.v1.AnomalousPrepaymentService":           {},
		"suspicious_contracts.v1.SuspiciousContractsService": {},
		"telegram.v1.TelegramService":                        {},
		"unload_excel.v1.UnloadExcelService":                 {},
		"visualization.v1.VisualizationService":              {},
	}
	registeredNames := registeredVanguardServiceNames()
	if len(registeredNames) != len(wantServices) {
		t.Fatalf("registered Vanguard services = %d, want %d", len(registeredNames), len(wantServices))
	}
	for _, serviceName := range registeredNames {
		if _, ok := wantServices[serviceName]; !ok {
			t.Fatalf("unexpected registered Vanguard service %q", serviceName)
		}
		delete(wantServices, serviceName)
	}
	if len(wantServices) != 0 {
		t.Fatalf("missing registered Vanguard services: %v", wantServices)
	}

	policies, err := rpcLatencyInventory()
	if err != nil {
		t.Fatalf("build RPC latency inventory: %v", err)
	}
	if len(policies) != registeredUnaryRPCCount {
		t.Fatalf("inventory count = %d, want %d", len(policies), registeredUnaryRPCCount)
	}

	exclusions := 0
	jobStarts := 0
	interactive := 0
	seen := make(map[string]struct{}, len(policies))
	for _, policy := range policies {
		if _, duplicate := seen[policy.Procedure]; duplicate {
			t.Fatalf("duplicate procedure %q", policy.Procedure)
		}
		seen[policy.Procedure] = struct{}{}
		switch policy.Class {
		case rpcLatencyInteractive:
			interactive++
			if policy.P95Target != time.Second || policy.ExclusionReason != "" {
				t.Fatalf("invalid interactive policy: %+v", policy)
			}
		case rpcLatencyJobStart:
			jobStarts++
			if policy.P95Target != time.Second || policy.ExclusionReason != "" {
				t.Fatalf("invalid job-start policy: %+v", policy)
			}
		case rpcLatencyLongCompletionExcluded:
			exclusions++
			if policy.P95Target != 0 || policy.ExclusionReason == "" {
				t.Fatalf("invalid exclusion policy: %+v", policy)
			}
		default:
			t.Fatalf("unknown latency class for %+v", policy)
		}
	}
	if interactive != 86 {
		t.Fatalf("interactive procedures = %d, want 86", interactive)
	}
	if exclusions != 2 {
		t.Fatalf("long-completion exclusions = %d, want 2", exclusions)
	}
	if jobStarts != 1 {
		t.Fatalf("job-start procedures = %d, want 1", jobStarts)
	}

	wantInfrastructure := map[string]rpcLatencyClass{
		authulaBasePath + "/*":                        rpcLatencyInteractive,
		"/grpc.health.v1.Health/*":                    rpcLatencyInteractive,
		"/grpc.reflection.v1.ServerReflection/*":      rpcLatencyLongCompletionExcluded,
		"/grpc.reflection.v1alpha.ServerReflection/*": rpcLatencyLongCompletionExcluded,
		"/short_hash":                                 rpcLatencyInteractive,
		"/health":                                     rpcLatencyInteractive,
	}
	if len(_nonUnaryLatencyInventory) != len(wantInfrastructure) {
		t.Fatalf(
			"non-unary surface inventory = %d, want %d",
			len(_nonUnaryLatencyInventory),
			len(wantInfrastructure),
		)
	}
	for _, policy := range _nonUnaryLatencyInventory {
		wantClass, ok := wantInfrastructure[policy.Surface]
		if !ok {
			t.Fatalf("unexpected infrastructure surface %q", policy.Surface)
		}
		if policy.Class != wantClass {
			t.Fatalf("infrastructure surface %q class = %q, want %q", policy.Surface, policy.Class, wantClass)
		}
		delete(wantInfrastructure, policy.Surface)
	}
	if len(wantInfrastructure) != 0 {
		t.Fatalf("missing infrastructure surfaces: %v", wantInfrastructure)
	}

	assertProcedureClass(t, policies,
		"/unload_excel.v1.UnloadExcelService/CreateUnload",
		rpcLatencyJobStart,
	)
	for procedure := range _longCompletionExclusions {
		assertProcedureClass(t, policies, procedure, rpcLatencyLongCompletionExcluded)
	}
}

func TestRPCLatencyPolicyMatchesSharedFrontendArtifact(t *testing.T) {
	policyPath := filepath.Join("..", "..", "..", "api-latency-slo-policy.json")
	data, err := os.ReadFile(policyPath)
	if err != nil {
		t.Fatalf("read shared latency policy: %v", err)
	}
	var shared sharedLatencyPolicy
	if unmarshalErr := json.Unmarshal(data, &shared); unmarshalErr != nil {
		t.Fatalf("decode shared latency policy: %v", unmarshalErr)
	}
	if shared.Version != 1 {
		t.Fatalf("shared policy version = %d, want 1", shared.Version)
	}
	if time.Duration(shared.P95TargetMS)*time.Millisecond != interactiveRPCP95Target {
		t.Fatalf("shared P95 target = %dms, want %s", shared.P95TargetMS, interactiveRPCP95Target)
	}
	if shared.RegisteredUnaryServiceCount != registeredUnaryServiceCount {
		t.Fatalf("shared service count = %d, want %d", shared.RegisteredUnaryServiceCount, registeredUnaryServiceCount)
	}
	if shared.RegisteredUnaryRPCCount != registeredUnaryRPCCount {
		t.Fatalf("shared RPC count = %d, want %d", shared.RegisteredUnaryRPCCount, registeredUnaryRPCCount)
	}
	if shared.Classes.Interactive != 86 || shared.Classes.JobStart != 1 ||
		shared.Classes.LongCompletionExcluded != 2 {
		t.Fatalf("shared class counts do not match exact backend policy: %+v", shared.Classes)
	}
	if shared.Auth.OptionalProcedureCount != 0 ||
		len(shared.Auth.OptionalProcedures) != shared.Auth.OptionalProcedureCount ||
		shared.Auth.ProtectedProcedureCount != 89 ||
		shared.Auth.ProtectedProcedureCount != registeredUnaryRPCCount-shared.Auth.OptionalProcedureCount {
		t.Fatalf("shared auth counts do not match exact RPC inventory: %+v", shared.Auth)
	}
	sharedJobs := make(map[string]struct{}, len(shared.JobStartProcedures))
	for _, procedure := range shared.JobStartProcedures {
		sharedJobs[procedure] = struct{}{}
	}
	if !equalStringSets(sharedJobs, _jobStartProcedures) {
		t.Fatalf("shared job-start procedures do not match backend policy")
	}
	if len(shared.LongCompletionExclusions) != len(_longCompletionExclusions) {
		t.Fatalf("shared exclusion count = %d, want %d", len(shared.LongCompletionExclusions), len(_longCompletionExclusions))
	}
	for procedure, reason := range _longCompletionExclusions {
		if shared.LongCompletionExclusions[procedure] != reason {
			t.Fatalf("shared exclusion %q does not match backend policy", procedure)
		}
	}
	if len(shared.Infrastructure) != len(_nonUnaryLatencyInventory) {
		t.Fatalf("shared infrastructure count = %d, want %d", len(shared.Infrastructure), len(_nonUnaryLatencyInventory))
	}
	for idx, policy := range _nonUnaryLatencyInventory {
		item := shared.Infrastructure[idx]
		if item.Surface != policy.Surface || item.Class != policy.Class ||
			time.Duration(item.TargetMS)*time.Millisecond != policy.P95Target ||
			item.Scope != policy.Scope {
			t.Fatalf("shared infrastructure policy %d does not match backend: %+v != %+v", idx, item, policy)
		}
	}
}

func equalStringSets(left, right map[string]struct{}) bool {
	if len(left) != len(right) {
		return false
	}
	for value := range left {
		if _, ok := right[value]; !ok {
			return false
		}
	}
	return true
}

func assertProcedureClass(
	t *testing.T,
	policies []rpcLatencyPolicy,
	procedure string,
	want rpcLatencyClass,
) {
	t.Helper()
	for _, policy := range policies {
		if policy.Procedure == procedure {
			if policy.Class != want {
				t.Fatalf("procedure %q class = %q, want %q", procedure, policy.Class, want)
			}
			return
		}
	}
	t.Fatalf("procedure %q is missing", procedure)
}
