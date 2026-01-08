<script setup lang="ts">
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
  PaginationFirst,
  PaginationLast,
} from "@/shared/ui/pagination";

withDefaults(
  defineProps<{
    total?: number;
    siblingCount?: number;
  }>(),
  {
    total: 1,
    siblingCount: 1,
  },
);

const page = defineModel<number>({ default: 1 });
</script>

<template>
  <Pagination
    v-slot="{ page: currentPage }"
    v-model:page="page"
    :total="total"
    :sibling-count="siblingCount"
    :items-per-page="3"
    show-edges
  >
    <PaginationContent v-slot="{ items }">
      <PaginationFirst />
      <PaginationPrevious />

      <template v-for="(item, index) in items" :key="`${item.type}-${index}`">
        <PaginationItem
          v-if="item.type === 'page'"
          :value="item.value"
          :is-active="item.value === currentPage"
        >
          {{ item.value }}
        </PaginationItem>
      </template>

      <PaginationEllipsis :index="4" />

      <PaginationNext />
      <PaginationLast />
    </PaginationContent>
  </Pagination>
</template>
