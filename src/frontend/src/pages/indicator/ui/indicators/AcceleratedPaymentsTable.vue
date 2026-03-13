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
import { formatDate, formatCurrency } from "@/shared/lib/formatters";
import { getLastUpdated } from "@/shared/lib/last-updated";
import { createContractURL } from "@/shared/lib/goszakup";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_ACCELERATED_PAYMENTS";
const unloadIndicator: UnloadIndicator = "INDICATOR_ACCELERATED_PAYMENTS";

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
  queryKey: ["private", "accelerated_payments", queryParams],
  queryFn: () => api.getAcceleratedPayments(queryParams.value),
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string | number;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateAcceleratedPayment(event);
  },
  onSuccess: () => {
    refetch();
  },
});

type AcceleratedPayment = NonNullable<
  Awaited<ReturnType<typeof api.getAcceleratedPayments>>
>["payments"][number];

const columns = computed<ColumnDef<AcceleratedPayment>[]>(() => [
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
    accessorKey: "contractNumberSys",
    size: 200,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "CONTRACT_NUMBER_SYS",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Номер договора",
      ),
    cell: ({ row }) =>
      h(
        Link,
        {
          to: createContractURL(String(row.original.id)),
          hover: true,
          multiline: true,
        },
        () => row.original.contractNumberSys,
      ),
  },
  {
    accessorKey: "crdate",
    size: 110,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "CRDATE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Дата создания",
      ),
    cell: ({ row }) => formatDate(row.original.crdate, "shortDate"),
  },
  {
    accessorKey: "payDate",
    size: 110,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "PAY_DATE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Дата оплаты",
      ),
    cell: ({ row }) => formatDate(row.original.payDate, "shortDate"),
  },
  {
    accessorKey: "paySum",
    size: 130,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "PAY_SUM",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Сумма оплаты",
      ),
    cell: ({ row }) => formatCurrency(row.original.paySum),
  },
  {
    accessorKey: "faktTradeMethod",
    size: 160,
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
    size: 160,
    header: () => "БИН Заказчика",
    cell: ({ row }) => h(BinLabel, { item: row.original.customer }),
  },
  {
    id: "supplier",
    size: 160,
    header: () => "БИН Исполнителя",
    cell: ({ row }) => h(BinLabel, { item: row.original.supplier }),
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

const tableData = computed(() => data.value?.payments ?? []);
</script>

<template>
  <TableWrapper
    :is-pending
    :last-updated="getLastUpdated(data)"
    refresh-target="REFRESH_TARGET_ACCELERATED_PAYMENTS"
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
