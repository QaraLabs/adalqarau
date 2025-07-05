<script setup lang="ts">
import { ThemeSwitcher } from "@/features/theme-switcher";
import ClientVersion from "./ClientVersion.vue";
</script>

<template>
  <footer
    class="container flex items-center justify-between gap-x-4 gap-y-3 border-t py-6"
  >
    <div class="flex flex-wrap gap-2">
      <ClientVersion class="text-xs text-muted-foreground" />
    </div>
    <ThemeSwitcher />
  </footer>
</template>
