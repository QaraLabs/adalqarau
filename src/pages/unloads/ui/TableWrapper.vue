<script setup lang="ts">
import { Skeleton } from "@/shared/ui/skeleton";

defineProps<{
  isPending: boolean;
}>();
</script>

<template>
  <template v-if="isPending">
    <div class="flex flex-col gap-1">
      <Skeleton v-for="i in 15" :key="i" class="h-12 w-full" />
    </div>
  </template>
  <slot v-else> </slot>
</template>
