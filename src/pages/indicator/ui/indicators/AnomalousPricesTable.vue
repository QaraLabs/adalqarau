<script setup lang="ts">
import { h, computed, watch } from "vue";
import { useQuery, useMutation } from "@tanstack/vue-query";
import { useRouteQuery } from "@vueuse/router";
import type { ColumnDef } from "@tanstack/vue-table";
import {
  useTable,
  TableWrapper,
  TablePagination,
  YearPicker,
  StatusPicker,
  StatusBadge,
  BinLabel,
  Search,
  IndicatorActionMenu,
} from "@/entities/indicator";
import { CreateUnloadButton } from "@/features/create-unload";
import { Input } from "@/shared/ui/input";
import { Link } from "@/shared/ui/link";
import { DataTable, DataTableColumnHeader } from "@/shared/ui/data-table";
import {
  HoverCard,
  HoverCardContent,
  HoverCardTrigger,
} from "@/shared/ui/hover-card";
import { formatCurrency, formatPercent } from "@/shared/lib/formatters";
import { getLastUpdated } from "@/shared/lib/last-updated";
import { createContractURL } from "@/shared/lib/goszakup";
import {
  api,
  type SortIndicator,
  type UnloadIndicator,
  type IndicatorStatus,
} from "@/shared/api";

const indicator: SortIndicator = "SORT_INDICATOR_ANOMALOUS_PRICES";
const unloadIndicator: UnloadIndicator = "INDICATOR_ANOMALOUS_PRICES";

const {
  page,
  search,
  searchVariant,
  year,
  status,
  queryParams: baseQueryParams,
  sort,
  clear: baseClear,
} = useTable({
  indicator,
  defaultSortField: "DEVIATION_PERCENTAGE",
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

const clear = () => {
  baseClear();
  truCode.value = "";
};

const { data, isFetching, isPending, refetch } = useQuery({
  queryKey: ["private", "anomalous_prices", queryParams],
  queryFn: () => api.getAnomalousPrices(queryParams.value),
});

const { mutate: updateStatus } = useMutation({
  mutationFn: async (event: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return api.updateAnomalousPrice(event);
  },
  onSuccess: () => {
    refetch();
  },
});

type AnomalousPrice = NonNullable<
  Awaited<ReturnType<typeof api.getAnomalousPrices>>
>["anomalousPrices"][number];

const columns = computed<ColumnDef<AnomalousPrice>[]>(() => [
  {
    accessorKey: "contractId",
    size: 120,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "ID",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "ID Договора",
      ),
    cell: ({ row }) =>
      h(
        Link,
        {
          to: createContractURL(row.original.contractId),
          hover: true,
          multiline: true,
        },
        () => row.original.contractId,
      ),
  },
  {
    accessorKey: "actualPrice",
    size: 140,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "ACTUAL_PRICE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Цена договора",
      ),
    cell: ({ row }) => formatCurrency(row.original.actualPrice),
  },
  {
    id: "enstruMedian",
    size: 200,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "ENSTRU_MEDIAN_PRICE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Медиана ЕНС-ТРУ",
      ),
    cell: ({ row }) => {
      const median = row.original.enstruMedianPrice;
      const deviation = row.original.enstruDeviationPercentage;
      if (!median) return h("span", { class: "text-muted-foreground" }, "—");
      const actualPrice = row.original.actualPrice;
      const isOverpriced = actualPrice >= median;
      const sign = isOverpriced ? "+" : "-";
      const deviationText = deviation
        ? ` (${sign}${formatPercent(deviation)})`
        : "";
      return h("span", { class: "flex flex-col" }, [
        h("span", formatCurrency(median)),
        deviation
          ? h(
              "span",
              {
                class: isOverpriced
                  ? "text-red-600 text-xs"
                  : "text-blue-600 text-xs",
              },
              deviationText,
            )
          : null,
      ]);
    },
  },
  {
    id: "goszakupMedian",
    size: 200,
    header: () =>
      h(
        DataTableColumnHeader,
        {
          field: "GOSZAKUP_MEDIAN_PRICE",
          modelValue: sort.value,
          "onUpdate:modelValue": (v: string) => (sort.value = v),
        },
        () => "Медиана Госзакуп",
      ),
    cell: ({ row }) => {
      const median = row.original.goszakupMedianPrice;
      const deviation = row.original.goszakupDeviationPercentage;
      if (!median) return h("span", { class: "text-muted-foreground" }, "—");
      const actualPrice = row.original.actualPrice;
      const isOverpriced = actualPrice >= median;
      const sign = isOverpriced ? "+" : "-";
      const deviationText = deviation
        ? ` (${sign}${formatPercent(deviation)})`
        : "";
      return h("span", { class: "flex flex-col" }, [
        h("span", formatCurrency(median)),
        deviation
          ? h(
              "span",
              {
                class: isOverpriced
                  ? "text-red-600 text-xs"
                  : "text-blue-600 text-xs",
              },
              deviationText,
            )
          : null,
      ]);
    },
  },
  {
    accessorKey: "refEnstruCode",
    size: 200,
    header: () => "Код ТРУ",
    cell: ({ row }) => {
      const code = row.original.refEnstruCode;
      const name = row.original.refEnstruName;
      if (!code) return "-";
      if (!name) return h("span", { class: "block truncate" }, code);
      // Format name with nice separation if it has "—" separator
      const parts = name.split(" — ");
      const formattedContent =
        parts.length > 1
          ? h("div", { class: "space-y-2" }, [
              h("div", [
                h(
                  "span",
                  { class: "block text-xs text-muted-foreground" },
                  "Описание:",
                ),
                h("span", { class: "text-sm font-medium" }, parts[0]),
              ]),
              h("div", [
                h(
                  "span",
                  { class: "block text-xs text-muted-foreground" },
                  "Доп. описание:",
                ),
                h("span", { class: "text-sm" }, parts[1]),
              ]),
            ])
          : h("p", { class: "text-sm" }, name);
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
    id: "customer",
    size: 140,
    header: () => "БИН Заказчика",
    cell: ({ row }) => h(BinLabel, { item: row.original.customer }),
  },
  {
    id: "supplier",
    size: 140,
    header: () =>
      h("span", { class: "flex w-full justify-end" }, "БИН Исполнителя"),
    cell: ({ row }) => h(BinLabel, { item: row.original.supplier }),
    meta: { headerClass: "text-right", cellClass: "text-right" },
  },
  {
    id: "status",
    size: 180,
    header: () => "Статус",
    cell: ({ row }) =>
      h(StatusBadge, {
        status: row.original.status,
        reason: row.original.reason,
        assignedToName: row.original.assignedToName,
      }),
  },
  {
    id: "actions",
    size: 50,
    header: () => null,
    cell: ({ row }) =>
      h(IndicatorActionMenu, {
        currentStatus: row.original.status,
        onUpdate: (event: { status: IndicatorStatus; reason?: string }) =>
          updateStatus({ id: row.original.id, ...event }),
      }),
  },
]);

const tableData = computed(() => data.value?.anomalousPrices ?? []);
</script>

<template>
  <TableWrapper :is-pending :last-updated="getLastUpdated(data)">
    <template #search>
      <div class="flex items-center gap-2">
        <Search v-model="search" v-model:search-variant="searchVariant" />
        <Input v-model="truCode" class="h-9 w-40" placeholder="Код ТРУ" />
      </div>
    </template>
    <template #year>
      <YearPicker v-model="year" />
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
        :search-variant
        :year
        @reset="clear"
      />
    </template>
    <DataTable :columns :data="tableData" :disabled="isFetching" />
    <template #pagination>
      <TablePagination v-model="page" :total="data?.page.totalPages" />
    </template>
  </TableWrapper>
</template>
