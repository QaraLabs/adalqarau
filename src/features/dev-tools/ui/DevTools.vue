<script setup lang="ts">
import { Settings } from "lucide-vue-next";
import { useLocalStorage } from "@vueuse/core";
import { IS_PROD, CUSTOM_API_URL } from "@/shared/config";
import { Popover, PopoverContent, PopoverTrigger } from "@/shared/ui/popover";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/shared/ui/tabs";
import { RadioGroup, RadioGroupItem } from "@/shared/ui/radio-group";
import { getDevToolsKey, getDevSettings } from "../lib";

const devSettings = useLocalStorage(getDevToolsKey, getDevSettings());

const AVAILABLE_HOSTS = {
  production: "https://api.daca.kz/",
  stage: "https://dev-api.daca.kz/",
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
  <div v-if="!IS_PROD" class="fixed bottom-3 left-3 flex gap-1">
    <Popover>
      <PopoverTrigger>
        <Button size="icon">
          <Settings />
        </Button>
      </PopoverTrigger>
      <PopoverContent>
        <Tabs default-value="api">
          <TabsList class="grid w-full grid-cols-2">
            <TabsTrigger value="api"> API </TabsTrigger>
            <TabsTrigger value="wip"> N/A </TabsTrigger>
          </TabsList>
          <TabsContent value="api">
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
          </TabsContent>
        </Tabs>
      </PopoverContent>
    </Popover>
  </div>
</template>
