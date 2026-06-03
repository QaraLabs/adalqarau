// import { nitro } from "nitro/vite";
import { cloudflare } from "@cloudflare/vite-plugin";
import { paraglideVitePlugin } from "@inlang/paraglide-js";
import tailwindcss from "@tailwindcss/vite";
import { devtools } from "@tanstack/devtools-vite";
import { tanstackStart } from "@tanstack/react-start/plugin/vite";
import viteReact from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const isTestMode =
  process.env.VITEST === "true" ||
  process.env.NODE_ENV === "test" ||
  process.argv.some((arg) => arg.includes("vitest"));

const config = defineConfig({
  resolve: {
    tsconfigPaths: true,
  },
  plugins: [
    devtools(),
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
});

export default config;
