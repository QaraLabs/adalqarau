<script setup lang="ts">
import type { UnloadStatus } from "@/shared/api";
import { UNLOAD_STATUS_LABEL } from "@/shared/lib/bindings";
import { Badge } from "@/shared/ui/badge";

defineProps<{
  status: UnloadStatus;
}>();
</script>

<template>
  {{ UNLOAD_STATUS_LABEL[status] }}
</template>
