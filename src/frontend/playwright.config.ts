import { defineConfig, devices } from "@playwright/test";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { readOptionalE2EEnv } from "./e2e/support/env";

const env = readOptionalE2EEnv();
const currentFile = fileURLToPath(import.meta.url);
const frontendDir = path.dirname(currentFile);
const backendDir = path.resolve(frontendDir, "../backend");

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
    "/run/current-system/sw/bin/chromium",
    "/run/current-system/sw/bin/google-chrome-stable",
    path.join(process.env.HOME ?? "", ".nix-profile/bin/chromium"),
    path.join(process.env.HOME ?? "", ".nix-profile/bin/google-chrome-stable"),
  ];

  return candidates.find((candidate) => candidate && fs.existsSync(candidate));
}

const executablePath = chromiumExecutablePath();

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
  webServer:
    env.mode === "local" && !env.skipWebServer
      ? [
          {
            command: env.backendCommand,
            cwd: backendDir,
            url: env.backendHealthUrl,
            reuseExistingServer: true,
            timeout: 180_000,
            env: webServerEnv({
              TELEGRAM_DISABLED: "1",
            }),
          },
          {
            command: env.frontendCommand,
            cwd: frontendDir,
            url: env.baseUrl,
            reuseExistingServer: true,
            timeout: 120_000,
            env: webServerEnv({
              API_BASE_URL: env.apiBaseUrl,
              VITE_API_BASE_URL: env.apiBaseUrl,
            }),
          },
        ]
      : undefined,
  projects: [
    {
      name: `${env.mode}-chromium`,
      use: {
        ...devices["Desktop Chrome"],
        ...(executablePath ? { launchOptions: { executablePath } } : {}),
      },
    },
  ],
});
