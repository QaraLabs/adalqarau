import { defineConfig } from "@julr/vite-plugin-validate-env";
import { z } from "zod";

export default defineConfig({
  validator: "zod",
  schema: {
    VITE_SERVER_URL: z
      .string()
      .url()
      .optional()
      .default("https://daca-api.romanv.dev/"),
  },
});
