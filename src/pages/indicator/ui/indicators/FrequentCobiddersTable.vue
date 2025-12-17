<script setup lang="ts">
import { useQuery, useMutation, keepPreviousData } from "@tanstack/vue-query";
import {
  useTable,
  TableWrapper,
  TablePagination,
  TableHeadSort,
  BinLabel,
  Search,
  IndicatorActionMenu,
} from "@/entities/indicator";
import { CreateUnloadButton } from "@/features/create-unload";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { formatPercent } from "@/shared/lib/formatters";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_FREQUENT_COBIDDERS";
const unloadIndicator: UnloadIndicator = "INDICATOR_FREQUENT_COBIDDERS";

const { page, search, searchVariant, queryParams, sort, clear } = useTable({
  indicator,
  defaultSortField: "MAX_PERCENTAGE",
  defaultSortOrder: "SORT_ORDER_DESC",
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
</script>

<template>
  <TableWrapper :is-pending>
    <template #search>
      <Search v-model="search" v-model:search-variant="searchVariant" />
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
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead class="w-24">
            <TableHeadSort v-model="sort" field="ID"> ID </TableHeadSort>
          </TableHead>
          <TableHead class="w-44">
            <TableHeadSort v-model="sort" field="PARTICIPANT_BIN_1">
              БИН Участника 1
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-44">
            <TableHeadSort v-model="sort" field="PARTICIPANT_BIN_2">
              БИН Участника 2
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-36">
            <TableHeadSort v-model="sort" field="JOINT_TENDER_COUNT">
              Совместных
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-36">
            <TableHeadSort v-model="sort" field="PARTICIPANT_1_PERCENTAGE">
              Участник 1 (%)
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-36">
            <TableHeadSort v-model="sort" field="PARTICIPANT_2_PERCENTAGE">
              Участник 2 (%)
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-36">
            <TableHeadSort
              v-model="sort"
              field="MAX_PERCENTAGE"
              class="justify-end"
            >
              Макс. (%)
            </TableHeadSort>
          </TableHead>
          <TableHead></TableHead>
        </TableRow>
      </TableHeader>
      <TableBody :disabled="isFetching">
        <template v-for="cobidder in data?.cobidders" :key="cobidder.id">
          <TableRow>
            <TableCell>{{ cobidder.id }}</TableCell>
            <TableCell>
              <BinLabel :item="cobidder.participant1" />
            </TableCell>
            <TableCell>
              <BinLabel :item="cobidder.participant2" />
            </TableCell>
            <TableCell>{{ cobidder.jointTenderCount }}</TableCell>
            <TableCell>
              {{ formatPercent(cobidder.participant1Percentage) }}
            </TableCell>
            <TableCell>
              {{ formatPercent(cobidder.participant2Percentage) }}
            </TableCell>
            <TableCell class="text-right">
              {{ formatPercent(cobidder.maxPercentage) }}
            </TableCell>
            <TableCell class="flex justify-end">
              <IndicatorActionMenu
                @update="updateStatus({ id: cobidder.id, ...$event })"
              />
            </TableCell>
          </TableRow>
        </template>
      </TableBody>
    </Table>
    <template #pagination>
      <TablePagination v-model="page" :total="data?.page.totalPages" />
    </template>
  </TableWrapper>
</template>
