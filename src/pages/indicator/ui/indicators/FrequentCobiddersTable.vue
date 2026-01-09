<script setup lang="ts">
import { h, computed, watch } from "vue";
import { useQuery, useMutation } from "@tanstack/vue-query";
import { useRouteQuery } from "@vueuse/router";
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
  CobiddersPercentageModal,
  YearPicker,
} from "@/entities/indicator";
import { CreateUnloadButton } from "@/features/create-unload";
import { BinFilterModal } from "@/features/bin-filter";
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

const {
  page,
  search,
  searchVariant,
  status,
  queryParams: baseQueryParams,
  sort,
  year,
  clear: baseClear,
} = useTable({
  indicator,
  defaultSortField: "JOINT_TENDER_COUNT",
  defaultSortOrder: "SORT_ORDER_DESC",
  defaultSearchVariant: "supplier",
});

// BIN filter (comma-separated BINs in URL)
const filterBinsQuery = useRouteQuery<string>("bins", "");

// Convert URL string to array for the modal
const selectedBins = computed({
  get: () =>
    filterBinsQuery.value
      .split(",")
      .map((b) => b.trim())
      .filter((b) => b.length > 0),
  set: (bins: string[]) => {
    filterBinsQuery.value = bins.join(",");
  },
});

watch(filterBinsQuery, () => {
  page.value = 1;
});

// Extended query params with filter_bins
const queryParams = computed(() => ({
  ...baseQueryParams.value,
  filterBins: selectedBins.value.length > 0 ? selectedBins.value : undefined,
}));

const clear = () => {
  baseClear();
  filterBinsQuery.value = "";
};

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "frequent_cobidders", queryParams],
  queryFn: () => api.getFrequentCobidders(queryParams.value),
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
  // Dynamic column for participant 3 (when 3+ BINs selected)
  ...(selectedBins.value.length >= 3
    ? [
        {
          id: "participant3",
          size: 200,
          header: () => "БИН Участника 3",
          cell: ({ row }: { row: { original: FrequentCobidder } }) =>
            row.original.participant3
              ? h(BinLabel, { item: row.original.participant3 })
              : "-",
        },
      ]
    : []),
  // Dynamic column for participant 4 (when 4 BINs selected)
  ...(selectedBins.value.length >= 4
    ? [
        {
          id: "participant4",
          size: 200,
          header: () => "БИН Участника 4",
          cell: ({ row }: { row: { original: FrequentCobidder } }) =>
            row.original.participant4
              ? h(BinLabel, { item: row.original.participant4 })
              : "-",
        },
      ]
    : []),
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
    cell: ({ row }) => row.original.jointTenderCount,
  },
  // Percentage columns only shown when less than 3 BINs selected
  ...(selectedBins.value.length < 3
    ? [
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
          cell: ({ row }: { row: { original: FrequentCobidder } }) =>
            formatPercent(row.original.participant1Percentage),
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
          cell: ({ row }: { row: { original: FrequentCobidder } }) =>
            formatPercent(row.original.participant2Percentage),
        },
      ]
    : []),
  // Percentage modal button shown when 3+ BINs selected
  ...(selectedBins.value.length >= 3
    ? [
        {
          id: "percentageModal",
          size: 60,
          header: () => "%",
          cell: ({ row }: { row: { original: FrequentCobidder } }) =>
            h(CobiddersPercentageModal, {
              jointTenderCount: row.original.jointTenderCount,
              participant1: {
                bin: row.original.participant1.bin,
                name: row.original.participant1.name,
              },
              participant2: {
                bin: row.original.participant2.bin,
                name: row.original.participant2.name,
              },
              participant1Percentage: row.original.participant1Percentage,
              participant2Percentage: row.original.participant2Percentage,
              participant3: row.original.participant3
                ? {
                    bin: row.original.participant3.bin,
                    name: row.original.participant3.name,
                  }
                : undefined,
              participant4: row.original.participant4
                ? {
                    bin: row.original.participant4.bin,
                    name: row.original.participant4.name,
                  }
                : undefined,
              participant3Percentage: row.original.participant3Percentage,
              participant4Percentage: row.original.participant4Percentage,
            }),
        },
      ]
    : []),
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
          currentStatus: row.original.status,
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
      <div class="flex items-center gap-2">
        <Search v-model="search" v-model:search-variant="searchVariant" />
        <BinFilterModal v-model="selectedBins" :max-bins="4" />
      </div>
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
