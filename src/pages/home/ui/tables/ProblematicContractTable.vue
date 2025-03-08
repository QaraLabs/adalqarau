<script setup lang="ts">
import { onBeforeUnmount } from "vue";
import { useQuery, useMutation, keepPreviousData } from "@tanstack/vue-query";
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
import { formatDate, formatCurrency } from "@/shared/lib/helpers";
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
import IndicatorActionMenu from "../IndicatorActionMenu.vue";

const props = defineProps<{
  sortIndicator: SortIndicator;
  unloadIndicator: UnloadIndicator;
}>();

const { page, search, year, method, queryParams, sort, clear } = useTable({
  indicator: props.sortIndicator,
  defaultSortField: "ID",
});

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "problematicContracts", queryParams],
  queryFn: async () => {
    const { data, error } = await client.POST("/v1/problematic_contracts", {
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
    const { data, error } = await client.POST(
      "/v1/problematic_contract/update",
      {
        body: event,
      },
    );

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
          <TableHead class="w-[15vw]">
            <TableHeadSort v-model="sort" field="FAKT_TRADE_NAME">
              Факт. способ закупки
            </TableHeadSort>
          </TableHead>
          <TableHead class="w-[15vw]">БИН Заказчика</TableHead>
          <TableHead class="w-[15vw]">БИН Исполнителя</TableHead>
          <!-- <TableHead></TableHead> -->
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
            <TableCell>{{ formatCurrency(contract.paySum) }}</TableCell>
            <TableCell>{{ contract.actTypes.join(", ") }}</TableCell>
            <TableCell>{{ contract.faktTradeMethod || "-" }}</TableCell>
            <TableCell>
              <BinLabel :item="contract.customer" />
            </TableCell>
            <TableCell class="text-right">
              <BinLabel :item="contract.supplier" />
            </TableCell>
            <!-- <TableCell>
              <IndicatorActionMenu
                @update="updateStatus({ id: contract.id, ...$event })"
              />
            </TableCell> -->
          </TableRow>
        </template>
      </TableBody>
    </Table>
    <template #pagination>
      <TablePagination :total="data?.page.totalPages" v-model="page" />
    </template>
  </TableWrapper>
</template>
