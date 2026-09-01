//  @ts-check

import { tanstackConfig } from "@tanstack/eslint-config";
import pluginQuery from "@tanstack/eslint-plugin-query";
import pluginRouter from "@tanstack/eslint-plugin-router";
import skipFormatting from "eslint-config-prettier/flat";
import pluginOxlint from "eslint-plugin-oxlint";
import reactHooksPlugin from "eslint-plugin-react-hooks";
import { globalIgnores } from "eslint/config";

export default [
  ...tanstackConfig,
  {
    rules: {
      "import/order": "off",
      "sort-imports": "off",
    },
  },

  ...pluginRouter.configs["flat/recommended"],

  ...pluginQuery.configs["flat/recommended"],

  {
    rules: {
      "@tanstack/query/exhaustive-deps": "off",
    },
  },

  {
    files: ["**/*.{ts,tsx,js,jsx}"],
    plugins: {
      "react-hooks": reactHooksPlugin,
    },
    rules: {
      "react-hooks/rules-of-hooks": "error",
      "react-hooks/exhaustive-deps": "warn",

      "@typescript-eslint/no-unused-vars": [
        "warn",
        { argsIgnorePattern: "^_", varsIgnorePattern: "^_" },
      ],
      "@typescript-eslint/array-type": "off",

      "no-shadow": "off",
      "@typescript-eslint/no-unnecessary-condition": "off",
    },
  },

  globalIgnores([
    ".output/**",
    "**/*.gen*",
    "**/i18n/**",
    "src/paraglide/**",
    "**/dist/**",
  ]),

  ...pluginOxlint.configs["flat/recommended"],

  skipFormatting,
];
