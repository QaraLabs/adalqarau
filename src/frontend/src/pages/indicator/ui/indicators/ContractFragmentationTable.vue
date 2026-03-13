<script setup lang="ts">
import { computed, h, ref, watch } from "vue";
import { useQuery, useMutation } from "@tanstack/vue-query";
import { useRouteQuery } from "@vueuse/router";
import type { ColumnDef } from "@tanstack/vue-table";
import {
  useTable,
  TableWrapper,
  TablePagination,
  YearPicker,
  MethodPicker,
  StatusPicker,
  StatusBadge,
  BinLabel,
  Search,
  IndicatorActionMenu,
} from "@/entities/indicator";
import { CreateUnloadButton } from "@/features/create-unload";
import { DataTable, DataTableColumnHeader } from "@/shared/ui/data-table";
import { Input } from "@/shared/ui/input";
import { formatCurrency, formatDate } from "@/shared/lib/formatters";
import { getLastUpdated } from "@/shared/lib/last-updated";
import { Link } from "@/shared/ui/link";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/shared/ui/dialog";
import {
  HoverCard,
  HoverCardContent,
  HoverCardTrigger,
} from "@/shared/ui/hover-card";
import { Button } from "@/shared/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { createContractURL } from "@/shared/lib/goszakup";
import {
  api,
  type ContractFragmentation,
  type IndicatorStatus,
  type SortIndicator,
  type UnloadIndicator,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_CONTRACT_FRAGMENTATION";
const unloadIndicator: UnloadIndicator = "INDICATOR_CONTRACT_FRAGMENTATION";

const {
  page,
  search,
  searchVariant,
  year,
  method,
  status,
  queryParams: baseQueryParams,
  sort,
  clear,
} = useTable({
  indicator,
  defaultSortField: "ID",
});

// TRU code filter
const truCode = useRouteQuery<string>("tru", "");

watch(truCode, () => {
  page.value = 1;
});

// Extended query params with TRU code
const queryParams = computed(() => ({
  ...baseQueryParams.value,
  truCode: truCode.value || undefined,
}));

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "contract_fragmentation", queryParams],
  queryFn: () => api.getContractFragmentations(queryParams.value),
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string | number;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateContractFragmentation(event);
  },
  onSuccess: () => {
    refetch();
  },
});

const contractsDialogOpen = ref(false);
const selectedFragmentation = ref<ContractFragmentation | null>(null);

const openContracts = (fragmentation: ContractFragmentation) => {
  selectedFragmentation.value = fragmentation;
  contractsDialogOpen.value = true;
};

const closeContractsDialog = (open: boolean) => {
  if (!open) {
    selectedFragmentation.value = null;
  }
};

const columns = computed<ColumnDef<ContractFragmentation>[]>(() => [
  {
    accessorKey: "id",
    size: 120,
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
    id: "customer",
    size: 140,
    header: () => "БИН заказчика",
    cell: ({ row }) => h(BinLabel, { item: row.original.customer }),
  },
  {
    id: "supplier",
    size: 140,
    header: () =>
      h("span", { class: "flex w-full justify-end" }, "БИН поставщика"),
    cell: ({ row }) => h(BinLabel, { item: row.original.supplier }),
    meta: { headerClass: "text-right", cellClass: "text-right" },
  },
  {
    accessorKey: "refEnstruCode",
    size: 200,
    header: () => "Код ТРУ",
    cell: ({ row }) => {
      const code = row.original.refEnstruCode;
      const desc = row.original.refEnstruDesc;
      const extraDesc = row.original.refEnstruExtraDesc;
      if (!code) return "-";
      if (!desc && !extraDesc)
        return h("span", { class: "block truncate" }, code);
      const formattedContent = h("div", { class: "space-y-2" }, [
        desc
          ? h("div", [
              h(
                "span",
                { class: "block text-xs text-muted-foreground" },
                "Описание:",
              ),
              h("span", { class: "text-sm font-medium" }, desc),
            ])
          : null,
        extraDesc
          ? h("div", [
              h(
                "span",
                { class: "block text-xs text-muted-foreground" },
                "Доп. описание:",
              ),
              h("span", { class: "text-sm" }, extraDesc),
            ])
          : null,
      ]);
      return h(
        HoverCard,
        { openDelay: 300 },
        {
          default: () => [
            h(HoverCardTrigger, { asChild: true }, () =>
              h("span", { class: "block truncate cursor-help" }, code),
            ),
            h(
              HoverCardContent,
              { class: "max-w-md max-h-80 overflow-y-auto overflow-x-hidden" },
              () => formattedContent,
            ),
          ],
        },
      );
    },
  },
  {
    accessorKey: "faktTradeMethod",
    size: 220,
    header: () => "Способ закупа",
    cell: ({ row }) => row.original.faktTradeMethod || "-",
  },
  {
    accessorKey: "year",
    size: 90,
    header: () => "Год",
    cell: ({ row }) => row.original.year ?? "-",
  },
  {
    id: "months",
    size: 120,
    header: () => "Период (мес.)",
    cell: ({ row }) => {
      const start = row.original.monthStart;
      const end = row.original.monthEnd;
      if (!start || !end) return "-";
      return start === end ? `${start}` : `${start}-${end}`;
    },
  },
  {
    accessorKey: "contractCount",
    size: 120,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "COUNT",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Кол-во договоров",
      ),
    cell: ({ row }) => row.original.contractCount ?? "-",
  },
  {
    accessorKey: "totalSum",
    size: 160,
    header: () => "Сумма договоров",
    cell: ({ row }) =>
      row.original.totalSum ? formatCurrency(row.original.totalSum) : "-",
  },
  {
    accessorKey: "avgMonthSum",
    size: 160,
    header: () => "Среднемес. сумма",
    cell: ({ row }) =>
      row.original.avgMonthSum ? formatCurrency(row.original.avgMonthSum) : "-",
  },
  {
    id: "contracts",
    size: 160,
    header: () => "Договоры",
    cell: ({ row }) => {
      const contracts = row.original.contracts ?? [];
      if (!contracts.length) return "-";
      return h(
        Button,
        {
          variant: "outline",
          size: "sm",
          onClick: () => openContracts(row.original),
        },
        () => `Договоры (${contracts.length})`,
      );
    },
  },
  {
    id: "status",
    size: 160,
    header: () => "Статус",
    cell: ({ row }) =>
      h(StatusBadge, {
        status: row.original.status,
        reason: row.original.reason ?? undefined,
        assignedToName: row.original.assignedToName ?? undefined,
      }),
  },
  {
    id: "actions",
    size: 60,
    header: () => null,
    cell: ({ row }) =>
      h(IndicatorActionMenu, {
        currentStatus: row.original.status,
        onUpdate: (event: { status: IndicatorStatus; reason?: string }) =>
          updateStatus({ id: row.original.id, ...event }),
      }),
  },
]);

const tableData = computed(() => data.value?.contractFragmentations ?? []);
</script>

<template>
  <TableWrapper
    :is-pending
    :last-updated="getLastUpdated(data)"
    refresh-target="REFRESH_TARGET_CONTRACT_FRAGMENTATION"
  >
    <template #search>
      <div class="flex flex-wrap items-center gap-2">
        <Search v-model="search" v-model:search-variant="searchVariant" />
        <Input
          v-model="truCode"
          class="h-9 w-full min-w-40 flex-1 sm:w-40 sm:flex-none"
          placeholder="Код ТРУ"
        />
      </div>
    </template>
    <template #year>
      <YearPicker v-model="year" />
    </template>
    <template #method>
      <MethodPicker v-model="method" mode="contract_fragmentation" />
    </template>
    <template #status>
      <StatusPicker v-model="status" />
    </template>
    <template #unload>
      <CreateUnloadButton
        :indicator="unloadIndicator"
        :disabled="isFetching"
        :page
        :sort
        :search
        :search-variant="searchVariant"
        :year
        @reset="clear"
      />
    </template>
    <DataTable :columns :data="tableData" :disabled="isFetching" />
    <template #pagination>
      <TablePagination v-model="page" :total="data?.page?.totalPages || 0" />
    </template>
  </TableWrapper>

  <Dialog
    v-model:open="contractsDialogOpen"
    @update:open="closeContractsDialog"
  >
    <DialogContent class="w-[98vw] max-w-[98vw] sm:max-w-[98vw]">
      <DialogHeader>
        <DialogTitle>Договоры по дроблению</DialogTitle>
        <DialogDescription>
          <span v-if="selectedFragmentation?.customer?.bin">
            БИН заказчика: {{ selectedFragmentation.customer.bin }}
          </span>
          <span v-if="selectedFragmentation?.supplier?.bin" class="ml-3">
            БИН поставщика: {{ selectedFragmentation.supplier.bin }}
          </span>
        </DialogDescription>
      </DialogHeader>
      <div class="mt-4 max-h-[70vh] overflow-auto">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead class="w-[100px] whitespace-nowrap">ID</TableHead>
              <TableHead class="w-[220px] whitespace-nowrap"
                >Номер договора</TableHead
              >
              <TableHead class="w-[100px] whitespace-nowrap">Дата</TableHead>
              <TableHead class="w-[120px] whitespace-nowrap">Сумма</TableHead>
              <TableHead class="w-[120px] whitespace-nowrap">Факт</TableHead>
              <TableHead class="w-[120px] whitespace-nowrap">Оплата</TableHead>
              <TableHead class="w-[110px] whitespace-nowrap"
                >Дата оплаты</TableHead
              >
              <TableHead class="w-[180px] whitespace-nowrap">Платежи</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="contract in selectedFragmentation?.contracts ?? []"
              :key="contract.id"
            >
              <TableCell>
                <Link
                  v-if="contract.id"
                  :to="createContractURL(String(contract.id))"
                  hover
                >
                  {{ contract.id }}
                </Link>
                <span v-else>-</span>
              </TableCell>
              <TableCell>
                <Link
                  v-if="contract.contractNumberSys && contract.id"
                  :to="createContractURL(String(contract.id))"
                  hover
                >
                  {{ contract.contractNumberSys }}
                </Link>
                <span v-else>{{ contract.contractNumberSys || "-" }}</span>
              </TableCell>
              <TableCell>
                {{
                  contract.contractDate
                    ? formatDate(contract.contractDate, "shortDate")
                    : "-"
                }}
              </TableCell>
              <TableCell>
                {{
                  contract.contractSum
                    ? formatCurrency(contract.contractSum)
                    : "-"
                }}
              </TableCell>
              <TableCell>
                {{ contract.faktSum ? formatCurrency(contract.faktSum) : "-" }}
              </TableCell>
              <TableCell>
                {{ contract.paySum ? formatCurrency(contract.paySum) : "-" }}
              </TableCell>
              <TableCell>
                {{
                  contract.payDate
                    ? formatDate(contract.payDate, "shortDate")
                    : "-"
                }}
              </TableCell>
              <TableCell>
                <div v-if="contract.payments?.length" class="space-y-1">
                  <div
                    v-for="(payment, index) in contract.payments"
                    :key="index"
                  >
                    <span v-if="payment.payDate">
                      {{ formatDate(payment.payDate, "shortDate") }}
                    </span>
                    <span v-if="payment.paySum" class="ml-1">
                      — {{ formatCurrency(payment.paySum) }}
                    </span>
                  </div>
                </div>
                <span v-else>-</span>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </DialogContent>
  </Dialog>
</template>
