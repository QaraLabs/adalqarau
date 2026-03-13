<script setup lang="ts">
import { h, computed } from "vue";
import { useQuery, useMutation } from "@tanstack/vue-query";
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
  YearPicker,
} from "@/entities/indicator";
import { CreateUnloadButton } from "@/features/create-unload";
import { DataTable, DataTableColumnHeader } from "@/shared/ui/data-table";
import { formatPercent } from "@/shared/lib/formatters";
import { getLastUpdated } from "@/shared/lib/last-updated";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_PARTNERSHIP_INTENSITY";
const unloadIndicator: UnloadIndicator = "INDICATOR_PARTNERSHIP_INTENSITY";

const { page, search, searchVariant, status, queryParams, sort, year, clear } =
  useTable({
    indicator,
    defaultSortField: "ID",
  });

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "partnership_intensity", queryParams],
  queryFn: () => api.getPartnershipIntensities(queryParams.value),
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string | number;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updatePartnershipIntensity(event);
  },
  onSuccess: () => {
    refetch();
  },
});

type PartnershipIntensity = NonNullable<
  Awaited<ReturnType<typeof api.getPartnershipIntensities>>
>["pairs"][number];

const columns = computed<ColumnDef<PartnershipIntensity>[]>(() => [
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
    cell: ({ row }) => formatPercent(row.original.customerPercentage),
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
    cell: ({ row }) => formatPercent(row.original.supplierPercentage),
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
    cell: ({ row }) => row.original.count,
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
        reason: row.original.reason ?? undefined,
        assignedToName: row.original.assignedToName ?? undefined,
      }),
  },
  {
    id: "actions",
    size: 50,
    header: () => null,
    cell: ({ row }) =>
      h("div", { class: "flex justify-end" }, [
        h(IndicatorActionMenu, {
          currentStatus: row.original.status,
          onUpdate: (event: { status: IndicatorStatus; reason?: string }) =>
            updateStatus({ id: row.original.id, ...event }),
        }),
      ]),
  },
]);

const tableData = computed(() => data.value?.pairs ?? []);
</script>

<template>
  <TableWrapper
    :is-pending
    :last-updated="getLastUpdated(data)"
    refresh-target="REFRESH_TARGET_PARTNERSHIP_INTENSITY"
  >
    <template #search>
      <Search v-model="search" v-model:search-variant="searchVariant" />
    </template>
    <template #status>
      <StatusPicker v-model="status" />
    </template>
    <template #year>
      <YearPicker v-model="year" />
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
