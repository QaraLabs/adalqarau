<script setup lang="ts">
import { Skeleton } from "@/shared/ui/skeleton";

defineProps<{
  isPending: boolean;
}>();
</script>

<template>
  <!-- Loading state -->
  <template v-if="isPending">
    <div class="space-y-2">
      <!-- Header skeleton -->
      <div class="flex gap-4 rounded-lg bg-secondary/50 p-3">
        <Skeleton class="h-4 w-12" />
        <Skeleton class="h-4 w-28" />
        <Skeleton class="h-4 w-36" />
        <Skeleton class="h-4 w-20" />
        <Skeleton class="h-4 w-24" />
        <Skeleton class="h-4 w-24" />
        <Skeleton class="h-4 w-20" />
        <Skeleton class="ml-auto h-4 w-16" />
      </div>
      <!-- Row skeletons with stagger animation -->
      <div
        v-for="i in 8"
        :key="i"
        class="flex animate-pulse items-center gap-4 rounded-lg border border-transparent bg-card p-3"
        :style="{ animationDelay: `${i * 50}ms` }"
      >
        <Skeleton class="h-4 w-10" />
        <Skeleton class="h-4 w-24" />
        <Skeleton class="h-4 w-32" />
        <Skeleton class="h-6 w-16 rounded-full" />
        <Skeleton class="h-4 w-20" />
        <Skeleton class="h-4 w-20" />
        <Skeleton class="h-6 w-24 rounded-full" />
        <Skeleton class="ml-auto h-8 w-20 rounded-md" />
      </div>
    </div>
  </template>

  <!-- Content -->
  <slot v-else />
</template>
