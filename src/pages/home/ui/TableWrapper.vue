<script setup lang="ts">
import { Skeleton } from "@/shared/ui/skeleton";

defineProps<{
  isPending: boolean;
}>();
</script>

<template>
  <div class="flex w-full flex-wrap items-center justify-between gap-3">
    <div class="flex flex-wrap items-center gap-3 md:flex-nowrap">
      <slot name="search"> </slot>
      <slot name="year"> </slot>
      <slot name="method"> </slot>
    </div>
    <slot name="unload"> </slot>
  </div>
  <div class="my-4" />
  <template v-if="isPending">
    <div class="flex flex-col gap-1">
      <Skeleton v-for="i in 15" :key="i" class="h-10 w-full" />
    </div>
  </template>
  <slot v-else> </slot>
  <div class="my-4" />
  <slot name="pagination"> </slot>
</template>
