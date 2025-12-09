<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { cn } from "@/shared/ui/utils";

const props = defineProps<{
  class?: HTMLAttributes["class"];
}>();
</script>

<template>
  <div data-slot="page" :class="cn('flex flex-col gap-5 pb-12', props.class)">
    <slot />
  </div>
</template>
