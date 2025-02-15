<script setup lang="ts">
import { onBeforeUnmount } from "vue";
import { useQuery, keepPreviousData } from "@tanstack/vue-query";
import { CreateUnloadButton } from "@/features/create-unload";
import { Input } from "@/shared/ui/input";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { formatPercent } from "@/shared/lib/helpers";
import {
  useApi,
  type SortIndicator,
  type UnloadIndicator,
} from "@/shared/lib/use-api";
import { useTable } from "../../lib/use-table";
import TableWrapper from "../TableWrapper.vue";
import TablePagination from "../TablePagination.vue";
import TableHeadSort from "../TableHeadSort.vue";
import BinLabel from "../BinLabel.vue";

const props = defineProps<{
  sortIndicator: SortIndicator;
  unloadIndicator: UnloadIndicator;
}>();

const { page, search, queryParams, sort, clear } = useTable({
  indicator: props.sortIndicator,
  defaultSortField: "ID",
});

const { fetchPairs } = useApi();

const { data, isFetching, isPending } = useQuery({
  queryKey: ["private", "pairs", queryParams],
  queryFn: async () => fetchPairs(queryParams.value),
  placeholderData: keepPreviousData,
});

onBeforeUnmount(() => clear());
</script>

<template>
  <TableWrapper :is-pending>
    <template #search>
      <Input
        v-model.lazy="search"
        type="text"
        placeholder="Поиск по ID или БИН..."
      />
    </template>
    <template #unload>
      <CreateUnloadButton
        :indicator="unloadIndicator"
        :disabled="isFetching"
        :page
        :sort
        :search
        @reset="clear"
      />
    </template>
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead class="w-[100px]">
            <TableHeadSort v-model="sort" field="ID"> ID </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="CUSTOMER_PERCENTAGE">
              Заказчик (%)
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="SUPPLIER_PERCENTAGE">
              Исполнитель (%)
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="COUNT">
              Количество
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="CUSTOMER_BIN">
              БИН Заказчика
            </TableHeadSort>
          </TableHead>
          <TableHead class="flex justify-end">
            <TableHeadSort v-model="sort" field="SUPPLIER_BIN">
              БИН Исполнителя
            </TableHeadSort>
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody :disabled="isFetching">
        <template v-for="pair in data?.pairs" :key="pair.id">
          <TableRow>
            <TableCell>{{ pair.id }}</TableCell>
            <TableCell>
              {{ formatPercent(pair.customerPercentage) }}
            </TableCell>
            <TableCell>
              {{ formatPercent(pair.supplierPercentage) }}
            </TableCell>
            <TableCell>{{ pair.count }}</TableCell>
            <TableCell>
              <BinLabel :item="pair.customer" />
            </TableCell>
            <TableCell class="text-right">
              <BinLabel :item="pair.supplier" />
            </TableCell>
          </TableRow>
        </template>
      </TableBody>
    </Table>
    <template #pagination>
      <TablePagination :total="data?.page.totalPages" v-model="page" />
    </template>
  </TableWrapper>
</template>
