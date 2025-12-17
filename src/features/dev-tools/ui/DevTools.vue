<script setup lang="ts">
import { Settings } from "lucide-vue-next";
import { useLocalStorage } from "@vueuse/core";
import { IS_PROD, CUSTOM_API_URL } from "@/shared/config";
import { Popover, PopoverContent, PopoverTrigger } from "@/shared/ui/popover";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { RadioGroup, RadioGroupItem } from "@/shared/ui/radio-group";
import { useUserStore } from "@/shared/stores/user";
import { getDevToolsKey, getDevSettings } from "../lib";

const userStore = useUserStore();

// Don't show DevTools when user is authorized (EnvironmentSwitcher is shown in header instead)
const showDevTools = !IS_PROD && !userStore.authorized;

const devSettings = useLocalStorage(getDevToolsKey, getDevSettings());

const AVAILABLE_HOSTS = {
  production: "https://api.daca.kz/",
  test: "https://api-test.daca.kz/",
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
  <div v-if="showDevTools" class="fixed right-3 top-3 z-50 flex gap-1">
    <Popover>
      <PopoverTrigger>
        <Button size="icon" variant="outline">
          <Settings class="h-4 w-4" />
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end">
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
      </PopoverContent>
    </Popover>
  </div>
</template>
