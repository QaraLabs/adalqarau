<script setup lang="ts">
import { Skeleton } from "@/shared/ui/skeleton";

defineProps<{
  isPending: boolean;
}>();
</script>

<template>
  <!-- Filters toolbar -->
  <div
    class="flex w-full flex-wrap items-center justify-between gap-3 rounded-lg border bg-card/50 p-3"
  >
    <div class="flex flex-wrap items-center gap-3 md:flex-nowrap">
      <slot name="search" />
      <slot name="year" />
      <slot name="method" />
      <slot name="status" />
      <slot name="deviation-type" />
    </div>
    <slot name="unload" />
  </div>

  <div class="my-4" />

  <!-- Loading state -->
  <template v-if="isPending">
    <div class="space-y-2">
      <!-- Header skeleton -->
      <div class="flex gap-4 rounded-lg bg-secondary/50 p-3">
        <Skeleton class="h-4 w-16" />
        <Skeleton class="h-4 w-24" />
        <Skeleton class="h-4 w-32" />
        <Skeleton class="h-4 w-28" />
        <Skeleton class="ml-auto h-4 w-20" />
      </div>
      <!-- Row skeletons with stagger animation -->
      <div
        v-for="i in 10"
        :key="i"
        class="flex animate-pulse items-center gap-4 rounded-lg border border-transparent bg-card p-3"
        :style="{ animationDelay: `${i * 50}ms` }"
      >
        <Skeleton class="h-4 w-12" />
        <Skeleton class="h-4 w-20" />
        <Skeleton class="h-4 w-28" />
        <Skeleton class="h-4 w-24" />
        <Skeleton class="h-4 w-16" />
        <Skeleton class="ml-auto h-8 w-8 rounded-md" />
      </div>
    </div>
  </template>

  <!-- Content -->
  <slot v-else />

  <div class="my-4" />

  <!-- Pagination -->
  <slot name="pagination" />
</template>
