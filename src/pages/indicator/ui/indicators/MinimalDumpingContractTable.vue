<script setup lang="ts">
import { useQuery, useMutation, keepPreviousData } from "@tanstack/vue-query";
import {
  useTable,
  TableWrapper,
  TablePagination,
  TableHeadSort,
  YearPicker,
  MethodPicker,
  BinLabel,
  Search,
  IndicatorActionMenu,
} from "@/entities/indicator";
import { CreateUnloadButton } from "@/features/create-unload";
import { Link } from "@/shared/ui/link";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { formatCurrency, formatPercent } from "@/shared/lib/formatters";
import { createContractURL } from "@/shared/lib/goszakup";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT";
const unloadIndicator: UnloadIndicator = "INDICATOR_MINIMAL_DUMPING_CONTRACT";

const { page, search, searchVariant, year, method, queryParams, sort, clear } =
  useTable({
    indicator,
    defaultSortField: "ID",
  });

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "minimal_dumping_contracts", queryParams],
  queryFn: () => api.getMinimalDumpingContracts(queryParams.value),
  placeholderData: keepPreviousData,
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateMinimalDumpingContract(event);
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
          <TableHead>
            <TableHeadSort v-model="sort" field="ID">
              Основной договор
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="DUMPING_PERCENTAGE">
              Процент Демпинга
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="TOTAL_PLANNED_SUM">
              Общая плановая сумма
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="TOTAL_CONTRACT_SUM">
              Общая сумма договора
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-52">Факт способ закупки</TableHead>
          <TableHead>БИН Заказчика</TableHead>
          <TableHead class="text-right">БИН Исполнителя</TableHead>
          <TableHead></TableHead>
        </TableRow>
      </TableHeader>
      <TableBody :disabled="isFetching">
        <template v-for="contract in data?.contracts" :key="contract.id">
          <TableRow>
            <TableCell>
              <Link :to="createContractURL(contract.id)" hover>
                {{ contract.id }}
              </Link>
            </TableCell>
            <TableCell>
              {{ formatPercent(contract.dumpingPercentage) }}
            </TableCell>
            <TableCell>
              {{ formatCurrency(contract.totalPlannedSum) }}
            </TableCell>
            <TableCell>
              {{ formatCurrency(contract.totalContractSum) }}
            </TableCell>
            <TableCell>{{ contract.faktTradeMethod || "-" }}</TableCell>
            <TableCell>
              <BinLabel :item="contract.customer" />
            </TableCell>
            <TableCell class="text-right">
              <BinLabel :item="contract.supplier" />
            </TableCell>
            <TableCell>
              <IndicatorActionMenu
                @update="updateStatus({ id: contract.id, ...$event })"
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
