import { afterEach, describe, expect, it, vi } from "vitest";
import type { E2EEnv, LatencyExpectedResults } from "./env";
import { enumNumber } from "./auth";
import { minioCleanupCommand, minioStatCommand } from "./db";
import {
  latencyAcceptanceWorkloads,
  indicatorLatencyWorkloads,
  nearestRankPercentile,
  readOptionalE2EEnv,
  validateRequiredE2ESuiteEnv,
  validateRequiredLatencySLOEnv,
} from "./env";
import {
  startSuiteOwnerHeartbeat,
  stopSuiteOwnerHeartbeat,
} from "./suite-owner";

function validEnv(): E2EEnv {
  return {
    apiBaseUrl: "http://127.0.0.1:7000",
    backendCommand: "unused",
    backendHealthUrl: "http://127.0.0.1:7000/health",
    baseUrl: "http://127.0.0.1:3000",
    expectedPrincipalId: 42,
    expectedUsername: "e2e.principal",
    frontendCommand: "unused",
    latencySLOCompanyBin: "941240000193",
    latencySLOCompanyName: "Береке",
    latencySLOEnvironment: "replica",
    latencySLOExpectedResults: Object.fromEntries(
      latencyAcceptanceWorkloads.map((workload) => [
        workload,
        { identitySha256: "a".repeat(64), total: 1 },
      ]),
    ) as LatencyExpectedResults,
    latencySLOBaseURL: "http://127.0.0.1:7000",
    latencySLOMode: "acceptance",
    latencySLOSampleCount: 30,
    latencySLOSnapshot: "fixture-2026-07-16",
    latencySLOSuspiciousRegionID: 71,
    latencySLOSuspiciousTradeMethod: "open competition",
    latencySLOUnitAnomalyID: 123n,
    latencySLOUnitAnomalyMinGroupSize: 30,
    latencySLOWarmupCount: 5,
    password: "a".repeat(32),
    remoteApiContainer: "adalqarau-api",
    remoteDbContainer: "adalqarau-db",
    remoteHost: "aq",
    remoteMinioAlias: "e2e-cleanup",
    remoteMinioContainer: "adalqarau-minio",
    remoteMutationsEnabled: true,
    runId: "5d1c2c86-8529-44f7-8213-209059756f84",
    skipBackend: false,
    skipFrontend: false,
    username: "e2e.principal",
  };
}

describe("E2E local preflight", () => {
  it("accepts protobuf JSON enum names", () => {
    expect(enumNumber("USER_ROLE_ADMIN", { ADMIN: 2 })).toBe(2);
    expect(enumNumber("REGION_ASTANA", { ASTANA: 1 })).toBe(1);
  });

  it("rejects different frontend and API cookie hosts", () => {
    const env = validEnv();
    env.baseUrl = "http://localhost:3000";
    expect(() => validateRequiredE2ESuiteEnv(env)).toThrow(/same hostname/);
  });

  it("rejects a missing password before any remote work", () => {
    const env = validEnv();
    env.password = undefined;
    expect(() => validateRequiredE2ESuiteEnv(env)).toThrow(/E2E_PASSWORD/);
  });

  it("rejects a missing restricted MinIO alias", () => {
    const env = validEnv();
    env.remoteMinioAlias = "";
    expect(() => validateRequiredE2ESuiteEnv(env)).toThrow(
      /E2E_REMOTE_MINIO_ALIAS/,
    );
  });
});

describe("latency SLO preflight", () => {
  function validLatencyEnv() {
    const env = validEnv();
    env.remoteHost = "replica-e2e";
    env.remoteDbContainer = "replica-db";
    env.remoteMutationsEnabled = false;
    env.backendCommand = "";
    env.skipBackend = true;
    return env;
  }

  it("accepts an exact fixed-attempt acceptance configuration", () => {
    expect(
      validateRequiredLatencySLOEnv(validLatencyEnv()).latencySLOSampleCount,
    ).toBe(30);
  });

  it("defines 17 unique indicators including every roadmap workload", () => {
    expect(indicatorLatencyWorkloads).toHaveLength(17);
    expect(new Set(indicatorLatencyWorkloads)).toHaveLength(17);
    expect(
      indicatorLatencyWorkloads.filter((workload) =>
        [
          "direct_award_concentration",
          "repeated_need",
          "multi_supplier_fragmentation",
          "payment_without_act",
          "shared_supplier_contacts",
          "anomalous_prepayment",
        ].some((indicator) => workload.endsWith(indicator)),
      ),
    ).toHaveLength(6);
  });

  it("uses nearest-rank p95 for 30 samples", () => {
    expect(
      nearestRankPercentile(
        Array.from({ length: 30 }, (_, i) => i + 1),
        0.95,
      ),
    ).toBe(29);
  });

  it("rejects replacement acceptance samples", () => {
    const env = validLatencyEnv();
    env.latencySLOSampleCount = 31;

    expect(() => validateRequiredLatencySLOEnv(env)).toThrow(
      /exactly 30 measured attempts/,
    );
  });

  it("bounds characterization without warmups", () => {
    const env = validLatencyEnv();
    env.latencySLOMode = "characterization";
    env.latencySLOSampleCount = 2;
    env.latencySLOWarmupCount = 0;

    expect(() => validateRequiredLatencySLOEnv(env)).toThrow(
      /exactly 1 measured attempt/,
    );
  });

  it("rejects incomplete frozen acceptance result JSON", () => {
    vi.stubEnv("E2E_LATENCY_SLO_EXPECTED_RESULTS_JSON", "{}");
    try {
      expect(() => readOptionalE2EEnv()).toThrow(
        /must define every acceptance workload exactly once/,
      );
    } finally {
      vi.unstubAllEnvs();
    }
  });

  it("rejects missing frozen acceptance results", () => {
    const env = validLatencyEnv();
    env.latencySLOExpectedResults = undefined;

    expect(() => validateRequiredLatencySLOEnv(env)).toThrow(
      /E2E_LATENCY_SLO_EXPECTED_RESULTS_JSON/,
    );
  });

  it("allows an attestation run to generate frozen acceptance results", () => {
    const env = validLatencyEnv();
    env.latencySLOExpectedResults = undefined;
    vi.stubEnv("E2E_LATENCY_SLO_GENERATE_ATTESTATION", "1");
    try {
      expect(
        validateRequiredLatencySLOEnv(env).latencySLOExpectedResults,
      ).toEqual({});
    } finally {
      vi.unstubAllEnvs();
    }
  });

  it("rejects missing snapshot-specific severe fixtures", () => {
    const env = validLatencyEnv();
    env.latencySLOUnitAnomalyID = undefined;

    expect(() => validateRequiredLatencySLOEnv(env)).toThrow(
      /E2E_LATENCY_SLO_UNIT_ANOMALY_ID/,
    );
  });

  it("rejects Playwright-managed backend commands", () => {
    const env = validLatencyEnv();
    env.skipBackend = false;
    env.backendCommand = "ssh -N -L 7000:localhost:7000 replica-e2e";

    expect(() => validateRequiredLatencySLOEnv(env)).toThrow(
      /E2E_SKIP_BACKEND=1/,
    );
  });
});

describe("suite owner heartbeat", () => {
  afterEach(async () => {
    await stopSuiteOwnerHeartbeat();
    vi.useRealTimers();
  });

  it("never overlaps heartbeat requests", async () => {
    vi.useFakeTimers();
    let completeFirst: (() => void) | undefined;
    const heartbeat = vi
      .fn<() => Promise<void>>()
      .mockImplementationOnce(
        () =>
          new Promise<void>((resolve) => {
            completeFirst = resolve;
          }),
      )
      .mockResolvedValue(undefined);
    startSuiteOwnerHeartbeat(heartbeat, vi.fn(), 10);

    await vi.advanceTimersByTimeAsync(10);
    expect(heartbeat).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(100);
    expect(heartbeat).toHaveBeenCalledTimes(1);

    completeFirst?.();
    await Promise.resolve();
    await vi.advanceTimersByTimeAsync(10);
    expect(heartbeat).toHaveBeenCalledTimes(2);
  });
});

describe("MinIO cleanup commands", () => {
  it("uses only a preprovisioned alias and verifies every exact-object residue", () => {
    const command = minioCleanupCommand(
      "adalqarau-minio",
      "e2e-cleanup",
      "reports",
      "e2e/5d1c2c86-8529-44f7-8213-209059756f84/reports/company/report.pdf",
    );

    expect(command).toContain("mc rm --incomplete --force");
    expect(command).toContain("mc rm --versions --force");
    expect(command).toContain("mc ls --incomplete --json");
    expect(command).toContain("mc ls --versions --json");
    expect(command).toContain("! mc stat");
    expect(command).not.toContain("MINIO_ROOT");
    expect(command).not.toContain("mc alias set");
  });

  it("checks exact-object presence without credentials", () => {
    const command = minioStatCommand(
      "adalqarau-minio",
      "e2e-cleanup",
      "reports",
      "e2e/run/report.pdf",
    );
    expect(command).toContain("e2e-cleanup/reports/e2e/run/report.pdf");
    expect(command).not.toContain("MINIO_ROOT");
    expect(command).not.toContain("mc alias set");
  });
});
