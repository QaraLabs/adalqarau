<script setup lang="ts">
import { ChevronDown, ChevronUp, ChevronsUpDown } from "lucide-vue-next";
import type { SortField } from "@/shared/api";
import { SORT_DELIMETER } from "../lib/use-table";

const props = defineProps<{
  field: SortField;
}>();

const sort = defineModel<string>({ default: "" });

const changeSort = () => {
  const [, currentOrder] = sort.value.split(SORT_DELIMETER);

  if (currentOrder === "ASC") {
    return (sort.value = "");
  }

  if (currentOrder === "DESC") {
    return (sort.value = `${props.field}${SORT_DELIMETER}ASC`);
  }

  sort.value = `${props.field}${SORT_DELIMETER}DESC`;
};
</script>

<template>
  <button class="flex w-full items-center gap-2" @click="changeSort">
    <slot></slot>
    <component
      :is="
        !sort
          ? ChevronsUpDown
          : sort.split(SORT_DELIMETER)[1] === 'ASC'
            ? ChevronUp
            : ChevronDown
      "
      class="h-4 w-4 shrink-0"
      :class="[
        sort && sort.split(SORT_DELIMETER)[0] !== props.field
          ? 'opacity-0'
          : 'opacity-50',
      ]"
    />
  </button>
</template>
