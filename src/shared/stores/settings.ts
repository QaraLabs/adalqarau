import { computed } from "vue";
import { defineStore } from "pinia";
import { useColorMode, useStorage } from "@vueuse/core";
import { getStorageKey } from "@/shared/lib/utils";

export type Environment = "prod" | "test";

export const ENVIRONMENT_URLS: Record<Environment, string> = {
  prod: "https://api.daca.kz",
  test: "https://api-test.daca.kz",
};

export const useSettingsStore = defineStore("settings", () => {
  const { store: storedTheme, system: systemTheme } = useColorMode({
    modes: {
      light: "light",
      dark: "dark",
    },
    storageKey: getStorageKey("theme"),
  });

  const toggleTheme = () => {
    storedTheme.value = storedTheme.value === "light" ? "dark" : "light";
  };

  const theme = computed<"light" | "dark">(() => {
    if (storedTheme.value === "auto") {
      return systemTheme.value;
    }

    return storedTheme.value;
  });

  // Environment switching
  const environment = useStorage<Environment>(
    getStorageKey("environment"),
    "prod",
  );

  const apiUrl = computed(() => ENVIRONMENT_URLS[environment.value]);

  const toggleEnvironment = () => {
    environment.value = environment.value === "prod" ? "test" : "prod";
    // Reload the page to apply the new API URL
    window.location.reload();
  };

  return {
    theme,
    toggleTheme,
    environment,
    apiUrl,
    toggleEnvironment,
  };
});
