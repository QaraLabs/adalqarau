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
  YearPicker,
} from "@/entities/indicator";
import { CreateUnloadButton } from "@/features/create-unload";
import { DataTable, DataTableColumnHeader } from "@/shared/ui/data-table";
import { Button } from "@/shared/ui/button";
import { formatPercent } from "@/shared/lib/formatters";
import { Plus, Minus } from "lucide-vue-next";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
  type SortField,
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

// Participant count (2, 3, or 4) - controls which table to query
const participantCountQuery = useRouteQuery<string>("count", "2");
const participantCount = computed({
  get: () => {
    const val = parseInt(participantCountQuery.value, 10);
    if (val >= 2 && val <= 4) return val as 2 | 3 | 4;
    return 2;
  },
  set: (val: 2 | 3 | 4) => {
    participantCountQuery.value = val.toString();
  },
});

// Reset page when participant count changes
watch(participantCountQuery, () => {
  page.value = 1;
});

// Functions to adjust participant count
const increaseParticipants = () => {
  if (participantCount.value < 4) {
    participantCount.value = (participantCount.value + 1) as 3 | 4;
  }
};

const decreaseParticipants = () => {
  if (participantCount.value > 2) {
    participantCount.value = (participantCount.value - 1) as 2 | 3;
  }
};

// Extended query params with participant_count
const queryParams = computed(() => ({
  ...baseQueryParams.value,
  participantCount: participantCount.value,
}));

const clear = () => {
  baseClear();
  participantCountQuery.value = "2";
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
    return api.updateFrequentCobidder({
      ...event,
      participantCount: participantCount.value,
    });
  },
  onSuccess: () => {
    refetch();
  },
});

type FrequentCobidder = NonNullable<
  Awaited<ReturnType<typeof api.getFrequentCobidders>>
>["cobidders"][number];

// Create participant column header with +/- buttons
const createParticipantHeader = (
  participantNum: number,
  field: SortField,
  label: string,
) => {
  const isLast = participantNum === participantCount.value;
  const canAdd = participantCount.value < 4 && isLast;
  const canRemove = participantCount.value > 2 && isLast;

  return () =>
    h("div", { class: "flex items-center gap-1" }, [
      h(
        DataTableColumnHeader,
        {
          field,
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => label,
      ),
      ...(canRemove
        ? [
            h(
              Button,
              {
                variant: "ghost",
                size: "icon",
                class: "h-6 w-6 ml-1",
                onClick: (e: Event) => {
                  e.stopPropagation();
                  decreaseParticipants();
                },
              },
              () => h(Minus, { class: "h-4 w-4" }),
            ),
          ]
        : []),
      ...(canAdd
        ? [
            h(
              Button,
              {
                variant: "ghost",
                size: "icon",
                class: "h-6 w-6",
                onClick: (e: Event) => {
                  e.stopPropagation();
                  increaseParticipants();
                },
              },
              () => h(Plus, { class: "h-4 w-4" }),
            ),
          ]
        : []),
    ]);
};

const columns = computed<ColumnDef<FrequentCobidder>[]>(() => {
  const cols: ColumnDef<FrequentCobidder>[] = [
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
      header: createParticipantHeader(
        1,
        "PARTICIPANT_BIN_1",
        "БИН Участника 1",
      ),
      cell: ({ row }) => h(BinLabel, { item: row.original.participant1 }),
    },
    {
      id: "participant2",
      size: 200,
      header: createParticipantHeader(
        2,
        "PARTICIPANT_BIN_2",
        "БИН Участника 2",
      ),
      cell: ({ row }) => h(BinLabel, { item: row.original.participant2 }),
    },
  ];

  // Add participant 3 column if count >= 3
  if (participantCount.value >= 3) {
    cols.push({
      id: "participant3",
      size: 200,
      header: createParticipantHeader(
        3,
        "PARTICIPANT_BIN_3",
        "БИН Участника 3",
      ),
      cell: ({ row }) =>
        row.original.participant3
          ? h(BinLabel, { item: row.original.participant3 })
          : "-",
    });
  }

  // Add participant 4 column if count >= 4
  if (participantCount.value >= 4) {
    cols.push({
      id: "participant4",
      size: 200,
      header: createParticipantHeader(
        4,
        "PARTICIPANT_BIN_4",
        "БИН Участника 4",
      ),
      cell: ({ row }) =>
        row.original.participant4
          ? h(BinLabel, { item: row.original.participant4 })
          : "-",
    });
  }

  // Joint tender count
  cols.push({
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
  });

  // Percentage columns for each participant
  cols.push({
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
    cell: ({ row }) => formatPercent(row.original.participant1Percentage),
  });

  cols.push({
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
    cell: ({ row }) => formatPercent(row.original.participant2Percentage),
  });

  if (participantCount.value >= 3) {
    cols.push({
      accessorKey: "participant3Percentage",
      size: 130,
      header: () =>
        h(
          DataTableColumnHeader,
          {
            field: "PARTICIPANT_3_PERCENTAGE",
            modelValue: sort.value,
            "onUpdate:modelValue": (v: string) => (sort.value = v),
          },
          () => "Участник 3 (%)",
        ),
      cell: ({ row }) =>
        row.original.participant3Percentage !== undefined
          ? formatPercent(row.original.participant3Percentage)
          : "-",
    });
  }

  if (participantCount.value >= 4) {
    cols.push({
      accessorKey: "participant4Percentage",
      size: 130,
      header: () =>
        h(
          DataTableColumnHeader,
          {
            field: "PARTICIPANT_4_PERCENTAGE",
            modelValue: sort.value,
            "onUpdate:modelValue": (v: string) => (sort.value = v),
          },
          () => "Участник 4 (%)",
        ),
      cell: ({ row }) =>
        row.original.participant4Percentage !== undefined
          ? formatPercent(row.original.participant4Percentage)
          : "-",
    });
  }

  // Status column
  cols.push({
    id: "status",
    size: 180,
    header: () => "Статус",
    cell: ({ row }) =>
      h(StatusBadge, {
        status: row.original.status,
        reason: row.original.reason,
        assignedToName: row.original.assignedToName,
      }),
  });

  // Actions column
  cols.push({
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
  });

  return cols;
});

const tableData = computed(() => data.value?.cobidders ?? []);
</script>

<template>
  <TableWrapper :is-pending>
    <template #search>
      <div class="flex items-center gap-2">
        <Search v-model="search" v-model:search-variant="searchVariant" />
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
