import { defineConfig } from "@julr/vite-plugin-validate-env";

export default defineConfig({
  validator: "standard",
  schema: {
    // Intentionally empty: frontend uses fixed production API base URL.
  },
});
