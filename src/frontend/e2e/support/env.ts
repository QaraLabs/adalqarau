import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

type E2EEnv = {
  apiBaseUrl: string;
  authKey?: string;
  authulaSessionCookie?: string;
  backendCommand: string;
  backendHealthUrl: string;
  baseUrl: string;
  expectedUsername?: string;
  frontendCommand: string;
  remoteApiContainer: string;
  remoteDbContainer: string;
  remoteHost: string;
  remoteMinioContainer: string;
  remoteMutationsEnabled: boolean;
  skipBackend: boolean;
  skipFrontend: boolean;
};

const currentFile = fileURLToPath(import.meta.url);
export const frontendDir = path.resolve(path.dirname(currentFile), "../..");
const repoRoot = path.resolve(frontendDir, "../..");
const backendDir = path.join(repoRoot, "src/backend");
const envFiles = [
  path.join(frontendDir, ".env.e2e.local"),
  path.join(frontendDir, ".env.local"),
  path.join(frontendDir, ".env"),
  path.join(backendDir, ".env"),
  path.join(repoRoot, ".env"),
];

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

const fileEnv = Object.assign({}, ...[...envFiles].reverse().map(parseEnvFile));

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

export function readOptionalE2EEnv(): E2EEnv {
  if (readEnv("E2E_MODE") === "production") {
    throw new Error(
      "E2E_MODE=production is no longer supported. Run the local frontend and reach the API through the SSH tunnel.",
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

  return {
    apiBaseUrl,
    authKey: readEnv("E2E_AUTH_KEY"),
    authulaSessionCookie:
      readEnv("E2E_AUTHULA_SESSION_COOKIE") ??
      readEnv("E2E_AUTH_SESSION_COOKIE"),
    backendCommand:
      readEnv("E2E_BACKEND_COMMAND") ??
      "ssh -o BatchMode=yes -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -o ServerAliveCountMax=20 -N -L 7000:localhost:7000 aq",
    backendHealthUrl:
      readEnv("E2E_BACKEND_HEALTH_URL") ??
      new URL("/health", apiBaseUrl).toString(),
    baseUrl,
    expectedUsername: readEnv("E2E_EXPECTED_USERNAME"),
    frontendCommand:
      readEnv("E2E_FRONTEND_COMMAND") ?? "pnpm dev --host 127.0.0.1",
    remoteApiContainer:
      readEnv("E2E_REMOTE_API_CONTAINER") ?? "daca-prod-adalqarau",
    remoteDbContainer: readEnv("E2E_REMOTE_DB_CONTAINER") ?? "daca-prod-db",
    remoteHost: readEnv("E2E_REMOTE_HOST") ?? "aq",
    remoteMinioContainer:
      readEnv("E2E_REMOTE_MINIO_CONTAINER") ?? "daca-prod-minio",
    remoteMutationsEnabled: readEnv("E2E_REMOTE_MUTATIONS") === "1",
    skipBackend: readEnv("E2E_SKIP_BACKEND") === "1",
    skipFrontend: readEnv("E2E_SKIP_FRONTEND") === "1",
  };
}

export function readE2EEnv(): E2EEnv {
  return readOptionalE2EEnv();
}

export function requireRemoteMutationEnv() {
  const env = readE2EEnv();
  if (!env.remoteMutationsEnabled) {
    throw new Error(
      "Mutable E2E tests require E2E_REMOTE_MUTATIONS=1 in src/frontend/.env.e2e.local.",
    );
  }
  if (!env.expectedUsername) {
    throw new Error(
      "Mutable E2E tests require E2E_EXPECTED_USERNAME for scoped rollback.",
    );
  }
  return { ...env, expectedUsername: env.expectedUsername };
}
