<script setup lang="ts">
import { SelectSeparator, type SelectSeparatorProps } from "reka-ui";
import { cn } from "@/shared/ui/utils";

const props = defineProps<SelectSeparatorProps & { class?: string }>();
</script>

<template>
  <SelectSeparator :class="cn('bg-muted -mx-1 my-1 h-px', props.class)" />
</template>
