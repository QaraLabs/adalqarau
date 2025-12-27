<script setup lang="ts">
import { h, computed } from "vue";
import { useQuery, useMutation, keepPreviousData } from "@tanstack/vue-query";
import type { ColumnDef } from "@tanstack/vue-table";
import {
  useTable,
  TableWrapper,
  TablePagination,
  StatusPicker,
  StatusBadge,
  BinLabel,
  Search,
  IndicatorActionMenu,
} from "@/entities/indicator";
import { CreateUnloadButton } from "@/features/create-unload";
import { DataTable, DataTableColumnHeader } from "@/shared/ui/data-table";
import { formatPercent } from "@/shared/lib/formatters";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR";
const unloadIndicator: UnloadIndicator = "INDICATOR_CUSTOMER_SUPPLIER_PAIR";

const { page, search, searchVariant, status, queryParams, sort, clear } =
  useTable({
    indicator,
    defaultSortField: "ID",
  });

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "customer_supplier_pairs", queryParams],
  queryFn: () => api.getCustomerSupplierPairs(queryParams.value),
  placeholderData: keepPreviousData,
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateCustomerSupplierPair(event);
  },
  onSuccess: () => {
    refetch();
  },
});

type CustomerSupplierPair = NonNullable<
  Awaited<ReturnType<typeof api.getCustomerSupplierPairs>>
>["pairs"][number];

const columns = computed<ColumnDef<CustomerSupplierPair>[]>(() => [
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
    accessorKey: "customerPercentage",
    size: 120,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "CUSTOMER_PERCENTAGE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Заказчик (%)",
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "font-mono tabular-nums" },
        formatPercent(row.original.customerPercentage),
      ),
  },
  {
    accessorKey: "supplierPercentage",
    size: 130,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "SUPPLIER_PERCENTAGE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Исполнитель (%)",
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "font-mono tabular-nums" },
        formatPercent(row.original.supplierPercentage),
      ),
  },
  {
    accessorKey: "count",
    size: 100,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "COUNT",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Количество",
      ),
    cell: ({ row }) =>
      h("span", { class: "tabular-nums" }, row.original.count),
  },
  {
    id: "customer",
    size: 200,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "CUSTOMER_BIN",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "БИН Заказчика",
      ),
    cell: ({ row }) => h(BinLabel, { item: row.original.customer }),
  },
  {
    id: "supplier",
    size: 200,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "SUPPLIER_BIN",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "БИН Исполнителя",
      ),
    cell: ({ row }) => h(BinLabel, { item: row.original.supplier }),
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
      h("div", { class: "flex justify-end" }, [
        h(IndicatorActionMenu, {
          onUpdate: (event: { status: IndicatorStatus; reason?: string }) =>
            updateStatus({ id: row.original.id, ...event }),
        }),
      ]),
  },
]);

const tableData = computed(() => data.value?.pairs ?? []);
</script>

<template>
  <TableWrapper :is-pending>
    <template #search>
      <Search v-model="search" v-model:search-variant="searchVariant" />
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
        @reset="clear"
      />
    </template>
    <DataTable :columns :data="tableData" :disabled="isFetching" />
    <template #pagination>
      <TablePagination v-model="page" :total="data?.page.totalPages" />
    </template>
  </TableWrapper>
</template>
