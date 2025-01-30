<script setup lang="ts">
import { Badge } from "@/shared/ui/badge";
import { UNLOAD_STATUS_LABEL } from "@/shared/bindings";
import type { UnloadStatus } from "@/shared/lib/use-api";

defineProps<{
  status: UnloadStatus;
}>();
</script>

<template>
  {{ UNLOAD_STATUS_LABEL[status] }}
</template>
