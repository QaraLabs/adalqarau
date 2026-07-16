package api

import (
	"fmt"
	"sort"
	"time"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

const (
	registeredUnaryServiceCount = 17
	registeredUnaryRPCCount     = 101
	interactiveRPCP95Target     = time.Second
)

type rpcLatencyClass string

const (
	rpcLatencyInteractive            rpcLatencyClass = "interactive"
	rpcLatencyJobStart               rpcLatencyClass = "job_start"
	rpcLatencyLongCompletionExcluded rpcLatencyClass = "long_completion_excluded"
)

type rpcLatencyPolicy struct {
	Procedure       string
	Class           rpcLatencyClass
	P95Target       time.Duration
	ExclusionReason string
}

type nonUnaryLatencyPolicy struct {
	Surface   string
	Class     rpcLatencyClass
	P95Target time.Duration
	Scope     string
}

var _nonUnaryLatencyInventory = []nonUnaryLatencyPolicy{
	{Surface: authulaBasePath + "/*", Class: rpcLatencyInteractive, P95Target: time.Second, Scope: "Authula-owned synchronous HTTP"},
	{Surface: "/grpc.health.v1.Health/*", Class: rpcLatencyInteractive, P95Target: time.Second, Scope: "Connect health service"},
	{Surface: "/grpc.reflection.v1.ServerReflection/*", Class: rpcLatencyLongCompletionExcluded, Scope: "streaming infrastructure; completion percentile is not meaningful"},
	{Surface: "/grpc.reflection.v1alpha.ServerReflection/*", Class: rpcLatencyLongCompletionExcluded, Scope: "streaming infrastructure; completion percentile is not meaningful"},
	{Surface: "/short_hash", Class: rpcLatencyInteractive, P95Target: time.Second, Scope: "synchronous HTTP infrastructure"},
	{Surface: "/health", Class: rpcLatencyInteractive, P95Target: time.Second, Scope: "synchronous HTTP infrastructure"},
}

var _jobStartProcedures = map[string]struct{}{
	"/unload_excel.v1.UnloadExcelService/CreateUnload": {},
}

var _longCompletionExclusions = map[string]string{
	"/company_indicators.v1.CompanyIndicatorsService/GenerateCompanyReport":  "synchronously generates and stores a DOCX report; completion latency is guarded separately",
	"/admin.v1.AdminService/ClearAllExports":                                 "synchronously deletes all export objects and database rows; completion latency is excluded",
	"/risk_indicators.v1.RiskIndicatorsService/ProcessSeasonalYearEndSpikes": "synchronously completes bulk risk processing; completion latency is excluded",
	"/risk_indicators.v1.RiskIndicatorsService/ProcessDuplicatePlanCosts":    "synchronously completes bulk risk processing; completion latency is excluded",
	"/risk_indicators.v1.RiskIndicatorsService/ProcessUnitQuantityAnomalies": "synchronously completes bulk risk processing; completion latency is excluded",
}

func rpcLatencyInventory() ([]rpcLatencyPolicy, error) {
	serviceNames := registeredVanguardServiceNames()
	if len(serviceNames) != registeredUnaryServiceCount {
		return nil, fmt.Errorf(
			"vanguard registration has %d services, want %d",
			len(serviceNames),
			registeredUnaryServiceCount,
		)
	}

	policies := make([]rpcLatencyPolicy, 0, registeredUnaryRPCCount)
	seenServices := make(map[string]struct{}, len(serviceNames))
	for _, serviceName := range serviceNames {
		if _, duplicate := seenServices[serviceName]; duplicate {
			return nil, fmt.Errorf("duplicate Vanguard service registration %q", serviceName)
		}
		seenServices[serviceName] = struct{}{}
		descriptor, err := protoregistry.GlobalFiles.FindDescriptorByName(
			protoreflect.FullName(serviceName),
		)
		if err != nil {
			return nil, fmt.Errorf("find service descriptor %q: %w", serviceName, err)
		}
		service, ok := descriptor.(protoreflect.ServiceDescriptor)
		if !ok {
			return nil, fmt.Errorf("descriptor %q is not a service", serviceName)
		}

		for idx := 0; idx < service.Methods().Len(); idx++ {
			method := service.Methods().Get(idx)
			if method.IsStreamingClient() || method.IsStreamingServer() {
				return nil, fmt.Errorf("RPC %s/%s is not unary", serviceName, method.Name())
			}

			procedure := "/" + serviceName + "/" + string(method.Name())
			policy := rpcLatencyPolicy{
				Procedure: procedure,
				Class:     rpcLatencyInteractive,
				P95Target: interactiveRPCP95Target,
			}
			if _, jobStart := _jobStartProcedures[procedure]; jobStart {
				policy.Class = rpcLatencyJobStart
			}
			if reason, excluded := _longCompletionExclusions[procedure]; excluded {
				policy.Class = rpcLatencyLongCompletionExcluded
				policy.P95Target = 0
				policy.ExclusionReason = reason
			}
			policies = append(policies, policy)
		}
	}

	if len(policies) != registeredUnaryRPCCount {
		return nil, fmt.Errorf(
			"RPC latency inventory has %d procedures, want %d",
			len(policies),
			registeredUnaryRPCCount,
		)
	}
	sort.Slice(policies, func(i, j int) bool {
		return policies[i].Procedure < policies[j].Procedure
	})
	return policies, nil
}

func httpSLOClassifier(policies []nonUnaryLatencyPolicy) func(string) (string, bool) {
	return func(path string) (string, bool) {
		for _, policy := range policies {
			prefix, wildcard := trimSurfaceWildcard(policy.Surface)
			if path == prefix || (wildcard && len(path) > len(prefix) &&
				path[:len(prefix)+1] == prefix+"/") {
				return string(policy.Class), true
			}
		}
		return "", false
	}
}

func trimSurfaceWildcard(surface string) (string, bool) {
	if len(surface) >= 2 && surface[len(surface)-2:] == "/*" {
		return surface[:len(surface)-2], true
	}
	return surface, false
}

func rpcSLOClassifier(policies []rpcLatencyPolicy) func(string) (string, bool) {
	classes := make(map[string]string, len(policies))
	for _, policy := range policies {
		classes[policy.Procedure] = string(policy.Class)
	}
	return func(procedure string) (string, bool) {
		class, ok := classes[procedure]
		return class, ok
	}
}
