import { defineConfig } from "@julr/vite-plugin-validate-env";
import { z } from "zod";

export default defineConfig({
  validator: "standard",
  schema: {
    VITE_SERVER_URL: z
      .string()
      .url()
      .optional()
      .default("https://api.adalqarau.kz/"),
  },
});
