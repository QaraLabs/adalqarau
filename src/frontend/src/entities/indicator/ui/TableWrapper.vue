<script setup lang="ts">
import { Loader2 } from "lucide-vue-next";
import { Skeleton } from "@/shared/ui/skeleton";
import LastUpdatedLabel from "@/shared/ui/last-updated/LastUpdatedLabel.vue";

defineProps<{
  isPending: boolean;
  isFetching?: boolean;
  lastUpdated?: string | number | Date | null;
}>();
</script>

<template>
  <!-- Filters toolbar -->
  <div class="rounded-lg border bg-card/50 p-3 shadow-sm">
    <div
      class="grid gap-3 lg:grid-cols-[minmax(360px,1fr)_auto] lg:items-stretch"
    >
      <div class="min-w-0">
        <div class="flex min-w-0 flex-col gap-3">
          <div class="min-w-0">
            <slot name="search" />
          </div>

          <div
            v-if="
              $slots.year ||
              $slots.method ||
              $slots['deviation-type'] ||
              $slots.status
            "
            class="grid grid-cols-2 gap-2 md:flex md:flex-wrap md:items-center"
          >
            <slot name="year" />
            <slot name="method" />
            <slot name="deviation-type" />
            <slot name="status" />
          </div>
        </div>
      </div>

      <div
        v-if="$slots.unload || lastUpdated"
        class="flex w-full flex-col items-end gap-1.5 lg:w-auto"
      >
        <div class="flex w-full justify-end sm:w-auto">
          <slot name="unload" />
        </div>
        <LastUpdatedLabel :value="lastUpdated" />
      </div>
    </div>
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
  <div v-else class="relative">
    <slot />
    <!-- Loading overlay for pagination/filtering -->
    <div
      v-if="isFetching && !isPending"
      class="absolute inset-0 z-10 flex items-center justify-center rounded-md bg-background/60 backdrop-blur-[1px]"
    >
      <Loader2 class="h-8 w-8 animate-spin text-muted-foreground" />
    </div>
  </div>

  <div class="my-4" />

  <!-- Pagination -->
  <slot name="pagination" />
</template>
