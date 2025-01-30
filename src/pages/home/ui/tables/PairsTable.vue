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
import { formatPercent } from "@/shared/lib/helpers";
import { createSupplierURL } from "@/shared/lib/use-goszakup";
import { useApi } from "@/shared/lib/use-api";
import { useTable } from "../../lib/use-table";
import TableWrapper from "../TableWrapper.vue";
import TablePagination from "../TablePagination.vue";
import TableHeadSort from "../TableHeadSort.vue";

const { page, search, queryParams, sort, clear } = useTable({
  defaultSortField: "ID",
});

const { fetchPairs } = useApi();

const { data, isFetching, isPending } = useQuery({
  queryKey: ["pairs", queryParams],
  queryFn: async () => fetchPairs(queryParams.value),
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
    <template #unload>
      <CreateUnloadButton
        indicator="INDICATOR_CUSTOMER_SUPPLIER_PAIRS"
        :disabled="isFetching"
        :page
        :sort
        :search
        @reset="clear"
      />
    </template>
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead class="w-[100px]">
            <TableHeadSort v-model="sort" field="ID"> ID </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="CUSTOMER_PERCENTAGE">
              Заказчик (%)
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="SUPPLIER_PERCENTAGE">
              Исполнитель (%)
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="COUNT">
              Количество
            </TableHeadSort>
          </TableHead>
          <TableHead>
            <TableHeadSort v-model="sort" field="CUSTOMER_BIN">
              БИН Заказчика
            </TableHeadSort>
          </TableHead>
          <TableHead class="flex justify-end">
            <TableHeadSort v-model="sort" field="SUPPLIER_BIN">
              БИН Исполнителя
            </TableHeadSort>
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody :disabled="isFetching">
        <template v-for="pair in data?.pairs" :key="pair.id">
          <TableRow>
            <TableCell>{{ pair.id }}</TableCell>
            <TableCell>
              {{ formatPercent(pair.customerPercentage) }}
            </TableCell>
            <TableCell>
              {{ formatPercent(pair.supplierPercentage) }}
            </TableCell>
            <TableCell>{{ pair.count }}</TableCell>
            <TableCell>
              <template v-if="pair.customer.pid && parseInt(pair.customer.pid)">
                <Link :to="createSupplierURL(pair.customer.pid)" hover>
                  {{ pair.customer.bin }}
                </Link>
              </template>
              <template v-else> - </template>
            </TableCell>
            <TableCell class="text-right">
              <template v-if="pair.supplier.pid && parseInt(pair.supplier.pid)">
                <Link :to="createSupplierURL(pair.supplier.pid)" hover>
                  {{ pair.supplier.bin }}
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
