<script setup lang="ts">
import { useQuery, useMutation, keepPreviousData } from "@tanstack/vue-query";
import {
  useTable,
  TableWrapper,
  TablePagination,
  TableHeadSort,
  YearPicker,
  MethodPicker,
  BinLabel,
  Search,
  IndicatorActionMenu,
} from "@/widgets/indicator-table";
import { CreateUnloadButton } from "@/features/create-unload";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { formatPercent } from "@/shared/lib/formatters";
import {
  client,
  type Indicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const props = defineProps<{
  indicator: Indicator;
  unloadIndicator: UnloadIndicator;
}>();

const { page, search, searchVariant, queryParams, sort, clear } = useTable({
  indicator: props.indicator,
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
</script>

<template>
  <TableWrapper :is-pending>
    <template #search>
      <Search v-model="search" v-model:search-variant="searchVariant" />
    </template>
    <template #unload>
      <CreateUnloadButton
        :indicator="unloadIndicator"
        :disabled="isFetching"
        :page
        :sort
        :search
        :search-variant
        @reset="clear"
      />
    </template>
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead class="w-52">
            <TableHeadSort v-model="sort" field="ID"> ID </TableHeadSort>
          </TableHead>
          <TableHead class="w-52">
            <TableHeadSort v-model="sort" field="CUSTOMER_PERCENTAGE">
              Заказчик (%)
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-52">
            <TableHeadSort v-model="sort" field="SUPPLIER_PERCENTAGE">
              Исполнитель (%)
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-44">
            <TableHeadSort v-model="sort" field="COUNT">
              Количество
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-44">
            <TableHeadSort v-model="sort" field="CUSTOMER_BIN">
              БИН Заказчика
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-44">
            <TableHeadSort
              v-model="sort"
              field="SUPPLIER_BIN"
              class="justify-end"
            >
              БИН Исполнителя
            </TableHeadSort>
          </TableHead>
          <TableHead></TableHead>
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
            <TableCell class="flex justify-end">
              <IndicatorActionMenu
                @update="updateStatus({ id: pair.id, ...$event })"
              />
            </TableCell>
          </TableRow>
        </template>
      </TableBody>
    </Table>
    <template #pagination>
      <TablePagination v-model="page" :total="data?.page.totalPages" />
    </template>
  </TableWrapper>
</template>
