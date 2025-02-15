<script setup lang="ts">
import { onBeforeUnmount } from "vue";
import { useQuery, keepPreviousData } from "@tanstack/vue-query";
import { CreateUnloadButton } from "@/features/create-unload";
import { Link } from "@/shared/ui/link";
import { Input } from "@/shared/ui/input";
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
  useApi,
  type SortIndicator,
  type UnloadIndicator,
} from "@/shared/lib/use-api";
import { useTable } from "../../lib/use-table";
import TableWrapper from "../TableWrapper.vue";
import TablePagination from "../TablePagination.vue";
import TableHeadSort from "../TableHeadSort.vue";
import YearPicker from "../YearPicker.vue";
import MethodPicker from "../MethodPicker.vue";
import BinLabel from "../BinLabel.vue";

const props = defineProps<{
  sortIndicator: SortIndicator;
  unloadIndicator: UnloadIndicator;
}>();

const { page, search, year, method, queryParams, sort, clear } = useTable({
  indicator: props.sortIndicator,
  defaultSortField: "ID",
});

const { fetchContractDiff } = useApi();

const { data, isFetching, isPending } = useQuery({
  queryKey: ["private", "contractDiffs", queryParams],
  queryFn: async () => fetchContractDiff(queryParams.value),
  placeholderData: keepPreviousData,
});

onBeforeUnmount(() => clear());
</script>

<template>
  <TableWrapper :is-pending>
    <template #search>
      <Input
        v-model.lazy="search"
        type="text"
        placeholder="Поиск по ID или БИН..."
      />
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
          </TableRow>
        </template>
      </TableBody>
    </Table>
    <template #pagination>
      <TablePagination :total="data?.page.totalPages" v-model="page" />
    </template>
  </TableWrapper>
</template>
