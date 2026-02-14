<script setup lang="ts">
import { SidebarTrigger } from "@/shared/ui/sidebar";
import { Breadcrumb } from "@/shared/ui/breadcrumb";
</script>

<template>
  <div class="h-10 w-full">
    <div class="flex items-center justify-between gap-6">
      <div class="flex items-center gap-2">
        <SidebarTrigger class="mt-0.5 -ml-2" />
        <Breadcrumb />
      </div>
      <div class="max-w-md flex-1"></div>
    </div>
  </div>
</template>
