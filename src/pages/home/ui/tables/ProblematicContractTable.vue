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
import { formatDate } from "@/shared/lib/helpers";
import {
  createSupplierURL,
  createContractURL,
} from "@/shared/lib/use-goszakup";
import { useApi } from "@/shared/lib/use-api";
import { useTable } from "../../lib/use-table";
import TableWrapper from "../TableWrapper.vue";
import TablePagination from "../TablePagination.vue";
import TableHeadSort from "../TableHeadSort.vue";
import YearPicker from "../YearPicker.vue";

const { page, search, year, queryParams, sort, clear } = useTable({
  defaultSortField: "ID",
});

const { fetchProblematicContracts } = useApi();

const { data, isFetching, isPending } = useQuery({
  queryKey: ["problematicContracts", queryParams],
  queryFn: async () => fetchProblematicContracts(queryParams.value),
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
    <template #unload>
      <CreateUnloadButton
        indicator="INDICATOR_PROBLEMATIC_CONTRACTS"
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
          <TableHead class="w-[8vw]">
            <TableHeadSort v-model="sort" field="ID">ID</TableHeadSort>
          </TableHead>
          <TableHead class="w-[12vw]">
            <TableHeadSort v-model="sort" field="CONTRACT_NUMBER_SYS">
              Номер контракта
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-[10vw]">
            <TableHeadSort v-model="sort" field="CRDATE">
              Дата создания
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-[10vw]">
            <TableHeadSort v-model="sort" field="PAY_DATE">
              Дата оплаты
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-[10vw]">
            <TableHeadSort v-model="sort" field="PAY_SUM">
              Сумма оплаты
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-[15vw]">Типы актов</TableHead>
          <TableHead class="w-[15vw]">Факт. способ закупки</TableHead>
          <TableHead class="w-[15vw]">БИН Заказчика</TableHead>
          <TableHead class="w-[15vw]">БИН Исполнителя</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody :disabled="isFetching">
        <template v-for="contract in data?.contracts" :key="contract.id">
          <TableRow>
            <TableCell>{{ contract.id }}</TableCell>
            <TableCell>
              <Link :to="createContractURL(contract.id)" hover>
                {{ contract.contractNumberSys }}
              </Link>
            </TableCell>
            <TableCell>
              {{ formatDate(contract.crdate, "shortDate") }}
            </TableCell>
            <TableCell>
              {{ formatDate(contract.payDate, "shortDate") }}
            </TableCell>
            <TableCell>{{ contract.paySum }}</TableCell>
            <TableCell>{{ contract.actTypes.join(", ") }}</TableCell>
            <TableCell>{{ contract.faktTradeMethod || "-" }}</TableCell>
            {{ console.log(contract.faktTradeMethod) }}
            <TableCell v-if="contract.customer">
              <template
                v-if="contract.customer.pid && parseInt(contract.customer.pid)"
              >
                <Link :to="createSupplierURL(contract.customer.pid)" hover>
                  {{ contract.customer.bin }}
                </Link>
              </template>
              <template v-else> - </template>
            </TableCell>
            <TableCell v-else>-</TableCell>
            <TableCell v-if="contract.supplier" class="text-right">
              <template
                v-if="contract.supplier.pid && parseInt(contract.supplier.pid)"
              >
                <Link :to="createSupplierURL(contract.supplier.pid)" hover>
                  {{ contract.supplier.bin }}
                </Link>
              </template>
              <template v-else> - </template>
            </TableCell>
            <TableCell v-else>-</TableCell>
          </TableRow>
        </template>
      </TableBody>
    </Table>
    <template #pagination>
      <TablePagination :total="data?.page.totalPages" v-model="page" />
    </template>
  </TableWrapper>
</template>
