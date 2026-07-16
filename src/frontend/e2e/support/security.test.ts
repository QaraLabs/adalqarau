import { afterEach, describe, expect, it, vi } from "vitest";
import type { E2EEnv } from "./env";
import { minioCleanupCommand, minioStatCommand } from "./db";
import { validateRequiredE2ESuiteEnv } from "./env";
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
    latencySLOSampleCount: 30,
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
