<script setup lang="ts">
import { onBeforeUnmount } from "vue";
import { useQuery, useMutation, keepPreviousData } from "@tanstack/vue-query";
import { CreateUnloadButton } from "@/features/create-unload";
import { ContractDiffLabel } from "@/entities/contract";
import { Link } from "@/shared/ui/link";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { formatDate, formatPercent } from "@/shared/lib/helpers";
import { createContractURL } from "@/shared/lib/use-goszakup";
import {
  client,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";
import { useTable } from "../../lib/use-table";
import TableWrapper from "../TableWrapper.vue";
import TablePagination from "../TablePagination.vue";
import TableHeadSort from "../TableHeadSort.vue";
import YearPicker from "../YearPicker.vue";
import MethodPicker from "../MethodPicker.vue";
import BinLabel from "../BinLabel.vue";
import Search from "../Search.vue";
import IndicatorActionMenu from "../IndicatorActionMenu.vue";

const props = defineProps<{
  sortIndicator: SortIndicator;
  unloadIndicator: UnloadIndicator;
}>();

const { page, search, searchVariant, year, method, queryParams, sort, clear } =
  useTable({
    indicator: props.sortIndicator,
    defaultSortField: "ID",
  });

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "contractDiffs", queryParams],
  queryFn: async () => {
    const { data, error } = await client.POST("/v1/contract_diffs", {
      body: queryParams.value,
    });

    if (error) {
      throw error;
    }

    return data;
  },
  placeholderData: keepPreviousData,
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    const { data, error } = await client.POST("/v1/contract_diff/update", {
      body: event,
    });

    if (error) {
      throw error;
    }

    return data;
  },
  onSuccess: () => {
    refetch();
  },
});

onBeforeUnmount(() => clear());
</script>

<template>
  <TableWrapper :is-pending>
    <template #search>
      <Search v-model="search" v-model:search-variant="searchVariant" />
    </template>
    <template #year>
      <YearPicker v-model="year" />
    </template>
    <template #method>
      <MethodPicker v-model="method" />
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
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead class="w-[100px]">
            <TableHeadSort v-model="sort" field="ID">ID</TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="FIRST_ID">
              Основ. договор
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="LAST_ID">
              Доп. договор
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="CONTRACT_SUM_DIFF_PERCENT">
              Сумма договора (%)
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="FAKT_SUM_DIFF_PERCENT">
              Сумма увеличения (%)
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-[15vw]">
            <TableHeadSort v-model="sort" field="FAKT_TRADE_NAME">
              Факт. способ закупки
            </TableHeadSort>
          </TableHead>
          <TableHead>БИН Заказчика</TableHead>
          <TableHead class="text-right">БИН Исполнителя</TableHead>
          <TableHead></TableHead>
        </TableRow>
      </TableHeader>
      <TableBody :disabled="isFetching">
        <template v-for="diff in data?.contractDiffs" :key="diff.id">
          <TableRow>
            <TableCell>{{ diff.id }}</TableCell>
            <TableCell>
              <Link :to="createContractURL(diff.firstId)" hover>
                {{ diff.firstId }}
              </Link>
            </TableCell>
            <TableCell>
              <Link :to="createContractURL(diff.lastId)" hover>
                {{ diff.lastId }}
              </Link>
            </TableCell>
            <TableCell>
              {{ formatPercent(diff.contractSumDiffPercent) }}
            </TableCell>
            <TableCell>
              {{ formatPercent(diff.faktSumDiffPercent) }}
            </TableCell>
            <TableCell>{{ diff.faktTradeMethod || "-" }}</TableCell>
            <TableCell>
              <BinLabel :item="diff.customer" />
            </TableCell>
            <TableCell class="text-right">
              <BinLabel :item="diff.supplier" />
            </TableCell>
            <TableCell>
              <div class="flex items-center gap-2">
                <ContractDiffLabel :id="diff.firstId" />
                <IndicatorActionMenu
                  @update="updateStatus({ id: diff.id, ...$event })"
                />
              </div>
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
