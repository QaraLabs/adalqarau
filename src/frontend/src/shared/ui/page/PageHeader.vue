<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { cn } from "@/shared/ui/utils";

const props = defineProps<{
  class?: HTMLAttributes["class"];
}>();
</script>

<template>
  <div
    data-slot="page-header"
    :class="
      cn(
        'flex min-h-10 items-start justify-between sm:items-center',
        props.class,
      )
    "
  >
    <slot />
  </div>
</template>
