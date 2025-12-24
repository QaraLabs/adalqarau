import { computed } from "vue";
import { defineStore } from "pinia";
import { useColorMode } from "@vueuse/core";
import { getStorageKey } from "@/shared/lib/utils";

export type ThemeMode = "auto" | "light" | "dark";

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

  const setTheme = (mode: ThemeMode) => {
    storedTheme.value = mode;
  };

  const themeMode = computed<ThemeMode>(() => storedTheme.value as ThemeMode);

  const theme = computed<"light" | "dark">(() => {
    if (storedTheme.value === "auto") {
      return systemTheme.value;
    }

    return storedTheme.value;
  });

  return {
    theme,
    themeMode,
    toggleTheme,
    setTheme,
  };
});
