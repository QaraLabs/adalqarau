<script setup lang="ts">
import type { UnloadPriority } from "@/shared/api";
import { UNLOAD_PRIORITY_LABEL } from "@/shared/lib/bindings";
import { Badge } from "@/shared/ui/badge";

defineProps<{
  priority: UnloadPriority;
}>();

const PRIORITY_VARIANTS = {
  PRIORITY_UNSPECIFIED: "destructive",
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
