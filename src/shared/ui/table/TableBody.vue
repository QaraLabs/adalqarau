<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { cn } from "@/shared/lib/helpers";

const props = withDefaults(
  defineProps<{
    class?: HTMLAttributes["class"];
    disabled?: boolean;
  }>(),
  {
    disabled: false,
  },
);
</script>

<template>
  <tbody
    :class="
      cn(
        '[&_tr:last-child]:border-0',
        { 'pointer-events-none  opacity-50': disabled },
        props.class,
      )
    "
  >
    <slot />
  </tbody>
</template>
