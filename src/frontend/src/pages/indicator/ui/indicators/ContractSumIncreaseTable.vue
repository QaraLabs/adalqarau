<script setup lang="ts">
import { h, computed } from "vue";
import { useQuery, useMutation } from "@tanstack/vue-query";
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
import { ContractSumIncreaseLabel } from "@/entities/contract";
import { Link } from "@/shared/ui/link";
import { DataTable, DataTableColumnHeader } from "@/shared/ui/data-table";
import { formatPercent } from "@/shared/lib/formatters";
import { getLastUpdated } from "@/shared/lib/last-updated";
import { createContractURL } from "@/shared/lib/goszakup";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_CONTRACT_SUM_INCREASE";
const unloadIndicator: UnloadIndicator = "INDICATOR_CONTRACT_SUM_INCREASE";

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
  queryKey: ["private", "contract_sum_increases", queryParams],
  queryFn: () => api.getContractSumIncreases(queryParams.value),
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string | number;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateContractSumIncrease(event);
  },
  onSuccess: () => {
    refetch();
  },
});

type ContractSumIncrease = NonNullable<
  Awaited<ReturnType<typeof api.getContractSumIncreases>>
>["contractSumIncreases"][number];

const columns = computed<ColumnDef<ContractSumIncrease>[]>(() => [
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
        {
          to: createContractURL(String(row.original.firstId)),
          hover: true,
          multiline: true,
        },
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
        {
          to: createContractURL(String(row.original.lastId)),
          hover: true,
          multiline: true,
        },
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
    cell: ({ row }) => formatPercent(row.original.contractSumDiffPercent),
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
        reason: row.original.reason ?? undefined,
        assignedToName: row.original.assignedToName ?? undefined,
      }),
  },
  {
    id: "actions",
    size: 100,
    header: () => null,
    cell: ({ row }) =>
      h("div", { class: "flex items-center justify-end gap-2" }, [
        h(ContractSumIncreaseLabel, { id: String(row.original.firstId) }),
        h(IndicatorActionMenu, {
          currentStatus: row.original.status,
          onUpdate: (event: { status: IndicatorStatus; reason?: string }) =>
            updateStatus({ id: row.original.id, ...event }),
        }),
      ]),
  },
]);

const tableData = computed(() => data.value?.contractSumIncreases ?? []);
</script>

<template>
  <TableWrapper
    :is-pending
    :last-updated="getLastUpdated(data)"
    refresh-target="REFRESH_TARGET_CONTRACT_SUM_INCREASE"
  >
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
