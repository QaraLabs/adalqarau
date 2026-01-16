<script setup lang="ts">
import { ArrowUpIcon, ArrowDownIcon } from "lucide-vue-next";

const props = defineProps<{
  current: number;
  previous: number;
}>();

function calculateDelta(current: number, previous: number) {
  const delta = current - previous;
  const percentage = (delta / previous) * 100;
  return {
    delta,
    percentage,
    increased: delta > 0,
  };
}

const diff = calculateDelta(props.current, props.previous);
</script>

<template>
  <div
    v-if="Math.round(diff.percentage) !== 0"
    :class="[
      'flex items-center text-xs',
      diff.increased ? 'text-green-600' : 'text-red-500',
    ]"
  >
    <component
      :is="diff.increased ? ArrowUpIcon : ArrowDownIcon"
      class="h-3 w-3"
    />
    {{ diff.percentage.toFixed(1) }}%
  </div>
</template>
