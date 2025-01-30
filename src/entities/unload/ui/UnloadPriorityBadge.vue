<script setup lang="ts">
import { Badge } from "@/shared/ui/badge";
import { UNLOAD_PRIORITY_LABEL } from "@/shared/bindings";
import type { UnloadPriority } from "@/shared/lib/use-api";

defineProps<{
  priority: UnloadPriority;
}>();

const PRIORITY_VARIANTS = {
  PRIORITY_UNKNOWN: "destructive",
  PRIORITY_LOW: "secondary",
  PRIORITY_MEDIUM: "secondary",
  PRIORITY_HIGH: "outline",
} as const;
</script>

<template>
  <Badge :variant="PRIORITY_VARIANTS[priority]">
    {{ UNLOAD_PRIORITY_LABEL[priority] }}
  </Badge>
</template>
