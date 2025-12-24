<script setup lang="ts">
import { h, computed, watch } from "vue";
import { useRouteQuery } from "@vueuse/router";
import { useQuery, useMutation, keepPreviousData } from "@tanstack/vue-query";
import type { ColumnDef } from "@tanstack/vue-table";
import {
  useTable,
  TableWrapper,
  TablePagination,
  YearPicker,
  DeviationTypePicker,
  StatusPicker,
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

const { page, search, searchVariant, year, status, queryParams, sort, clear } =
  useTable({
    indicator,
    defaultSortField: "DEVIATION_PERCENTAGE",
  });

const deviationType = useRouteQuery<number>("deviationType", 0, {
  transform: Number,
});

watch(deviationType, () => {
  page.value = 1;
});

const enrichedQueryParams = computed(() => ({
  ...queryParams.value,
  deviationType: deviationType.value || undefined,
}));

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "anomalous_prices", enrichedQueryParams],
  queryFn: () => api.getAnomalousPrices(enrichedQueryParams.value),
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
>["prices"][number];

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
        () => "Договор",
      ),
    cell: ({ row }) =>
      h(
        Link,
        { to: createContractURL(row.original.contractId), hover: true },
        () => row.original.contractId,
      ),
  },
  {
    accessorKey: "refEnstruCode",
    size: 140,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "REF_ENSTRU_CODE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Код ЕНС ТРУ",
      ),
    cell: ({ row }) => row.original.refEnstruCode,
  },
  {
    accessorKey: "refEnstruName",
    size: 200,
    header: () => "Наименование товара",
    cell: ({ row }) => row.original.refEnstruName || "-",
  },
  {
    accessorKey: "unit",
    size: 100,
    header: () => "Ед. изм.",
    cell: ({ row }) => row.original.unit || "-",
  },
  {
    accessorKey: "actualPrice",
    size: 140,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "ACTUAL_PRICE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Факт. цена",
      ),
    cell: ({ row }) => formatCurrency(row.original.actualPrice),
  },
  {
    accessorKey: "medianPrice",
    size: 140,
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
        () => "% Отклонения",
      ),
    cell: ({ row }) => {
      const deviation = row.original.deviationPercentage;
      const isHigher = row.original.actualPrice > row.original.medianPrice;
      return h(
        "span",
        {
          class: isHigher
            ? "text-red-600 font-medium"
            : "text-green-600 font-medium",
        },
        `${isHigher ? "+" : "-"}${formatPercent(deviation)}`,
      );
    },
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
    header: () => "БИН Исполнителя",
    cell: ({ row }) => h(BinLabel, { item: row.original.supplier }),
    meta: { headerClass: "text-right", cellClass: "text-right" },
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

const tableData = computed(() => data.value?.prices ?? []);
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
    <template #deviation-type>
      <DeviationTypePicker v-model="deviationType" />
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
