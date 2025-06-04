<script setup lang="ts">
import { SelectLabel, type SelectLabelProps } from "reka-ui";
import { cn } from "@/shared/ui/utils";

const props = defineProps<SelectLabelProps & { class?: string }>();
</script>

<template>
  <SelectLabel
    :class="cn('py-1.5 pr-2 pl-8 text-sm font-semibold', props.class)"
  >
    <slot />
  </SelectLabel>
</template>
