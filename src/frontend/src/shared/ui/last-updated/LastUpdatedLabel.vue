<script setup lang="ts">
import { computed } from "vue";
import { formatDate } from "@/shared/lib/formatters";

const props = defineProps<{
  value?: string | number | Date | null;
}>();

const label = computed(() => {
  if (!props.value) return "";
  return formatDate(props.value, "dateTimeSeconds");
});
</script>

<template>
  <div
    v-if="label"
    class="text-xs whitespace-nowrap text-muted-foreground tabular-nums"
  >
    Обновлено: {{ label }}
  </div>
</template>
