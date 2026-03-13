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
import { Link } from "@/shared/ui/link";
import { DataTable, DataTableColumnHeader } from "@/shared/ui/data-table";
import { formatCurrency, formatPercent } from "@/shared/lib/formatters";
import { getLastUpdated } from "@/shared/lib/last-updated";
import { createContractURL } from "@/shared/lib/goszakup";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_MINIMAL_DUMPING";
const unloadIndicator: UnloadIndicator = "INDICATOR_MINIMAL_DUMPING";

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
  queryKey: ["private", "minimal_dumping", queryParams],
  queryFn: () => api.getMinimalDumpingContracts(queryParams.value),
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string | number;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateMinimalDumping(event);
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
        {
          to: createContractURL(String(row.original.id)),
          hover: true,
          multiline: true,
        },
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
    cell: ({ row }) => formatPercent(row.original.dumpingPercentage),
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
    cell: ({ row }) => formatCurrency(row.original.totalPlannedSum),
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
    cell: ({ row }) => formatCurrency(row.original.totalContractSum),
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
        reason: row.original.reason ?? undefined,
        assignedToName: row.original.assignedToName ?? undefined,
      }),
  },
  {
    id: "actions",
    size: 50,
    header: () => null,
    cell: ({ row }) =>
      h(IndicatorActionMenu, {
        currentStatus: row.original.status,
        onUpdate: (event: { status: IndicatorStatus; reason?: string }) =>
          updateStatus({ id: row.original.id, ...event }),
      }),
  },
]);

const tableData = computed(() => data.value?.contracts ?? []);
</script>

<template>
  <TableWrapper
    :is-pending
    :last-updated="getLastUpdated(data)"
    refresh-target="REFRESH_TARGET_MINIMAL_DUMPING"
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
