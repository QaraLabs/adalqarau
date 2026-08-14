import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

export const indicatorLatencyWorkloads = [
  "indicator.accelerated_payments",
  "indicator.anomalous_prices",
  "indicator.contract_fragmentation",
  "indicator.contract_sum_increase",
  "indicator.joint_bidders",
  "indicator.minimal_dumping",
  "indicator.partnership_intensity",
  "indicator.super_dumping",
  "indicator.seasonal_year_end_spike",
  "indicator.duplicate_plan_costs",
  "indicator.unit_quantity_anomalies",
  "indicator.direct_award_concentration",
  "indicator.repeated_need",
  "indicator.multi_supplier_fragmentation",
  "indicator.payment_without_act",
  "indicator.shared_supplier_contacts",
  "indicator.anomalous_prepayment",
] as const;

export type IndicatorLatencyWorkload =
  (typeof indicatorLatencyWorkloads)[number];

export function nearestRankPercentile(samples: number[], quantile: number) {
  const sorted = [...samples].sort((left, right) => left - right);
  const index = Math.ceil(quantile * sorted.length) - 1;
  return sorted[Math.max(0, index)] ?? Number.NaN;
}

export const latencyAcceptanceWorkloads = [
  "company_search.exact_bin",
  "company_search.numeric_prefix",
  "company_search.name",
  "company_search.empty.count.no_exclusions",
  "company_search.empty.risk.no_exclusions",
  "company_search.empty.count.with_exclusions",
  "company_search.empty.risk.with_exclusions",
  "unit_quantity.comparison.unrestricted.page1",
  ...indicatorLatencyWorkloads,
] as const;

export type LatencyAcceptanceWorkload =
  (typeof latencyAcceptanceWorkloads)[number];

export type LatencyExpectedResult = {
  identitySha256: string;
  total: number;
};

export type LatencyExpectedResults = Record<
  LatencyAcceptanceWorkload,
  LatencyExpectedResult
>;

export type E2EEnv = {
  apiBaseUrl: string;
  backendCommand: string;
  backendHealthUrl: string;
  baseUrl: string;
  expectedPrincipalId?: number;
  expectedUsername?: string;
  runId?: string;
  frontendCommand: string;
  latencySLOEnvironment?: "dev" | "replica";
  latencySLOExpectedResults?: LatencyExpectedResults;
  latencySLOBaseURL?: string;
  latencySLOCompanyBin?: string;
  latencySLOCompanyName?: string;
  latencySLOMode?: "characterization" | "acceptance";
  latencySLOSampleCount: number;
  latencySLOSnapshot?: string;
  latencySLOSuspiciousRegionID?: number;
  latencySLOSuspiciousTradeMethod?: string;
  latencySLOUnitAnomalyID?: bigint;
  latencySLOUnitAnomalyMinGroupSize?: number;
  latencySLOWarmupCount: number;
  password?: string;
  remoteApiContainer: string;
  remoteDbContainer: string;
  remoteHost: string;
  remoteMinioAlias: string;
  remoteMinioContainer: string;
  remoteMutationsEnabled: boolean;
  skipBackend: boolean;
  skipFrontend: boolean;
  username?: string;
};

export type RequiredE2EAuthEnv = E2EEnv & {
  expectedPrincipalId: number;
  expectedUsername: string;
  password: string;
  runId: string;
  username: string;
};

export type RequiredE2EEnv = RequiredE2EAuthEnv;

export type RequiredLatencySLOEnv = RequiredE2EAuthEnv & {
  latencySLOEnvironment: "dev" | "replica";
  latencySLOExpectedResults: LatencyExpectedResults;
  latencySLOBaseURL: string;
  latencySLOCompanyBin: string;
  latencySLOCompanyName: string;
  latencySLOMode: "characterization" | "acceptance";
  latencySLOSnapshot: string;
  latencySLOSuspiciousRegionID: number;
  latencySLOSuspiciousTradeMethod: string;
  latencySLOUnitAnomalyID: bigint;
  latencySLOUnitAnomalyMinGroupSize: number;
};

const currentFile = fileURLToPath(import.meta.url);
export const frontendDir = path.resolve(path.dirname(currentFile), "../..");
const envFiles = [path.join(frontendDir, ".env.e2e.local")];

function parseEnvFile(filePath: string): Record<string, string> {
  if (!fs.existsSync(filePath)) return {};

  return fs
    .readFileSync(filePath, "utf8")
    .split(/\r?\n/)
    .reduce<Record<string, string>>((acc, line) => {
      const trimmed = line.trim();
      if (!trimmed || trimmed.startsWith("#")) return acc;

      const separatorIndex = trimmed.indexOf("=");
      if (separatorIndex < 0) return acc;

      const key = trimmed.slice(0, separatorIndex).trim();
      let value = trimmed.slice(separatorIndex + 1).trim();
      if (
        (value.startsWith('"') && value.endsWith('"')) ||
        (value.startsWith("'") && value.endsWith("'"))
      ) {
        value = value.slice(1, -1);
      }

      acc[key] = value;
      return acc;
    }, {});
}

const fileEnv = Object.assign({}, ...envFiles.map(parseEnvFile));

function readEnv(name: string): string | undefined {
  return process.env[name] ?? fileEnv[name];
}

function readNonEmptyEnv(name: string): string | undefined {
  const value = readEnv(name)?.trim();
  return value || undefined;
}

function assertLoopbackUrl(name: string, value: string) {
  const hostname = new URL(value).hostname;
  if (!["localhost", "127.0.0.1", "[::1]"].includes(hostname)) {
    throw new Error(
      `${name} must use a loopback hostname; received ${hostname}`,
    );
  }
}

function assertRemoteHost(value: string) {
  if (value === "") return value;
  if (value.startsWith("-") || !/^[a-zA-Z0-9_.@-]+$/.test(value)) {
    throw new Error("E2E remote host is invalid");
  }
  return value;
}

function readExpectedPrincipalId() {
  const value = readEnv("E2E_EXPECTED_PRINCIPAL_ID");
  if (!value) return undefined;
  const parsed = Number(value);
  if (!Number.isInteger(parsed) || parsed <= 0) {
    throw new Error("E2E_EXPECTED_PRINCIPAL_ID must be a positive integer.");
  }
  if (!Number.isSafeInteger(parsed)) {
    throw new Error("E2E_EXPECTED_PRINCIPAL_ID must be a safe integer.");
  }
  return parsed;
}

export function readOptionalE2EEnv(): E2EEnv {
  if (readEnv("E2E_MODE") === "production") {
    throw new Error(
      "E2E_MODE=production is not supported. Use loopback frontend and API URLs.",
    );
  }

  const latencySLOBaseURL = readNonEmptyEnv("E2E_LATENCY_SLO_BASE_URL");
  const latencySLOMode = parseLatencySLOMode(readEnv("E2E_LATENCY_SLO_MODE"));
  const apiBaseUrl =
    latencySLOBaseURL ??
    readNonEmptyEnv("E2E_LOCAL_API_BASE_URL") ??
    readNonEmptyEnv("E2E_API_BASE_URL") ??
    "http://127.0.0.1:7000";
  const baseUrl =
    readNonEmptyEnv("E2E_LOCAL_BASE_URL") ??
    readNonEmptyEnv("E2E_BASE_URL") ??
    "http://127.0.0.1:3000";

  assertLoopbackUrl("E2E API URL", apiBaseUrl);
  assertLoopbackUrl("E2E frontend URL", baseUrl);

  const username = readEnv("E2E_USERNAME");
  return {
    apiBaseUrl,
    backendCommand:
      readEnv("E2E_BACKEND_COMMAND") ??
      "ssh -o BatchMode=yes -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -o ServerAliveCountMax=20 -N -L 7000:localhost:7000 aq",
    backendHealthUrl:
      readEnv("E2E_BACKEND_HEALTH_URL") ??
      new URL("/health", apiBaseUrl).toString(),
    baseUrl,
    expectedPrincipalId: readExpectedPrincipalId(),
    expectedUsername: username,
    runId: readEnv("E2E_RUN_ID"),
    frontendCommand:
      readEnv("E2E_FRONTEND_COMMAND") ?? "pnpm dev --host 127.0.0.1",
    latencySLOEnvironment: parseLatencySLOEnvironment(
      readEnv("E2E_LATENCY_SLO_SAFE_ENV"),
    ),
    latencySLOExpectedResults: parseLatencyExpectedResults(
      readEnv("E2E_LATENCY_SLO_EXPECTED_RESULTS_JSON"),
    ),
    latencySLOBaseURL,
    latencySLOCompanyBin: readNonEmptyEnv("E2E_LATENCY_SLO_COMPANY_BIN"),
    latencySLOCompanyName: readNonEmptyEnv("E2E_LATENCY_SLO_COMPANY_NAME"),
    latencySLOMode,
    latencySLOSampleCount: parsePositiveInteger(
      "E2E_LATENCY_SLO_SAMPLE_COUNT",
      readEnv("E2E_LATENCY_SLO_SAMPLE_COUNT"),
      latencySLOMode === "characterization" ? 1 : 30,
    ),
    latencySLOSnapshot: readEnv("E2E_LATENCY_SLO_SNAPSHOT"),
    latencySLOSuspiciousRegionID: parseOptionalPositiveInteger(
      "E2E_LATENCY_SLO_SUSPICIOUS_REGION_ID",
      readEnv("E2E_LATENCY_SLO_SUSPICIOUS_REGION_ID"),
    ),
    latencySLOSuspiciousTradeMethod: readNonEmptyEnv(
      "E2E_LATENCY_SLO_SUSPICIOUS_TRADE_METHOD",
    ),
    latencySLOUnitAnomalyID: parseOptionalPositiveBigInt(
      "E2E_LATENCY_SLO_UNIT_ANOMALY_ID",
      readEnv("E2E_LATENCY_SLO_UNIT_ANOMALY_ID"),
    ),
    latencySLOUnitAnomalyMinGroupSize: parseOptionalPositiveInteger(
      "E2E_LATENCY_SLO_UNIT_ANOMALY_MIN_GROUP_SIZE",
      readEnv("E2E_LATENCY_SLO_UNIT_ANOMALY_MIN_GROUP_SIZE"),
    ),
    latencySLOWarmupCount: parseNonNegativeInteger(
      "E2E_LATENCY_SLO_WARMUP_COUNT",
      readEnv("E2E_LATENCY_SLO_WARMUP_COUNT"),
      latencySLOMode === "characterization" ? 0 : 5,
    ),
    password: readEnv("E2E_PASSWORD"),
    remoteApiContainer:
      readEnv("E2E_REMOTE_API_CONTAINER") ?? "daca-prod-adalqarau",
    remoteDbContainer: readEnv("E2E_REMOTE_DB_CONTAINER") ?? "daca-prod-db",
    remoteHost: assertRemoteHost(readEnv("E2E_REMOTE_HOST") ?? "aq"),
    remoteMinioAlias: readEnv("E2E_REMOTE_MINIO_ALIAS") ?? "",
    remoteMinioContainer:
      readEnv("E2E_REMOTE_MINIO_CONTAINER") ?? "daca-prod-minio",
    remoteMutationsEnabled: readEnv("E2E_REMOTE_MUTATIONS") === "1",
    skipBackend: readEnv("E2E_SKIP_BACKEND") === "1",
    skipFrontend: readEnv("E2E_SKIP_FRONTEND") === "1",
    username,
  };
}

function parseLatencySLOMode(
  value: string | undefined,
): "characterization" | "acceptance" | undefined {
  if (value == null || value === "") return undefined;
  if (value === "characterization" || value === "acceptance") return value;
  throw new Error(
    "E2E_LATENCY_SLO_MODE must be characterization or acceptance",
  );
}

function parseLatencySLOEnvironment(
  value: string | undefined,
): "dev" | "replica" | undefined {
  if (value == null || value === "") return undefined;
  if (value === "dev" || value === "replica") return value;
  throw new Error("E2E_LATENCY_SLO_SAFE_ENV must be dev or replica");
}

function parsePositiveInteger(
  name: string,
  value: string | undefined,
  fallback: number,
) {
  if (value == null || value === "") return fallback;
  const parsed = Number(value);
  if (!Number.isSafeInteger(parsed) || parsed <= 0) {
    throw new Error(`${name} must be a positive integer`);
  }
  return parsed;
}

function parseNonNegativeInteger(
  name: string,
  value: string | undefined,
  fallback: number,
) {
  if (value == null || value === "") return fallback;
  const parsed = Number(value);
  if (!Number.isSafeInteger(parsed) || parsed < 0) {
    throw new Error(`${name} must be a non-negative integer`);
  }
  return parsed;
}

function parseOptionalPositiveInteger(name: string, value: string | undefined) {
  if (value == null || value.trim() === "") return undefined;
  const parsed = Number(value);
  if (!Number.isSafeInteger(parsed) || parsed <= 0) {
    throw new Error(`${name} must be a positive integer`);
  }
  return parsed;
}

function parseOptionalPositiveBigInt(name: string, value: string | undefined) {
  if (value == null || value.trim() === "") return undefined;
  if (!/^\d+$/.test(value)) {
    throw new Error(`${name} must be a positive integer`);
  }
  const parsed = BigInt(value);
  if (parsed <= 0n) throw new Error(`${name} must be a positive integer`);
  return parsed;
}

function parseLatencyExpectedResults(
  value: string | undefined,
): LatencyExpectedResults | undefined {
  if (!value?.trim()) return undefined;

  let parsed: unknown;
  try {
    parsed = JSON.parse(value);
  } catch {
    throw new Error("E2E_LATENCY_SLO_EXPECTED_RESULTS_JSON must be valid JSON");
  }
  if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
    throw new Error("E2E_LATENCY_SLO_EXPECTED_RESULTS_JSON must be an object");
  }

  const record = parsed as Record<string, unknown>;
  if (
    Object.keys(record).length !== latencyAcceptanceWorkloads.length ||
    latencyAcceptanceWorkloads.some((workload) => !(workload in record))
  ) {
    throw new Error(
      "E2E_LATENCY_SLO_EXPECTED_RESULTS_JSON must define every acceptance workload exactly once",
    );
  }

  const results = {} as LatencyExpectedResults;
  for (const workload of latencyAcceptanceWorkloads) {
    const candidate = record[workload];
    if (
      !candidate ||
      typeof candidate !== "object" ||
      Array.isArray(candidate)
    ) {
      throw new Error(`${workload} expected result must be an object`);
    }
    const { identitySha256, total } = candidate as Record<string, unknown>;
    if (
      typeof identitySha256 !== "string" ||
      !/^[0-9a-f]{64}$/.test(identitySha256) ||
      typeof total !== "number" ||
      !Number.isSafeInteger(total) ||
      total <= 0
    ) {
      throw new Error(
        `${workload} expected result requires a positive integer total and lowercase SHA-256 identity hash`,
      );
    }
    results[workload] = { identitySha256, total };
  }
  return results;
}

export function readE2EEnv(): E2EEnv {
  return readOptionalE2EEnv();
}

export function requireE2EAuthEnv(): RequiredE2EAuthEnv {
  return validateRequiredE2EAuthEnv(readE2EEnv());
}

export function requireE2ESuiteEnv(): RequiredE2EEnv {
  return validateRequiredE2ESuiteEnv(readE2EEnv());
}

export function validateRequiredE2EAuthEnv(env: E2EEnv): RequiredE2EAuthEnv {
  if (new URL(env.baseUrl).hostname !== new URL(env.apiBaseUrl).hostname) {
    throw new Error(
      "E2E frontend and API URLs must use the same hostname for the session cookie.",
    );
  }
  if (
    !env.username ||
    !env.password ||
    !env.expectedPrincipalId ||
    !env.runId
  ) {
    throw new Error(
      "E2E_USERNAME, E2E_PASSWORD, E2E_EXPECTED_PRINCIPAL_ID, and E2E_RUN_ID are required.",
    );
  }
  if (!/^[a-z][a-z0-9._-]{2,63}$/.test(env.username)) {
    throw new Error("E2E_USERNAME has an invalid format.");
  }
  const passwordLength = Buffer.byteLength(env.password, "utf8");
  if (
    passwordLength < 32 ||
    passwordLength > 64 ||
    env.password.includes("\0") ||
    env.password.includes("\r") ||
    env.password.includes("\n")
  ) {
    throw new Error("E2E_PASSWORD must contain 32 to 64 safe bytes.");
  }
  if (
    !/^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(
      env.runId,
    )
  ) {
    throw new Error("E2E_RUN_ID must be a canonical lowercase UUID.");
  }
  return {
    ...env,
    expectedPrincipalId: env.expectedPrincipalId,
    expectedUsername: env.username,
    password: env.password,
    runId: env.runId,
    username: env.username,
  };
}

export function validateRequiredE2ESuiteEnv(env: E2EEnv): RequiredE2EEnv {
  const required = validateRequiredE2EAuthEnv(env);
  if (!required.remoteMutationsEnabled) {
    throw new Error("E2E_REMOTE_MUTATIONS must be exactly 1.");
  }
  if (!required.remoteMinioAlias) {
    throw new Error("E2E_REMOTE_MINIO_ALIAS is required.");
  }
  if (!/^[a-zA-Z0-9_.-]{1,64}$/.test(required.remoteMinioAlias)) {
    throw new Error("E2E_REMOTE_MINIO_ALIAS has an invalid format.");
  }
  return required;
}

export function requireLatencySLOEnv(): RequiredLatencySLOEnv {
  return validateRequiredLatencySLOEnv(readE2EEnv());
}

export function validateRequiredLatencySLOEnv(
  env: E2EEnv,
): RequiredLatencySLOEnv {
  const generatingAttestation =
    process.env.E2E_LATENCY_SLO_GENERATE_ATTESTATION === "1";
  if (!env.latencySLOEnvironment) {
    throw new Error(
      "Latency SLO tests require E2E_LATENCY_SLO_SAFE_ENV=dev or replica; production tunnels are forbidden.",
    );
  }
  if (!env.latencySLOSnapshot) {
    throw new Error(
      "Latency SLO tests require E2E_LATENCY_SLO_SNAPSHOT identifying an immutable fixture snapshot.",
    );
  }
  if (!env.latencySLOBaseURL) {
    throw new Error(
      "Latency SLO tests require an explicit E2E_LATENCY_SLO_BASE_URL.",
    );
  }
  if (!env.latencySLOMode) {
    throw new Error(
      "Latency SLO tests require E2E_LATENCY_SLO_MODE=characterization or acceptance.",
    );
  }
  if (generatingAttestation && env.latencySLOMode !== "acceptance") {
    throw new Error("Snapshot attestation generation requires acceptance mode");
  }
  if (!env.latencySLOExpectedResults && !generatingAttestation) {
    throw new Error(
      "Latency SLO tests require snapshot-attested E2E_LATENCY_SLO_EXPECTED_RESULTS_JSON totals and identity hashes.",
    );
  }
  if (!env.latencySLOCompanyBin || !/^\d{12}$/.test(env.latencySLOCompanyBin)) {
    throw new Error(
      "Latency SLO tests require a 12-digit E2E_LATENCY_SLO_COMPANY_BIN from the declared snapshot.",
    );
  }
  if (
    !env.latencySLOCompanyName ||
    env.latencySLOCompanyName.length < 2 ||
    env.latencySLOCompanyName.includes("\0") ||
    env.latencySLOCompanyName.includes("\r") ||
    env.latencySLOCompanyName.includes("\n")
  ) {
    throw new Error(
      "Latency SLO tests require a safe E2E_LATENCY_SLO_COMPANY_NAME from the declared snapshot.",
    );
  }
  if (!env.latencySLOUnitAnomalyID) {
    throw new Error(
      "Latency SLO tests require E2E_LATENCY_SLO_UNIT_ANOMALY_ID from the declared snapshot.",
    );
  }
  if (!env.latencySLOUnitAnomalyMinGroupSize) {
    throw new Error(
      "Latency SLO tests require E2E_LATENCY_SLO_UNIT_ANOMALY_MIN_GROUP_SIZE from the declared snapshot.",
    );
  }
  if (!env.latencySLOSuspiciousRegionID) {
    throw new Error(
      "Latency SLO tests require E2E_LATENCY_SLO_SUSPICIOUS_REGION_ID from the declared snapshot.",
    );
  }
  if (!env.latencySLOSuspiciousTradeMethod) {
    throw new Error(
      "Latency SLO tests require E2E_LATENCY_SLO_SUSPICIOUS_TRADE_METHOD from the declared snapshot.",
    );
  }
  if (env.remoteMutationsEnabled) {
    throw new Error("Latency SLO tests reject E2E_REMOTE_MUTATIONS=1");
  }
  if (!env.remoteHost || !env.remoteDbContainer) {
    throw new Error(
      "Latency SLO tests require an explicit non-production lifecycle host and database container",
    );
  }
  assertNoKnownProductionRemoteTargets(env);
  if (!env.skipBackend || env.backendCommand.trim() !== "") {
    throw new Error(
      "Latency SLO tests require E2E_SKIP_BACKEND=1 and an empty E2E_BACKEND_COMMAND; provision the loopback API endpoint outside Playwright",
    );
  }
  if (env.latencySLOMode === "acceptance") {
    if (env.latencySLOSampleCount !== 30) {
      throw new Error(
        "Acceptance latency SLO runs require exactly 30 measured attempts; failures are not replaced",
      );
    }
    if (env.latencySLOWarmupCount < 5) {
      throw new Error("Acceptance latency SLO runs require at least 5 warmups");
    }
  } else {
    if (env.latencySLOSampleCount !== 1) {
      throw new Error(
        "Characterization latency SLO runs require exactly 1 measured attempt",
      );
    }
    if (env.latencySLOWarmupCount !== 0) {
      throw new Error("Characterization latency SLO runs require zero warmups");
    }
  }
  const auth = validateRequiredE2EAuthEnv(env);
  return {
    ...auth,
    latencySLOEnvironment: env.latencySLOEnvironment,
    latencySLOExpectedResults:
      env.latencySLOExpectedResults ?? ({} as LatencyExpectedResults),
    latencySLOBaseURL: env.latencySLOBaseURL,
    latencySLOCompanyBin: env.latencySLOCompanyBin,
    latencySLOCompanyName: env.latencySLOCompanyName,
    latencySLOMode: env.latencySLOMode,
    latencySLOSnapshot: env.latencySLOSnapshot,
    latencySLOSuspiciousRegionID: env.latencySLOSuspiciousRegionID,
    latencySLOSuspiciousTradeMethod: env.latencySLOSuspiciousTradeMethod,
    latencySLOUnitAnomalyID: env.latencySLOUnitAnomalyID,
    latencySLOUnitAnomalyMinGroupSize: env.latencySLOUnitAnomalyMinGroupSize,
  };
}

export function requireRemoteMutationEnv() {
  const env = readE2EEnv();
  if (!env.remoteMutationsEnabled) {
    throw new Error(
      "Mutable E2E tests require E2E_REMOTE_MUTATIONS=1 in src/frontend/.env.e2e.local.",
    );
  }
  const { expectedPrincipalId, expectedUsername, remoteMinioAlias, runId } =
    env;
  if (
    !expectedUsername ||
    !expectedPrincipalId ||
    !runId ||
    !remoteMinioAlias
  ) {
    throw new Error(
      "Mutable E2E tests require E2E_USERNAME, E2E_EXPECTED_PRINCIPAL_ID, E2E_RUN_ID, and E2E_REMOTE_MINIO_ALIAS for scoped export cleanup.",
    );
  }
  if (!/^[a-zA-Z0-9_.-]{1,64}$/.test(remoteMinioAlias)) {
    throw new Error("E2E_REMOTE_MINIO_ALIAS has an invalid format.");
  }
  return {
    ...env,
    expectedPrincipalId,
    expectedUsername,
    remoteMinioAlias,
    runId,
  };
}

function assertNoKnownProductionRemoteTargets(env: E2EEnv) {
  if (env.remoteHost.trim().toLowerCase() === "aq") {
    throw new Error("E2E remote host aq is a known production target");
  }
  for (const value of [
    env.remoteApiContainer,
    env.remoteDbContainer,
    env.remoteMinioContainer,
  ]) {
    if (value.trim().toLowerCase().startsWith("daca-prod-")) {
      throw new Error(
        `E2E remote container ${value} is a known production target`,
      );
    }
  }
}
