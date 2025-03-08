<script setup lang="ts">
import { onBeforeUnmount } from "vue";
import { useQuery, useMutation, keepPreviousData } from "@tanstack/vue-query";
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
  client,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";
import { useTable } from "../../lib/use-table";
import TableWrapper from "../TableWrapper.vue";
import TablePagination from "../TablePagination.vue";
import TableHeadSort from "../TableHeadSort.vue";
import BinLabel from "../BinLabel.vue";
import IndicatorActionMenu from "../IndicatorActionMenu.vue";

const props = defineProps<{
  sortIndicator: SortIndicator;
  unloadIndicator: UnloadIndicator;
}>();

const { page, search, queryParams, sort, clear } = useTable({
  indicator: props.sortIndicator,
  defaultSortField: "ID",
});

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "pairs", queryParams],
  queryFn: async () => {
    const { data, error } = await client.POST("/v1/customer_supplier_pairs", {
      body: queryParams.value,
    });

    if (error) {
      throw error;
    }

    return data;
  },
  placeholderData: keepPreviousData,
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    const { data, error } = await client.POST(
      "/v1/customer_supplier_pair/update",
      {
        body: event,
      },
    );

    if (error) {
      throw error;
    }

    return data;
  },
  onSuccess: () => {
    refetch();
  },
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
          <!-- <TableHead></TableHead> -->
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
            <!-- <TableCell>
              <IndicatorActionMenu
                @update="updateStatus({ id: pair.id, ...$event })"
              />
            </TableCell> -->
          </TableRow>
        </template>
      </TableBody>
    </Table>
    <template #pagination>
      <TablePagination :total="data?.page.totalPages" v-model="page" />
    </template>
  </TableWrapper>
</template>
