import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

export type E2EEnv = {
  apiBaseUrl: string;
  backendCommand: string;
  backendHealthUrl: string;
  baseUrl: string;
  expectedPrincipalId?: number;
  expectedUsername?: string;
  runId?: string;
  frontendCommand: string;
  password?: string;
  remoteDbContainer: string;
  remoteHost: string;
  remoteMinioAlias: string;
  remoteMinioContainer: string;
  remoteMutationsEnabled: boolean;
  skipBackend: boolean;
  skipFrontend: boolean;
  username?: string;
};

export type RequiredE2EEnv = E2EEnv & {
  expectedPrincipalId: number;
  expectedUsername: string;
  password: string;
  runId: string;
  username: string;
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

function assertLoopbackUrl(name: string, value: string) {
  const hostname = new URL(value).hostname;
  if (!["localhost", "127.0.0.1", "[::1]"].includes(hostname)) {
    throw new Error(
      `${name} must use a loopback hostname; received ${hostname}`,
    );
  }
}

function assertRemoteHost(value: string) {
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

  const apiBaseUrl =
    readEnv("E2E_LOCAL_API_BASE_URL") ??
    readEnv("E2E_API_BASE_URL") ??
    "http://127.0.0.1:7000";
  const baseUrl =
    readEnv("E2E_LOCAL_BASE_URL") ??
    readEnv("E2E_BASE_URL") ??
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
    password: readEnv("E2E_PASSWORD"),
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

export function readE2EEnv(): E2EEnv {
  return readOptionalE2EEnv();
}

export function requireE2ESuiteEnv(): RequiredE2EEnv {
  return validateRequiredE2ESuiteEnv(readE2EEnv());
}

export function validateRequiredE2ESuiteEnv(env: E2EEnv): RequiredE2EEnv {
  if (new URL(env.baseUrl).hostname !== new URL(env.apiBaseUrl).hostname) {
    throw new Error(
      "E2E frontend and API URLs must use the same hostname for the session cookie.",
    );
  }
  if (!env.remoteMutationsEnabled) {
    throw new Error("E2E_REMOTE_MUTATIONS must be exactly 1.");
  }
  if (
    !env.username ||
    !env.password ||
    !env.expectedPrincipalId ||
    !env.runId ||
    !env.remoteMinioAlias
  ) {
    throw new Error(
      "E2E_USERNAME, E2E_PASSWORD, E2E_EXPECTED_PRINCIPAL_ID, E2E_RUN_ID, and E2E_REMOTE_MINIO_ALIAS are required.",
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
  if (!/^[a-zA-Z0-9_.-]{1,64}$/.test(env.remoteMinioAlias)) {
    throw new Error("E2E_REMOTE_MINIO_ALIAS has an invalid format.");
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
      "Mutable E2E tests require E2E_USERNAME, E2E_EXPECTED_PRINCIPAL_ID, E2E_RUN_ID, and E2E_REMOTE_MINIO_ALIAS for scoped rollback.",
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
