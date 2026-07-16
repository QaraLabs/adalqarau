import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { afterEach, describe, expect, test, vi } from "vitest";
import { readOnlyLatencyCleanupSQL } from "../../e2e/support/db";
import { requireLatencySLOEnv } from "../../e2e/support/env";

function setSafeLatencyEnvironment() {
  vi.stubEnv("E2E_MODE", "");
  vi.stubEnv("E2E_USERNAME", "e2e.test");
  vi.stubEnv("E2E_PASSWORD", "0123456789abcdef0123456789abcdef");
  vi.stubEnv("E2E_EXPECTED_PRINCIPAL_ID", "1");
  vi.stubEnv("E2E_RUN_ID", "00000000-0000-4000-8000-000000000001");
  vi.stubEnv("E2E_LATENCY_SLO_SAFE_ENV", "dev");
  vi.stubEnv("E2E_LATENCY_SLO_SNAPSHOT", "fixture-2026-07-15");
  vi.stubEnv("E2E_LATENCY_SLO_BASE_URL", "http://127.0.0.1:7000");
  vi.stubEnv("E2E_LATENCY_SLO_MODE", "characterization");
  vi.stubEnv("E2E_LATENCY_SLO_SAMPLE_COUNT", "1");
  vi.stubEnv("E2E_LATENCY_SLO_WARMUP_COUNT", "0");
  vi.stubEnv("E2E_LATENCY_SLO_COMPANY_BIN", "941240000193");
  vi.stubEnv("E2E_LATENCY_SLO_COMPANY_NAME", "Береке");
  vi.stubEnv("E2E_LATENCY_SLO_UNIT_ANOMALY_ID", "123");
  vi.stubEnv("E2E_LATENCY_SLO_UNIT_ANOMALY_MIN_GROUP_SIZE", "30");
  vi.stubEnv(
    "E2E_LATENCY_SLO_EXPECTED_RESULTS_JSON",
    JSON.stringify(
      Object.fromEntries(
        [
          "company_search.exact_bin",
          "company_search.numeric_prefix",
          "company_search.name",
          "company_search.empty.count.no_exclusions",
          "company_search.empty.risk.no_exclusions",
          "company_search.empty.count.with_exclusions",
          "company_search.empty.risk.with_exclusions",
          "unit_quantity.comparison.unrestricted.page1",
        ].map((workload) => [
          workload,
          { identitySha256: "a".repeat(64), total: 1 },
        ]),
      ),
    ),
  );
  vi.stubEnv("E2E_LATENCY_SLO_SUSPICIOUS_REGION_ID", "71");
  vi.stubEnv(
    "E2E_LATENCY_SLO_SUSPICIOUS_TRADE_METHOD",
    "snapshot trade method",
  );
  vi.stubEnv("E2E_REMOTE_MUTATIONS", "0");
  vi.stubEnv("E2E_REMOTE_HOST", "latency-dev");
  vi.stubEnv("E2E_REMOTE_API_CONTAINER", "");
  vi.stubEnv("E2E_REMOTE_DB_CONTAINER", "adalqarau-dev-db");
  vi.stubEnv("E2E_REMOTE_MINIO_CONTAINER", "");
  vi.stubEnv("E2E_SKIP_BACKEND", "1");
  vi.stubEnv("E2E_BACKEND_COMMAND", "");
}

afterEach(() => {
  vi.unstubAllEnvs();
});

describe("latency SLO environment safety", () => {
  test("requires an explicit non-production base URL", () => {
    setSafeLatencyEnvironment();
    expect(requireLatencySLOEnv().apiBaseUrl).toBe("http://127.0.0.1:7000");

    vi.stubEnv("E2E_LATENCY_SLO_BASE_URL", "");
    vi.stubEnv("E2E_LOCAL_API_BASE_URL", "");
    vi.stubEnv("E2E_API_BASE_URL", "");
    expect(() => requireLatencySLOEnv()).toThrow("explicit");
  });

  test("rejects remote mutations", () => {
    setSafeLatencyEnvironment();
    vi.stubEnv("E2E_REMOTE_MUTATIONS", "1");
    expect(() => requireLatencySLOEnv()).toThrow("E2E_REMOTE_MUTATIONS=1");
  });

  test.each([
    ["E2E_LATENCY_SLO_SUSPICIOUS_REGION_ID", "", "SUSPICIOUS_REGION_ID"],
    ["E2E_LATENCY_SLO_SUSPICIOUS_TRADE_METHOD", "", "SUSPICIOUS_TRADE_METHOD"],
  ])("requires snapshot filter fixture %s", (name, value, errorPart) => {
    setSafeLatencyEnvironment();
    vi.stubEnv(name, value);
    expect(() => requireLatencySLOEnv()).toThrow(errorPart);
  });

  test.each(["0", "-1", "1.5", "not-a-region"])(
    "rejects invalid snapshot region %s",
    (regionID) => {
      setSafeLatencyEnvironment();
      vi.stubEnv("E2E_LATENCY_SLO_SUSPICIOUS_REGION_ID", regionID);
      expect(() => requireLatencySLOEnv()).toThrow("positive integer");
    },
  );

  test.each([
    ["E2E_REMOTE_HOST", ""],
    ["E2E_REMOTE_DB_CONTAINER", ""],
  ])("requires lifecycle target %s", (name, value) => {
    setSafeLatencyEnvironment();
    vi.stubEnv(name, value);
    expect(() => requireLatencySLOEnv()).toThrow("lifecycle host");
  });

  test.each([
    ["E2E_REMOTE_HOST", "aq"],
    ["E2E_REMOTE_API_CONTAINER", "daca-prod-adalqarau"],
    ["E2E_REMOTE_DB_CONTAINER", "daca-prod-db"],
    ["E2E_REMOTE_MINIO_CONTAINER", "daca-prod-minio"],
  ])("rejects known production target %s", (name, value) => {
    setSafeLatencyEnvironment();
    vi.stubEnv(name, value);
    expect(() => requireLatencySLOEnv()).toThrow("known production target");
  });

  test.each([
    "ssh -N -L 7000:localhost:7000 aq",
    "ssh operator@aq docker ps",
    "docker exec daca-prod-db psql",
    "psql postgresql://127.0.0.1/test",
  ])("rejects unsafe backend command %s", (command) => {
    setSafeLatencyEnvironment();
    vi.stubEnv("E2E_BACKEND_COMMAND", command);
    expect(() => requireLatencySLOEnv()).toThrow(/empty E2E_BACKEND_COMMAND/);
  });
});

test("read-only latency cleanup rejects every owned business surface", () => {
  const sql = readOnlyLatencyCleanupSQL(
    "00000000-0000-4000-8000-000000000001",
    1,
  );
  for (const relation of [
    "e2e_indicator_rollback_journal",
    "e2e_suspicious_rollback_journal",
    "indicator_events",
    "suspicious_contract_verdicts",
    "suspicious_contract_verdict_history",
    "indicator_feedback",
    "unload_requests",
    "e2e_company_reports",
    "e2e_test_objects",
  ]) {
    expect(sql).toContain(relation);
  }
  expect(sql).toContain("start_e2e_run_recovery");
  expect(sql).toContain("complete_e2e_run_recovery");
  expect(sql).not.toContain("rollback_e2e_run_business_state");
});

test("latency spec has no remote mutation dependencies", () => {
  const frontendDir = path.resolve(
    path.dirname(fileURLToPath(import.meta.url)),
    "../..",
  );
  const source = fs.readFileSync(
    path.join(frontendDir, "e2e/search-performance.spec.ts"),
    "utf8",
  );

  for (const forbidden of [
    'from "./support/api"',
    'from "./support/db"',
    'from "./support/mutation-test"',
    "generateCompanyReportRemotely",
    "captureCompanyReportsSnapshot",
    "prepareCompanyReportMutation",
    "restoreCompanyReportsSnapshot",
  ]) {
    expect(source).not.toContain(forbidden);
  }
});
