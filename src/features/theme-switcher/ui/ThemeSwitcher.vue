<script setup lang="ts">
import { Sun, Moon } from "lucide-vue-next";
import { useSettingsStore } from "@/shared/stores/settings";
import { Button } from "@/shared/ui/button";

const settingsStore = useSettingsStore();

const toggleTheme = () => {
  settingsStore.toggleTheme();
};
</script>

<template>
  <slot :toggle-theme="toggleTheme" :theme="settingsStore.theme">
    <Button variant="ghost" size="icon" @click="toggleTheme">
      <component
        :is="settingsStore.theme === 'light' ? Sun : Moon"
        class="h-5 w-5"
      />
    </Button>
  </slot>
</template>
