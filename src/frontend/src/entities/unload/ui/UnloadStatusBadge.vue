<script setup lang="ts">
import type { UnloadStatus } from "@/shared/api";
import { UNLOAD_STATUS_LABEL } from "@/shared/lib/bindings";

defineProps<{
  status: UnloadStatus;
}>();
</script>

<template>
  {{ UNLOAD_STATUS_LABEL[status] }}
</template>
