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
import { handleCompanyLink, formatPercent } from "@/shared/lib/helpers";
import { useApi } from "@/shared/lib/use-api";
import { useTable } from "../../lib/use-table";
import TableWrapper from "../TableWrapper.vue";
import TablePagination from "../TablePagination.vue";

const { fetchPairs } = useApi();

const { page, search, queryParams, changeSort, clear } = useTable();

const { data, isFetching, isPending } = useQuery({
  queryKey: ["pairs", queryParams],
  queryFn: async () => fetchPairs(queryParams.value),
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
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead class="w-[100px]" @click="changeSort('ID')">
            ID
          </TableHead>
          <TableHead @click="changeSort('CUSTOMER_BIN')">
            BIN Заказчика
          </TableHead>
          <TableHead @click="changeSort('SUPPLIER_BIN')">
            BIN Исполнителя
          </TableHead>
          <TableHead @click="changeSort('COUNT')"> Количество </TableHead>
          <TableHead @click="changeSort('CUSTOMER_PERCENTAGE')">
            Заказчик (%)
          </TableHead>
          <TableHead
            class="text-right"
            @click="changeSort('SUPPLIER_PERCENTAGE')"
          >
            Исполнитель (%)
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody :disabled="isFetching">
        <template v-for="pair in data?.pairs" :key="pair.id">
          <TableRow>
            <TableCell>{{ pair.id }}</TableCell>
            <TableCell>
              <template v-if="pair.customer.pid && parseInt(pair.customer.pid)">
                <Link :to="handleCompanyLink(pair.customer.pid)" hover>
                  {{ pair.customer.bin }}
                </Link>
              </template>
              <template v-else> - </template>
            </TableCell>
            <TableCell>
              <template v-if="pair.supplier.pid && parseInt(pair.supplier.pid)">
                <Link :to="handleCompanyLink(pair.supplier.pid)" hover>
                  {{ pair.supplier.bin }}
                </Link>
              </template>
              <template v-else> - </template>
            </TableCell>
            <TableCell>{{ pair.count }}</TableCell>
            <TableCell>
              {{ formatPercent(pair.customerPercentage) }}
            </TableCell>
            <TableCell class="text-right">
              {{ formatPercent(pair.supplierPercentage) }}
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
