package middleware

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestOptionalAuthProceduresMatchSharedLatencyPolicy(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(
		"..",
		"..",
		"..",
		"..",
		"testdata",
		"api-latency-slo-policy.json",
	))
	if err != nil {
		t.Fatalf("read shared latency policy: %v", err)
	}
	var policy struct {
		RegisteredUnaryRPCCount int `json:"registeredUnaryRpcCount"`
		Auth                    struct {
			OptionalProcedureCount  int      `json:"optionalProcedureCount"`
			ProtectedProcedureCount int      `json:"protectedProcedureCount"`
			OptionalProcedures      []string `json:"optionalProcedures"`
		} `json:"auth"`
	}
	if err = json.Unmarshal(data, &policy); err != nil {
		t.Fatalf("decode shared latency policy: %v", err)
	}

	if policy.Auth.OptionalProcedureCount != len(_optionalAuthProcedures) {
		t.Fatalf(
			"shared optional-auth count = %d, want %d",
			policy.Auth.OptionalProcedureCount,
			len(_optionalAuthProcedures),
		)
	}
	if policy.Auth.ProtectedProcedureCount != policy.RegisteredUnaryRPCCount-len(_optionalAuthProcedures) {
		t.Fatalf(
			"shared protected-auth count = %d, want %d",
			policy.Auth.ProtectedProcedureCount,
			policy.RegisteredUnaryRPCCount-len(_optionalAuthProcedures),
		)
	}
	shared := make(map[string]struct{}, len(policy.Auth.OptionalProcedures))
	for _, procedure := range policy.Auth.OptionalProcedures {
		if _, duplicate := shared[procedure]; duplicate {
			t.Fatalf("duplicate shared optional-auth procedure %q", procedure)
		}
		shared[procedure] = struct{}{}
	}
	if len(shared) != len(_optionalAuthProcedures) {
		t.Fatalf("shared optional-auth procedure count = %d, want %d", len(shared), len(_optionalAuthProcedures))
	}
	for procedure := range _optionalAuthProcedures {
		if _, ok := shared[procedure]; !ok {
			t.Fatalf("shared policy is missing optional-auth procedure %q", procedure)
		}
	}
}
