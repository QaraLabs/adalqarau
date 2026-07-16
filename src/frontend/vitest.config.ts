import { playwright } from "@vitest/browser-playwright";
import path from "node:path";
import { fileURLToPath, URL } from "node:url";
import { defineConfig, mergeConfig } from "vitest/config";
import viteConfig from "./vite.config";

const frontendDir = fileURLToPath(new URL(".", import.meta.url));
const fedoraDependencyRoot = path.join(
  frontendDir,
  ".cache/playwright-fedora-libs/current",
);
const browserEnv = {
  ...Object.fromEntries(
    Object.entries(process.env).filter(
      (entry): entry is [string, string] => entry[1] != null,
    ),
  ),
  LD_LIBRARY_PATH: [
    path.join(fedoraDependencyRoot, "usr/lib64"),
    process.env.LD_LIBRARY_PATH,
  ]
    .filter(Boolean)
    .join(":"),
  FONTCONFIG_FILE: path.join(fedoraDependencyRoot, "etc/fonts/fonts.conf"),
};

export default mergeConfig(
  viteConfig,
  defineConfig({
    resolve: {
      alias: {
        "@": fileURLToPath(new URL("./src", import.meta.url)),
      },
    },
    test: {
      projects: [
        {
          extends: true,
          test: {
            name: "unit",
            environment: "node",
            include: [
              "src/**/*.test.ts",
              "src/**/*.test.tsx",
              "e2e/support/**/*.test.ts",
            ],
            exclude: [
              "src/**/*.browser.test.ts",
              "src/**/*.browser.test.tsx",
              "node_modules/**",
              "dist/**",
            ],
          },
        },
        {
          extends: true,
          test: {
            name: "browser",
            include: ["src/**/*.browser.test.ts", "src/**/*.browser.test.tsx"],
            browser: {
              enabled: true,
              provider: playwright({ launchOptions: { env: browserEnv } }),
              headless: true,
              instances: [{ browser: "chromium" }],
            },
          },
        },
      ],
    },
  }),
);
