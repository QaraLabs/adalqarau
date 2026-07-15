import { defineConfig, devices } from "@playwright/test";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { readOptionalE2EEnv } from "./e2e/support/env";

const env = readOptionalE2EEnv();
const currentFile = fileURLToPath(import.meta.url);
const frontendDir = path.dirname(currentFile);
const backendDir = path.resolve(frontendDir, "../backend");
const fedoraDependencyRoot = path.join(
  frontendDir,
  ".cache/playwright-fedora-libs/current",
);
const fedoraLibraryPath = path.join(fedoraDependencyRoot, "usr/lib64");

function webServerEnv(overrides: Record<string, string> = {}) {
  return {
    ...Object.fromEntries(
      Object.entries(process.env).filter(
        (entry): entry is [string, string] => entry[1] != null,
      ),
    ),
    ...overrides,
  };
}

function chromiumExecutablePath() {
  const explicitPath =
    process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH ??
    process.env.CHROMIUM_EXECUTABLE_PATH;
  if (explicitPath) return explicitPath;

  const candidates = [
    "/usr/bin/chromium",
    "/usr/bin/chromium-browser",
    "/usr/bin/google-chrome",
    "/usr/bin/google-chrome-stable",
  ];

  return candidates.find((candidate) => candidate && fs.existsSync(candidate));
}

const executablePath = chromiumExecutablePath();
const webServers = [
  ...(env.skipBackend
    ? []
    : [
        {
          command: env.backendCommand,
          cwd: backendDir,
          url: env.backendHealthUrl,
          reuseExistingServer: true,
          timeout: 180_000,
          env: webServerEnv({ TELEGRAM_DISABLED: "1" }),
        },
      ]),
  ...(env.skipFrontend
    ? []
    : [
        {
          command: env.frontendCommand,
          cwd: frontendDir,
          url: env.baseUrl,
          reuseExistingServer: true,
          timeout: 120_000,
          env: webServerEnv({
            API_BASE_URL: env.apiBaseUrl,
            VITE_API_BASE_URL: env.apiBaseUrl,
            ...(env.authKey ? { E2E_AUTH_KEY: env.authKey } : {}),
            ...(env.authulaSessionCookie
              ? { E2E_AUTHULA_SESSION_COOKIE: env.authulaSessionCookie }
              : {}),
          }),
        },
      ]),
];

export default defineConfig({
  testDir: "./e2e",
  timeout: 120_000,
  expect: {
    timeout: 20_000,
  },
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [["list"]],
  use: {
    baseURL: env.baseUrl,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    video: "retain-on-failure",
  },
  webServer: webServers.length > 0 ? webServers : undefined,
  projects: [
    {
      name: "local-chromium",
      use: {
        ...devices["Desktop Chrome"],
        launchOptions: {
          ...(executablePath ? { executablePath } : {}),
          env: {
            ...Object.fromEntries(
              Object.entries(process.env).filter(
                (entry): entry is [string, string] => entry[1] != null,
              ),
            ),
            LD_LIBRARY_PATH: [fedoraLibraryPath, process.env.LD_LIBRARY_PATH]
              .filter(Boolean)
              .join(":"),
            FONTCONFIG_FILE: path.join(
              fedoraDependencyRoot,
              "etc/fonts/fonts.conf",
            ),
          },
        },
      },
    },
  ],
});
