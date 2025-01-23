<script setup lang="ts">
import { MonoLogo } from "@/shared/ui/logo";
import { MODE } from "@/shared/config";
import ClientVersion from "./ClientVersion.vue";
</script>

<template>
  <footer
    class="container flex flex-wrap items-center justify-between gap-x-4 gap-y-3 py-6"
  >
    <div
      class="flex w-full flex-wrap items-center justify-between gap-x-4 gap-y-3 border-t py-4"
    >
      <div class="flex flex-wrap gap-2 text-sm text-muted-foreground">
        <ClientVersion /> {{ MODE }}
      </div>
    </div>
  </footer>
</template>
