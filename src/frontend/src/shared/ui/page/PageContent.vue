<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { cn } from "@/shared/ui/utils";

const props = defineProps<{
  class?: HTMLAttributes["class"];
}>();
</script>

<template>
  <div data-slot="page-content" :class="cn(props.class)">
    <slot />
  </div>
</template>
