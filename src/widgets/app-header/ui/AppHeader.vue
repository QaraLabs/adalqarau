<script setup lang="ts">
import { SidebarTrigger } from "@/shared/ui/sidebar";
import { EnvironmentSwitcher } from "@/features/environment-switcher";
</script>

<template>
  <div class="h-10 w-full">
    <div class="flex items-center justify-between gap-6">
      <SidebarTrigger class="mt-0.5 -ml-2" />
      <div class="max-w-md flex-1"></div>
      <div class="flex items-center gap-2">
        <EnvironmentSwitcher />
      </div>
    </div>
  </div>
</template>
