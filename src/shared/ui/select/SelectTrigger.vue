<script setup lang="ts">
import { SelectIcon, SelectTrigger, type SelectTriggerProps } from "reka-ui";
import { ChevronDown } from "lucide-vue-next";
import { cn } from "@/shared/ui/utils";

const props = withDefaults(
  defineProps<SelectTriggerProps & { class?: string; invalid?: boolean }>(),
  {
    class: "",
    invalid: false,
  },
);
</script>

<template>
  <SelectTrigger
    v-bind="props"
    :class="[
      cn(
        'border-input bg-background ring-offset-background placeholder:text-muted-foreground focus:ring-ring flex h-10 w-full items-center justify-between rounded-md border px-3 py-2 text-sm focus:ring-2 focus:ring-offset-2 focus:outline-none disabled:cursor-not-allowed disabled:opacity-50',
        props.class,
      ),
      props.invalid
        ? '!ring-destructive placeholder:!text-destructive ring-2'
        : '',
    ]"
  >
    <slot />
    <SelectIcon as-child>
      <ChevronDown class="h-4 w-4 opacity-50" />
    </SelectIcon>
  </SelectTrigger>
</template>
