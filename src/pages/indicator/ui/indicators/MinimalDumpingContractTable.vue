<script setup lang="ts">
import { h, computed } from "vue";
import { useQuery, useMutation, keepPreviousData } from "@tanstack/vue-query";
import type { ColumnDef } from "@tanstack/vue-table";
import {
  useTable,
  TableWrapper,
  TablePagination,
  YearPicker,
  MethodPicker,
  StatusPicker,
  StatusBadge,
  BinLabel,
  Search,
  IndicatorActionMenu,
} from "@/entities/indicator";
import { CreateUnloadButton } from "@/features/create-unload";
import { Link } from "@/shared/ui/link";
import { DataTable, DataTableColumnHeader } from "@/shared/ui/data-table";
import { formatCurrency, formatPercent } from "@/shared/lib/formatters";
import { createContractURL } from "@/shared/lib/goszakup";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT";
const unloadIndicator: UnloadIndicator = "INDICATOR_MINIMAL_DUMPING_CONTRACT";

const {
  page,
  search,
  searchVariant,
  year,
  method,
  status,
  queryParams,
  sort,
  clear,
} = useTable({
  indicator,
  defaultSortField: "ID",
});

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "minimal_dumping_contracts", queryParams],
  queryFn: () => api.getMinimalDumpingContracts(queryParams.value),
  placeholderData: keepPreviousData,
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateMinimalDumpingContract(event);
  },
  onSuccess: () => {
    refetch();
  },
});

type MinimalDumpingContract = NonNullable<
  Awaited<ReturnType<typeof api.getMinimalDumpingContracts>>
>["contracts"][number];

const columns = computed<ColumnDef<MinimalDumpingContract>[]>(() => [
  {
    accessorKey: "id",
    size: 120,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "ID",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Основной договор",
      ),
    cell: ({ row }) =>
      h(
        Link,
        { to: createContractURL(row.original.id), hover: true },
        () => row.original.id,
      ),
  },
  {
    accessorKey: "dumpingPercentage",
    size: 140,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "DUMPING_PERCENTAGE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Процент Демпинга",
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "font-mono tabular-nums" },
        formatPercent(row.original.dumpingPercentage),
      ),
  },
  {
    accessorKey: "totalPlannedSum",
    size: 180,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "TOTAL_PLANNED_SUM",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Общая плановая сумма",
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "font-mono tabular-nums" },
        formatCurrency(row.original.totalPlannedSum),
      ),
  },
  {
    accessorKey: "totalContractSum",
    size: 180,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "TOTAL_CONTRACT_SUM",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Общая сумма договора",
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "font-mono tabular-nums" },
        formatCurrency(row.original.totalContractSum),
      ),
  },
  {
    accessorKey: "faktTradeMethod",
    size: 180,
    header: () => "Факт способ закупки",
    cell: ({ row }) => row.original.faktTradeMethod || "-",
  },
  {
    id: "customer",
    size: 140,
    header: () => "БИН Заказчика",
    cell: ({ row }) => h(BinLabel, { item: row.original.customer }),
  },
  {
    id: "supplier",
    size: 140,
    header: () =>
      h("span", { class: "flex w-full justify-end" }, "БИН Исполнителя"),
    cell: ({ row }) => h(BinLabel, { item: row.original.supplier }),
    meta: { headerClass: "text-right", cellClass: "text-right" },
  },
  {
    id: "status",
    size: 180,
    header: () => "Статус",
    cell: ({ row }) =>
      h(StatusBadge, {
        status: row.original.status,
        reason: row.original.reason,
        assignedToName: row.original.assignedToName,
      }),
  },
  {
    id: "actions",
    size: 50,
    header: () => null,
    cell: ({ row }) =>
      h(IndicatorActionMenu, {
        onUpdate: (event: { status: IndicatorStatus; reason?: string }) =>
          updateStatus({ id: row.original.id, ...event }),
      }),
  },
]);

const tableData = computed(() => data.value?.contracts ?? []);
</script>

<template>
  <TableWrapper :is-pending>
    <template #search>
      <Search v-model="search" v-model:search-variant="searchVariant" />
    </template>
    <template #year>
      <YearPicker v-model="year" />
    </template>
    <template #method>
      <MethodPicker v-model="method" />
    </template>
    <template #status>
      <StatusPicker v-model="status" />
    </template>
    <template #unload>
      <CreateUnloadButton
        :indicator="unloadIndicator"
        :disabled="isFetching"
        :page
        :sort
        :search
        :search-variant
        :year
        @reset="clear"
      />
    </template>
    <DataTable :columns :data="tableData" :disabled="isFetching" />
    <template #pagination>
      <TablePagination v-model="page" :total="data?.page.totalPages" />
    </template>
  </TableWrapper>
</template>
