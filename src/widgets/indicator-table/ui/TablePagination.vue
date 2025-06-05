<script setup lang="ts">
import { Button } from "@/shared/ui/button";
import {
  Pagination,
  PaginationEllipsis,
  PaginationFirst,
  PaginationLast,
  PaginationList,
  PaginationListItem,
  PaginationNext,
  PaginationPrev,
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
    <PaginationList
      v-slot="{ items }"
      class="flex items-center justify-center gap-1"
    >
      <PaginationFirst />
      <PaginationPrev />

      <template v-for="(item, index) in items">
        <PaginationListItem
          v-if="item.type === 'page'"
          :key="index"
          :value="item.value"
          as-child
        >
          <Button
            class="h-9 w-9 p-0"
            :variant="item.value === currentPage ? 'default' : 'outline'"
          >
            {{ item.value }}
          </Button>
        </PaginationListItem>
        <PaginationEllipsis v-else :key="item.type" :index="index" />
      </template>

      <PaginationNext />
      <PaginationLast />
    </PaginationList>
  </Pagination>
</template>
