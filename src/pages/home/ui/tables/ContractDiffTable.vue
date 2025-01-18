<script setup lang="ts">
import { onBeforeUnmount } from "vue";
import { useQuery, keepPreviousData } from "@tanstack/vue-query";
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
import {
  handleCompanyLink,
  handleContractLink,
  formatDate,
  formatPercent,
} from "@/shared/lib/helpers";
import { useApi } from "@/shared/lib/use-api";
import { useTable } from "../../lib/use-table";
import TableWrapper from "../TableWrapper.vue";
import TablePagination from "../TablePagination.vue";
import YearPicker from "../YearPicker.vue";

const { fetchContractDiff } = useApi();

const { page, search, year, queryParams, changeSort, clear } = useTable();

const { data, isFetching, isPending } = useQuery({
  queryKey: ["contractDiffs", queryParams],
  queryFn: async () => fetchContractDiff(queryParams.value),
  placeholderData: keepPreviousData,
});

onBeforeUnmount(() => {
  clear();
});
</script>

<template>
  <TableWrapper :is-pending>
    <template #search>
      <Input
        v-model.lazy="search"
        type="text"
        placeholder="Поиск по ID или BIN..."
      />
    </template>
    <template #year>
      <YearPicker v-model="year" />
    </template>
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead class="w-[100px]" @click="changeSort('ID')">
            ID
          </TableHead>
          <TableHead @click="changeSort('LAST_ID')"> Last ID </TableHead>
          <TableHead @click="changeSort('FIRST_ID')"> First ID </TableHead>
          <TableHead @click="changeSort('CONTRACT_SUM_DIFF_PERCENT')">
            Сумма контрактов (%)
          </TableHead>
          <TableHead @click="changeSort('FAKT_SUM_DIFF_PERCENT')">
            Фактическая сумма (%)
          </TableHead>
          <TableHead @click="changeSort('CALCULATED_AT')">
            Дата расчета
          </TableHead>
          <TableHead> BIN Заказчика </TableHead>
          <TableHead class="text-right"> BIN Исполнителя </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody :disabled="isFetching">
        <template v-for="diff in data?.contractDiffs" :key="diff.id">
          <TableRow>
            <TableCell>{{ diff.id }}</TableCell>
            <TableCell>
              <Link :to="handleContractLink(diff.lastId)" hover>
                {{ diff.lastId }}
              </Link>
            </TableCell>
            <TableCell>
              <Link :to="handleContractLink(diff.firstId)" hover>
                {{ diff.firstId }}
              </Link>
            </TableCell>
            <TableCell>
              {{ formatPercent(diff.contractSumDiffPercent) }}
            </TableCell>
            <TableCell>
              {{ formatPercent(diff.faktSumDiffPercent) }}
            </TableCell>
            <TableCell>
              {{ formatDate(diff.calculatedAt, "shortDate") }}
            </TableCell>
            <TableCell>
              <template v-if="diff.customer.pid && parseInt(diff.customer.pid)">
                <Link :to="handleCompanyLink(diff.customer.pid)" hover>
                  {{ diff.customer.bin }}
                </Link>
              </template>
              <template v-else> - </template>
            </TableCell>
            <TableCell class="text-right">
              <template v-if="diff.supplier.pid && parseInt(diff.supplier.pid)">
                <Link :to="handleCompanyLink(diff.supplier.pid)" hover>
                  {{ diff.supplier.bin }}
                </Link>
              </template>
              <template v-else> - </template>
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
