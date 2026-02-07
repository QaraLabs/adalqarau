<script setup lang="ts">
import { computed } from "vue";
import { ChevronDown, ChevronUp, ChevronsUpDown } from "lucide-vue-next";
import type { SortField } from "@/shared/api";
import { cn } from "@/shared/ui/utils";

const props = defineProps<{
  field: SortField;
  class?: string;
}>();

const sort = defineModel<string>({ default: "" });

const SORT_DELIMETER = "::";

const currentField = computed(() => sort.value.split(SORT_DELIMETER)[0]);
const currentOrder = computed(() => sort.value.split(SORT_DELIMETER)[1]);

const isActive = computed(() => currentField.value === props.field);

const toggleSort = () => {
  if (!isActive.value) {
    sort.value = `${props.field}${SORT_DELIMETER}DESC`;
    return;
  }

  if (currentOrder.value === "DESC") {
    sort.value = `${props.field}${SORT_DELIMETER}ASC`;
    return;
  }

  sort.value = "";
};

const icon = computed(() => {
  if (!isActive.value) return ChevronsUpDown;
  return currentOrder.value === "ASC" ? ChevronUp : ChevronDown;
});
</script>

<template>
  <button
    :class="cn('flex w-full items-center gap-1.5', props.class)"
    @click="toggleSort"
  >
    <slot />
    <component
      :is="icon"
      class="h-4 w-4 shrink-0"
      :class="isActive ? 'opacity-70' : 'opacity-40'"
    />
  </button>
</template>
