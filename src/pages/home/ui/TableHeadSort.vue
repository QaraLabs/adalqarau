<script setup lang="ts">
import { ChevronDown, ChevronUp, ChevronsUpDown } from "lucide-vue-next";
import { SORT_DELIMETER } from "../lib/use-table";

const props = defineProps<{
  field: string;
}>();

const sort = defineModel<string>({ default: "" });

const changeSort = () => {
  const [, currentOrder] = sort.value.split(SORT_DELIMETER);

  if (currentOrder === "ASCENDING") {
    return (sort.value = "");
  }

  if (currentOrder === "DESCENDING") {
    return (sort.value = `${props.field}${SORT_DELIMETER}ASCENDING`);
  }

  sort.value = `${props.field}${SORT_DELIMETER}DESCENDING`;
};
</script>

<template>
  <button class="flex items-center gap-2" @click="changeSort">
    <slot></slot>
    <component
      class="h-4 w-4 shrink-0"
      :class="[
        sort && sort.split(SORT_DELIMETER)[0] !== props.field
          ? 'opacity-0'
          : 'opacity-50',
      ]"
      :is="
        !sort
          ? ChevronsUpDown
          : sort.split(SORT_DELIMETER)[1] === 'ASCENDING'
            ? ChevronUp
            : ChevronDown
      "
    />
  </button>
</template>
