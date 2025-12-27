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

const indicator: SortIndicator = "SORT_INDICATOR_FREQUENT_COBIDDERS";
const unloadIndicator: UnloadIndicator = "INDICATOR_FREQUENT_COBIDDERS";

const { page, search, searchVariant, status, queryParams, sort, clear } =
  useTable({
    indicator,
    defaultSortField: "JOINT_TENDER_COUNT",
    defaultSortOrder: "SORT_ORDER_DESC",
    defaultSearchVariant: "supplier",
  });

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "frequent_cobidders", queryParams],
  queryFn: () => api.getFrequentCobidders(queryParams.value),
  placeholderData: keepPreviousData,
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateFrequentCobidder(event);
  },
  onSuccess: () => {
    refetch();
  },
});

type FrequentCobidder = NonNullable<
  Awaited<ReturnType<typeof api.getFrequentCobidders>>
>["cobidders"][number];

const columns = computed<ColumnDef<FrequentCobidder>[]>(() => [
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
    id: "participant1",
    size: 200,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "PARTICIPANT_BIN_1",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "БИН Участника 1",
      ),
    cell: ({ row }) => h(BinLabel, { item: row.original.participant1 }),
  },
  {
    id: "participant2",
    size: 200,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "PARTICIPANT_BIN_2",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "БИН Участника 2",
      ),
    cell: ({ row }) => h(BinLabel, { item: row.original.participant2 }),
  },
  {
    accessorKey: "jointTenderCount",
    size: 120,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "JOINT_TENDER_COUNT",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Совместных",
      ),
    cell: ({ row }) =>
      h("span", { class: "tabular-nums" }, row.original.jointTenderCount),
  },
  {
    accessorKey: "participant1Percentage",
    size: 130,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "PARTICIPANT_1_PERCENTAGE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Участник 1 (%)",
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "font-mono tabular-nums" },
        formatPercent(row.original.participant1Percentage),
      ),
  },
  {
    accessorKey: "participant2Percentage",
    size: 130,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "PARTICIPANT_2_PERCENTAGE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Участник 2 (%)",
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "font-mono tabular-nums" },
        formatPercent(row.original.participant2Percentage),
      ),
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
    meta: { cellClass: "w-[50px]" },
  },
]);

const tableData = computed(() => data.value?.cobidders ?? []);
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
