<script setup lang="ts">
import { Settings, Sun, Moon, Monitor } from "lucide-vue-next";
import { useLocalStorage } from "@vueuse/core";
import { IS_PROD, CUSTOM_API_URL } from "@/shared/config";
import { Popover, PopoverContent, PopoverTrigger } from "@/shared/ui/popover";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { RadioGroup, RadioGroupItem } from "@/shared/ui/radio-group";
import { useSettingsStore, type ThemeMode } from "@/shared/stores/settings";
import { getDevToolsKey, getDevSettings } from "../lib";

const settingsStore = useSettingsStore();

const themeOptions: { value: ThemeMode; label: string; icon: typeof Sun }[] = [
  { value: "auto", label: "Системная", icon: Monitor },
  { value: "light", label: "Светлая", icon: Sun },
  { value: "dark", label: "Тёмная", icon: Moon },
];

const devSettings = useLocalStorage(getDevToolsKey, getDevSettings());

const AVAILABLE_HOSTS = {
  local: "http://localhost:7000/",
  test: "https://api-test.daca.kz/",
  production: "https://api.daca.kz/",
} as const;

const API_LIST: Record<string, string> = {
  ...AVAILABLE_HOSTS,
};

if (CUSTOM_API_URL && !Object.values(API_LIST).includes(CUSTOM_API_URL)) {
  API_LIST[new URL(CUSTOM_API_URL).hostname] = CUSTOM_API_URL;
}

const reload = () => {
  window.location.reload();
};
</script>

<template>
  <div v-if="!IS_PROD" class="fixed top-3 right-3 z-50 flex gap-1">
    <Popover>
      <PopoverTrigger>
        <Button size="icon">
          <Settings />
        </Button>
      </PopoverTrigger>
      <PopoverContent class="w-56">
        <div class="space-y-4">
          <div class="space-y-2">
            <p class="text-sm font-medium">Тема</p>
            <RadioGroup
              :model-value="settingsStore.themeMode"
              @update:model-value="settingsStore.setTheme($event as ThemeMode)"
            >
              <div
                v-for="option in themeOptions"
                :key="option.value"
                class="flex items-center space-x-3"
              >
                <RadioGroupItem
                  :id="`theme-${option.value}`"
                  :value="option.value"
                />
                <Label
                  :for="`theme-${option.value}`"
                  class="flex items-center gap-2"
                >
                  <component :is="option.icon" class="h-4 w-4" />
                  {{ option.label }}
                </Label>
              </div>
            </RadioGroup>
          </div>
          <div class="space-y-2">
            <p class="text-sm font-medium">API</p>
            <RadioGroup
              v-model:model-value="devSettings.api"
              @update:model-value="reload()"
            >
              <div
                v-for="(url, key) in API_LIST"
                :key="url"
                class="flex items-center space-x-3"
              >
                <RadioGroupItem :id="key" :value="url" />
                <Label :for="key">
                  {{ key }}
                  <p class="text-xs text-muted-foreground">
                    {{ url }}
                  </p>
                </Label>
              </div>
            </RadioGroup>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  </div>
</template>
