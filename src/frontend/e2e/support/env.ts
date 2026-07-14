import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

type OptionalE2EEnv = {
  apiBaseUrl: string;
  baseUrl: string;
  backendCommand: string;
  backendHealthUrl: string;
  dbUrl?: string;
  frontendCommand: string;
  mode: "local" | "production";
  authulaSessionCookie?: string;
  expectedUsername?: string;
  skipWebServer: boolean;
  allowProductionMutations: boolean;
  allowSuspiciousFinalVerdicts: boolean;
};

type E2EEnv = {
  apiBaseUrl: string;
  baseUrl: string;
  backendCommand: string;
  backendHealthUrl: string;
  dbUrl?: string;
  frontendCommand: string;
  mode: "local" | "production";
  authulaSessionCookie?: string;
  expectedUsername?: string;
  skipWebServer: boolean;
  allowProductionMutations: boolean;
  allowSuspiciousFinalVerdicts: boolean;
};

const currentFile = fileURLToPath(import.meta.url);
const frontendDir = path.resolve(path.dirname(currentFile), "../..");
const repoRoot = path.resolve(frontendDir, "../..");
const backendDir = path.join(repoRoot, "src/backend");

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

function readEnv(name: string): string | undefined {
  const frontendEnv = parseEnvFile(path.join(frontendDir, ".env"));
  const backendEnv = parseEnvFile(path.join(backendDir, ".env"));
  const rootEnv = parseEnvFile(path.join(repoRoot, ".env"));
  return (
    process.env[name] ?? frontendEnv[name] ?? backendEnv[name] ?? rootEnv[name]
  );
}

function readMode() {
  return readEnv("E2E_MODE") === "production" ? "production" : "local";
}

function readAuthulaCookieFromEnv() {
  return (
    readEnv("E2E_AUTHULA_SESSION_COOKIE") ?? readEnv("E2E_AUTH_SESSION_COOKIE")
  );
}

function buildDatabaseUrl() {
  const explicitUrl = readEnv("E2E_DATABASE_URL") ?? readEnv("DATABASE_URL");
  if (explicitUrl) return explicitUrl;

  const host = readEnv("E2E_DB_HOST") ?? readEnv("DB_HOST");
  const user = readEnv("E2E_DB_USER") ?? readEnv("DB_USER");
  const database = readEnv("E2E_DB_NAME") ?? readEnv("DB_NAME");
  if (!host || !user || !database) return undefined;

  const url = new URL("postgresql://localhost");
  url.hostname = host;
  url.username = user;
  url.password = readEnv("E2E_DB_PASSWORD") ?? readEnv("DB_PASSWORD") ?? "";
  url.pathname = `/${database}`;

  const port = readEnv("E2E_DB_PORT") ?? readEnv("DB_PORT");
  if (port) url.port = port;

  const sslMode = readEnv("E2E_DB_SSLMODE") ?? readEnv("PGSSLMODE");
  if (sslMode) url.searchParams.set("sslmode", sslMode);

  return url.toString();
}

export function readOptionalE2EEnv(): OptionalE2EEnv {
  const mode = readMode();
  const localApiBaseUrl =
    readEnv("E2E_LOCAL_API_BASE_URL") ?? "http://127.0.0.1:7000";
  const apiBaseUrl =
    mode === "production"
      ? (readEnv("E2E_PRODUCTION_API_BASE_URL") ??
        readEnv("E2E_API_BASE_URL") ??
        "https://api.adalqarau.kz")
      : localApiBaseUrl;
  const baseUrl =
    mode === "production"
      ? (readEnv("E2E_PRODUCTION_BASE_URL") ??
        readEnv("E2E_BASE_URL") ??
        "https://adalqarau.kz")
      : (readEnv("E2E_LOCAL_BASE_URL") ?? "http://127.0.0.1:3000");
  const dbUrl = buildDatabaseUrl();
  const apiHostname = new URL(apiBaseUrl).hostname;
  const frontendHostname = new URL(baseUrl).hostname;
  const loopbackHostnames = ["localhost", "127.0.0.1", "[::1]"];
  const usesLoopbackApi = loopbackHostnames.includes(apiHostname);
  const usesLoopbackFrontend = loopbackHostnames.includes(frontendHostname);
  const allowProductionMutationsFlag = readEnv(
    "E2E_ALLOW_PRODUCTION_MUTATIONS",
  );
  const allowFlag = readEnv("E2E_ALLOW_SUSPICIOUS_FINAL_VERDICTS");

  return {
    apiBaseUrl,
    backendCommand: readEnv("E2E_BACKEND_COMMAND") ?? "go run ./cmd/api",
    backendHealthUrl:
      readEnv("E2E_BACKEND_HEALTH_URL") ??
      new URL("/health", localApiBaseUrl).toString(),
    baseUrl,
    dbUrl,
    frontendCommand:
      readEnv("E2E_FRONTEND_COMMAND") ?? "pnpm dev --host 127.0.0.1",
    mode,
    authulaSessionCookie: readAuthulaCookieFromEnv(),
    expectedUsername: readEnv("E2E_EXPECTED_USERNAME"),
    skipWebServer: readEnv("E2E_SKIP_WEBSERVER") === "1",
    allowProductionMutations:
      (usesLoopbackApi && usesLoopbackFrontend && mode === "local") ||
      allowProductionMutationsFlag === "1",
    allowSuspiciousFinalVerdicts:
      allowFlag === "1" ||
      (usesLoopbackApi &&
        usesLoopbackFrontend &&
        mode === "local" &&
        dbUrl != null),
  };
}

export function readE2EEnv(): E2EEnv {
  const optionalEnv = readOptionalE2EEnv();

  return {
    apiBaseUrl: optionalEnv.apiBaseUrl,
    backendCommand: optionalEnv.backendCommand,
    backendHealthUrl: optionalEnv.backendHealthUrl,
    baseUrl: optionalEnv.baseUrl,
    dbUrl: optionalEnv.dbUrl,
    frontendCommand: optionalEnv.frontendCommand,
    mode: optionalEnv.mode,
    authulaSessionCookie: optionalEnv.authulaSessionCookie,
    expectedUsername: optionalEnv.expectedUsername,
    skipWebServer: optionalEnv.skipWebServer,
    allowProductionMutations: optionalEnv.allowProductionMutations,
    allowSuspiciousFinalVerdicts: optionalEnv.allowSuspiciousFinalVerdicts,
  };
}
