// import { nitro } from "nitro/vite";
import { cloudflare } from "@cloudflare/vite-plugin";
import { paraglideVitePlugin } from "@inlang/paraglide-js";
import tailwindcss from "@tailwindcss/vite";
import { devtools } from "@tanstack/devtools-vite";
import { tanstackStart } from "@tanstack/react-start/plugin/vite";
import viteReact from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import pkg from "./package.json" with { type: "json" };

const isTestMode =
  process.env.VITEST === "true" ||
  process.env.NODE_ENV === "test" ||
  process.argv.some((arg) => arg.includes("vitest"));

const commitSha =
  process.env.WORKERS_CI_COMMIT_SHA ??
  process.env.COMMIT_SHA ??
  process.env.CF_PAGES_COMMIT_SHA ??
  process.env.GITHUB_SHA;

const buildInfo = {
  branch: process.env.WORKERS_CI_BRANCH ?? process.env.CF_PAGES_BRANCH ?? null,
  sha: commitSha ?? null,
  version: `${pkg.version}${commitSha ? `.${commitSha.slice(0, 8)}` : ""}`,
};

const config = defineConfig(({ command }) => ({
  resolve: {
    tsconfigPaths: true,
  },
  define: {
    __BUILD_INFO__: JSON.stringify(buildInfo),
  },
  build: {
    rolldownOptions: {
      output: {
        codeSplitting: {
          groups: [
            {
              name: "zrender-vendor",
              test: /node_modules[\\/]zrender[\\/]/,
              priority: 2,
            },
            {
              name: "echarts-vendor",
              test: /node_modules[\\/]echarts[\\/]/,
              priority: 1,
            },
          ],
        },
      },
    },
  },
  plugins: [
    ...(command === "serve" && !isTestMode ? [devtools()] : []),
    paraglideVitePlugin({
      project: "./project.inlang",
      outdir: "./src/paraglide",
      cookieName: "PARAGLIDE_LOCALE",
      strategy: ["cookie", "baseLocale"],
    }),
    ...(isTestMode
      ? []
      : [
          // nitro(),
          cloudflare({ viteEnvironment: { name: "ssr" } }),
        ]),
    tailwindcss(),
    tanstackStart(),
    viteReact(),
  ],
}));

export default config;
