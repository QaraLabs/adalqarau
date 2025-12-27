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
import { ContractDiffLabel } from "@/entities/contract";
import { Link } from "@/shared/ui/link";
import { DataTable, DataTableColumnHeader } from "@/shared/ui/data-table";
import { formatPercent } from "@/shared/lib/formatters";
import { createContractURL } from "@/shared/lib/goszakup";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_CONTRACT_DIFF";
const unloadIndicator: UnloadIndicator = "INDICATOR_CONTRACT_DIFF";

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
  queryKey: ["private", "contract_diffs", queryParams],
  queryFn: () => api.getContractDiffs(queryParams.value),
  placeholderData: keepPreviousData,
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateContractDiff(event);
  },
  onSuccess: () => {
    refetch();
  },
});

type ContractDiff = NonNullable<
  Awaited<ReturnType<typeof api.getContractDiffs>>
>["contractDiffs"][number];

const columns = computed<ColumnDef<ContractDiff>[]>(() => [
  {
    accessorKey: "id",
    size: 80,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "ID",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "ID",
      ),
    cell: ({ row }) => row.original.id,
  },
  {
    accessorKey: "firstId",
    size: 120,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "FIRST_ID",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Основ. договор",
      ),
    cell: ({ row }) =>
      h(
        Link,
        { to: createContractURL(row.original.firstId), hover: true },
        () => row.original.firstId,
      ),
  },
  {
    accessorKey: "lastId",
    size: 120,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "LAST_ID",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Доп. договор",
      ),
    cell: ({ row }) =>
      h(
        Link,
        { to: createContractURL(row.original.lastId), hover: true },
        () => row.original.lastId,
      ),
  },
  {
    accessorKey: "contractSumDiffPercent",
    size: 140,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "CONTRACT_SUM_DIFF_PERCENT",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Сумма договора (%)",
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "font-mono tabular-nums" },
        formatPercent(row.original.contractSumDiffPercent),
      ),
  },
  {
    accessorKey: "faktSumDiffPercent",
    size: 160,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "FAKT_SUM_DIFF_PERCENT",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Сумма увеличения (%)",
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "font-mono tabular-nums" },
        formatPercent(row.original.faktSumDiffPercent),
      ),
  },
  {
    accessorKey: "faktTradeMethod",
    size: 180,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "FAKT_TRADE_NAME",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Факт. способ закупки",
      ),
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
    size: 100,
    header: () => null,
    cell: ({ row }) =>
      h("div", { class: "flex items-center justify-end gap-2" }, [
        h(ContractDiffLabel, { id: row.original.firstId }),
        h(IndicatorActionMenu, {
          onUpdate: (event: { status: IndicatorStatus; reason?: string }) =>
            updateStatus({ id: row.original.id, ...event }),
        }),
      ]),
  },
]);

const tableData = computed(() => data.value?.contractDiffs ?? []);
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
