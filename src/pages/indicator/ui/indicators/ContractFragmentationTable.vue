<script setup lang="ts">
import { h, computed } from "vue";
import { useQuery, useMutation } from "@tanstack/vue-query";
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
import { DataTable, DataTableColumnHeader } from "@/shared/ui/data-table";
import { formatCurrency } from "@/shared/lib/formatters";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_CONTRACT_FRAGMENTATION";
const unloadIndicator: UnloadIndicator = "INDICATOR_CONTRACT_FRAGMENTATION";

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
  defaultSortField: "ID",
});

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "contract_fragmentation", queryParams],
  queryFn: () => api.getContractFragmentations(queryParams.value),
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateContractFragmentation(event);
  },
  onSuccess: () => {
    refetch();
  },
});

type ContractFragmentation = NonNullable<
  Awaited<ReturnType<typeof api.getContractFragmentations>>
>["contractFragmentations"][number];

const MONTH_NAMES = [
  "",
  "Янв",
  "Фев",
  "Мар",
  "Апр",
  "Май",
  "Июн",
  "Июл",
  "Авг",
  "Сен",
  "Окт",
  "Ноя",
  "Дек",
];

const formatMonthRange = (start: number, end: number) => {
  const startName = MONTH_NAMES[start] || start;
  const endName = MONTH_NAMES[end] || end;
  return `${startName} - ${endName}`;
};

const columns = computed<ColumnDef<ContractFragmentation>[]>(() => [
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
  },
  {
    accessorKey: "refEnstruCode",
    size: 120,
    header: () => "Код ЕНС-ТРУ",
    cell: ({ row }) =>
      h("span", { class: "block truncate" }, row.original.refEnstruCode || "—"),
  },
  {
    accessorKey: "faktTradeMethod",
    size: 180,
    header: () => "Способ закупки",
    cell: ({ row }) =>
      h(
        "span",
        { class: "block truncate" },
        row.original.faktTradeMethod || "—",
      ),
  },
  {
    id: "period",
    size: 100,
    header: () => "Период",
    cell: ({ row }) =>
      formatMonthRange(row.original.monthStart, row.original.monthEnd),
  },
  {
    accessorKey: "contractCount",
    size: 100,
    header: () => "Кол-во договоров",
    cell: ({ row }) => row.original.contractCount,
    meta: { headerClass: "text-right", cellClass: "text-right" },
  },
  {
    accessorKey: "totalSum",
    size: 140,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "TOTAL_SUM",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Общая сумма",
      ),
    cell: ({ row }) => formatCurrency(row.original.totalSum),
    meta: { headerClass: "text-right", cellClass: "text-right" },
  },
  {
    accessorKey: "avgMonthSum",
    size: 140,
    header: () => "Средняя/мес",
    cell: ({ row }) => formatCurrency(row.original.avgMonthSum),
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

const tableData = computed(
  () => data.value?.contractFragmentations ?? [],
);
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
