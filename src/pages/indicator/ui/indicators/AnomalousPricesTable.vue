<script setup lang="ts">
import { h, computed } from "vue";
import { useQuery, useMutation, keepPreviousData } from "@tanstack/vue-query";
import type { ColumnDef } from "@tanstack/vue-table";
import {
  useTable,
  TableWrapper,
  TablePagination,
  YearPicker,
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

const indicator: SortIndicator = "SORT_INDICATOR_ANOMALOUS_PRICES";
const unloadIndicator: UnloadIndicator = "INDICATOR_ANOMALOUS_PRICES";

const {
  page,
  search,
  searchVariant,
  year,
  status,
  queryParams,
  sort,
  clear,
} = useTable({
  indicator,
  defaultSortField: "DEVIATION_PERCENTAGE",
});

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "anomalous_prices", queryParams],
  queryFn: () => api.getAnomalousPrices(queryParams.value),
  placeholderData: keepPreviousData,
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateAnomalousPrice(event);
  },
  onSuccess: () => {
    refetch();
  },
});

type AnomalousPrice = NonNullable<
  Awaited<ReturnType<typeof api.getAnomalousPrices>>
>["anomalousPrices"][number];

const columns = computed<ColumnDef<AnomalousPrice>[]>(() => [
  {
    accessorKey: "contractId",
    size: 120,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "ID",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "ID Договора",
      ),
    cell: ({ row }) =>
      h(
        Link,
        {
          to: createContractURL(row.original.contractId),
          hover: true,
          multiline: true,
        },
        () => row.original.contractId,
      ),
  },
  {
    accessorKey: "deviationPercentage",
    size: 140,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "DEVIATION_PERCENTAGE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Отклонение",
      ),
    cell: ({ row }) => {
      const deviation = row.original.deviationPercentage;
      const isOverpriced = row.original.actualPrice >= row.original.medianPrice;
      const sign = isOverpriced ? "+" : "-";
      return h(
        "span",
        { class: isOverpriced ? "text-red-600" : "text-blue-600" },
        `${sign}${formatPercent(Math.abs(deviation))}`,
      );
    },
  },
  {
    accessorKey: "actualPrice",
    size: 160,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "ACTUAL_PRICE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Цена в договоре",
      ),
    cell: ({ row }) => formatCurrency(row.original.actualPrice),
  },
  {
    accessorKey: "medianPrice",
    size: 160,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "MEDIAN_PRICE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Медианная цена",
      ),
    cell: ({ row }) => formatCurrency(row.original.medianPrice),
  },
  {
    accessorKey: "refEnstruCode",
    size: 200,
    header: () => "Код ТРУ",
    cell: ({ row }) =>
      h(
        "span",
        {
          class: "block truncate",
          title: row.original.refEnstruCode || "-",
        },
        row.original.refEnstruCode || "-",
      ),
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
        currentStatus: row.original.status,
        onUpdate: (event: { status: IndicatorStatus; reason?: string }) =>
          updateStatus({ id: row.original.id, ...event }),
      }),
  },
]);

const tableData = computed(() => data.value?.anomalousPrices ?? []);
</script>

<template>
  <TableWrapper :is-pending>
    <template #search>
      <Search v-model="search" v-model:search-variant="searchVariant" />
    </template>
    <template #year>
      <YearPicker v-model="year" />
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
