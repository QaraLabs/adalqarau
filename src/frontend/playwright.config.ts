import { defineConfig, devices } from "@playwright/test";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { readOptionalE2EEnv, requireLatencySLOEnv } from "./e2e/support/env";

const isLatencySLOInvocation = process.argv.some((argument) =>
  argument.includes("search-performance.spec.ts"),
);
const env = isLatencySLOInvocation
  ? requireLatencySLOEnv()
  : readOptionalE2EEnv();
const currentFile = fileURLToPath(import.meta.url);
const frontendDir = path.dirname(currentFile);
const backendDir = path.resolve(frontendDir, "../backend");
const fedoraDependencyRoot = path.join(
  frontendDir,
  ".cache/playwright-fedora-libs/current",
);
const fedoraLibraryPath = path.join(fedoraDependencyRoot, "usr/lib64");

const safeChildEnvNames = [
  "HOME",
  "PATH",
  "SHELL",
  "SSH_AUTH_SOCK",
  "TMPDIR",
  "USER",
  "XDG_CACHE_HOME",
  "XDG_CONFIG_HOME",
  "XDG_RUNTIME_DIR",
] as const;

function safeChildEnv(overrides: Record<string, string> = {}) {
  const inherited = Object.fromEntries(
    safeChildEnvNames.flatMap((name) =>
      process.env[name] ? [[name, process.env[name]]] : [],
    ),
  );
  for (const [name, value] of Object.entries(process.env)) {
    if ((name === "LANG" || name.startsWith("LC_")) && value) {
      inherited[name] = value;
    }
  }
  return { ...inherited, ...overrides };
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
          reuseExistingServer: false,
          timeout: 180_000,
          env: safeChildEnv({ TELEGRAM_DISABLED: "1" }),
        },
      ]),
  ...(env.skipFrontend
    ? []
    : [
        {
          command: env.frontendCommand,
          cwd: frontendDir,
          url: env.baseUrl,
          reuseExistingServer: false,
          timeout: 120_000,
          env: safeChildEnv({
            API_BASE_URL: env.apiBaseUrl,
            E2E_FRONTEND_AUTH_BRIDGE: "1",
            VITE_API_BASE_URL: env.apiBaseUrl,
          }),
        },
      ]),
];

export default defineConfig({
  globalSetup: isLatencySLOInvocation
    ? "./e2e/latency-global-setup.ts"
    : "./e2e/global-setup.ts",
  globalTeardown: isLatencySLOInvocation
    ? "./e2e/latency-global-teardown.ts"
    : "./e2e/global-teardown.ts",
  testDir: "./e2e",
  testMatch: "**/*.spec.ts",
  testIgnore: isLatencySLOInvocation ? [] : ["**/search-performance.spec.ts"],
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
    trace: "off",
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
            ...safeChildEnv(),
            ...(process.env.DISPLAY ? { DISPLAY: process.env.DISPLAY } : {}),
            ...(process.env.WAYLAND_DISPLAY
              ? { WAYLAND_DISPLAY: process.env.WAYLAND_DISPLAY }
              : {}),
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
