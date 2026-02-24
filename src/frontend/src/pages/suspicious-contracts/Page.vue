<script setup lang="ts">
import { computed, h, ref, watch } from "vue";
import { useRouteQuery } from "@vueuse/router";
import { useMutation, useQuery } from "@tanstack/vue-query";
import type { ColumnDef } from "@tanstack/vue-table";
import { Check, FileDown, Link2, Loader2 } from "lucide-vue-next";
import { useRoles } from "@/shared/lib/use-roles";
import { dayjs } from "@/shared/lib/dayjs";
import { api } from "@/shared/api";
import type { components } from "@/shared/api/schema";
import { Page, PageContent, PageHeader, PageTitle } from "@/shared/ui/page";
import { DataTable } from "@/shared/ui/data-table";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";
import { Badge } from "@/shared/ui/badge";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/shared/ui/select";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/shared/ui/dropdown-menu";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/shared/ui/tooltip";
import { formatCurrency, formatRelativeTime } from "@/shared/lib/formatters";
import SuspiciousContractDrawer from "./ui/SuspiciousContractDrawer.vue";

type SuspiciousContract =
  components["schemas"]["suspicious_contracts.v1.SuspiciousContract"];

const { canExport } = useRoles();

const page = useRouteQuery<number>("page", 1, { transform: Number });
const pageSize = useRouteQuery<number>("pageSize", 50, { transform: Number });
const regionId = useRouteQuery<string>("regionId", "");
const fromDate = useRouteQuery<string>("fromDate", "");
const toDate = useRouteQuery<string>("toDate", "");
const minScore = useRouteQuery<string>("minScore", "");
const riskLevel = useRouteQuery<string>("riskLevel", "");
const customerBin = useRouteQuery<string>("customerBin", "");
const supplierBin = useRouteQuery<string>("supplierBin", "");
const sortBy = useRouteQuery<string>("sortBy", "score");
const sortOrder = useRouteQuery<string>("sortOrder", "desc");

const selectedContract = ref<SuspiciousContract | null>(null);
const drawerOpen = ref(false);
const copied = ref(false);

const queryParams = computed(() => ({
  page: page.value,
  pageSize: pageSize.value,
  regionId: regionId.value ? Number(regionId.value) : undefined,
  fromDate: fromDate.value || undefined,
  toDate: toDate.value || undefined,
  minScore: minScore.value ? Number(minScore.value) : undefined,
  riskLevel: riskLevel.value || undefined,
  customerBin: customerBin.value || undefined,
  supplierBin: supplierBin.value || undefined,
  sortBy: sortBy.value || undefined,
  sortOrder: sortOrder.value || undefined,
}));

const listQuery = useQuery({
  queryKey: computed(() => [
    "private",
    "suspicious_contracts",
    queryParams.value,
  ]),
  queryFn: () => api.getSuspiciousContracts(queryParams.value),
});

const total = computed(() => Number(listQuery.data.value?.meta.total || 0));
const totalPages = computed(() =>
  Math.max(1, Math.ceil(total.value / Math.max(pageSize.value || 1, 1))),
);
const rows = computed(() => listQuery.data.value?.items || []);

const stale = computed(() => !!listQuery.data.value?.meta.stale);
const dataFreshness = computed(
  () => listQuery.data.value?.meta.dataFreshness || "",
);

const exportLimit = 10000;
const exceedsExportLimit = computed(() => total.value > exportLimit);

watch(
  () => [
    pageSize.value,
    regionId.value,
    fromDate.value,
    toDate.value,
    minScore.value,
    riskLevel.value,
    customerBin.value,
    supplierBin.value,
    sortBy.value,
    sortOrder.value,
  ],
  () => {
    page.value = 1;
  },
);

watch(totalPages, (value) => {
  if (page.value > value) {
    page.value = value;
  }
});

function toggleSort(field: "score" | "lastUpdateDate" | "contractSum") {
  if (sortBy.value !== field) {
    sortBy.value = field;
    sortOrder.value = "desc";
    page.value = 1;
    return;
  }

  sortOrder.value = sortOrder.value === "desc" ? "asc" : "desc";
  page.value = 1;
}

function openContract(contract: SuspiciousContract) {
  selectedContract.value = contract;
  drawerOpen.value = true;
}

function riskBadgeClass(score: number) {
  if (score >= 80) return "bg-red-100 text-red-700 hover:bg-red-100";
  if (score >= 60) return "bg-amber-100 text-amber-700 hover:bg-amber-100";
  return "bg-emerald-100 text-emerald-700 hover:bg-emerald-100";
}

function formatStatus(statusId: string) {
  return `Статус #${statusId}`;
}

function applyPreset(type: "high" | "score80" | "new24") {
  page.value = 1;
  if (type === "high") {
    riskLevel.value = "high";
    return;
  }
  if (type === "score80") {
    minScore.value = "80";
    return;
  }
  fromDate.value = dayjs().subtract(1, "day").format("YYYY-MM-DD");
}

function clearFilters() {
  page.value = 1;
  pageSize.value = 50;
  regionId.value = "";
  fromDate.value = "";
  toDate.value = "";
  minScore.value = "";
  riskLevel.value = "";
  customerBin.value = "";
  supplierBin.value = "";
  sortBy.value = "score";
  sortOrder.value = "desc";
}

async function copyLink() {
  await navigator.clipboard.writeText(window.location.href);
  copied.value = true;
  setTimeout(() => {
    copied.value = false;
  }, 1500);
}

function csvEscape(value: unknown): string {
  const raw = String(value ?? "");
  if (raw.includes('"') || raw.includes(",") || raw.includes("\n")) {
    return `"${raw.replace(/"/g, '""')}"`;
  }
  return raw;
}

function mapRowsForExport(items: SuspiciousContract[]) {
  return items.map((item) => ({
    contractNumber: item.contractNumber,
    customer: item.customerBin,
    supplier: item.supplierBin,
    contractSum: item.contractSum,
    status: item.statusId,
    score: item.score,
    riskLevel: item.riskLevel,
    topReasons: item.topReasons.join("; "),
    lastUpdateDate: item.lastUpdateDate,
  }));
}

async function fetchRowsForExport() {
  const maxRows = Math.min(exportLimit, total.value);
  const requestPageSize = 100;
  const allItems: SuspiciousContract[] = [];
  const pages = Math.ceil(maxRows / requestPageSize);

  for (let index = 1; index <= pages; index += 1) {
    const response = await api.getSuspiciousContracts({
      ...queryParams.value,
      page: index,
      pageSize: requestPageSize,
    });
    allItems.push(...(response.items || []));
    if (allItems.length >= maxRows) {
      return allItems.slice(0, maxRows);
    }
  }

  return allItems;
}

const exportMutation = useMutation({
  mutationFn: async (format: "csv" | "xlsx") => {
    const items = await fetchRowsForExport();
    const rowsToExport = mapRowsForExport(items);

    if (format === "csv") {
      const headers = Object.keys(rowsToExport[0] || {});
      const csvRows = [headers.join(",")].concat(
        rowsToExport.map((row) =>
          headers
            .map((header) => csvEscape(row[header as keyof typeof row]))
            .join(","),
        ),
      );
      const blob = new Blob([csvRows.join("\n")], {
        type: "text/csv;charset=utf-8",
      });
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = `suspicious-contracts-${dayjs().format("YYYYMMDD-HHmm")}.csv`;
      link.click();
      URL.revokeObjectURL(url);
      return;
    }

    const xlsx = await import("xlsx");
    const worksheet = xlsx.utils.json_to_sheet(rowsToExport);
    const workbook = xlsx.utils.book_new();
    xlsx.utils.book_append_sheet(workbook, worksheet, "SuspiciousContracts");
    xlsx.writeFile(
      workbook,
      `suspicious-contracts-${dayjs().format("YYYYMMDD-HHmm")}.xlsx`,
    );
  },
});

const columns = computed<ColumnDef<SuspiciousContract>[]>(() => [
  {
    accessorKey: "contractNumber",
    header: () => "Номер договора",
    cell: ({ row }) => row.original.contractNumber || row.original.contractId,
  },
  {
    accessorKey: "customerBin",
    header: () => "Заказчик",
    cell: ({ row }) => row.original.customerBin,
  },
  {
    accessorKey: "supplierBin",
    header: () => "Поставщик",
    cell: ({ row }) => row.original.supplierBin,
  },
  {
    accessorKey: "contractSum",
    header: () =>
      h(
        Button,
        {
          variant: "ghost",
          class: "px-0",
          onClick: () => toggleSort("contractSum"),
        },
        () => "Сумма",
      ),
    cell: ({ row }) => `${formatCurrency(row.original.contractSum)} KZT`,
  },
  {
    accessorKey: "statusId",
    header: () => "Статус",
    cell: ({ row }) => formatStatus(row.original.statusId),
  },
  {
    accessorKey: "score",
    header: () =>
      h(
        Button,
        { variant: "ghost", class: "px-0", onClick: () => toggleSort("score") },
        () => "Score",
      ),
    cell: ({ row }) =>
      h(
        Badge,
        { class: riskBadgeClass(row.original.score) },
        () => row.original.score,
      ),
  },
  {
    accessorKey: "topReasons",
    header: () => "Причины",
    cell: ({ row }) => {
      const reasons = row.original.topReasons || [];
      if (reasons.length <= 2) return reasons.join("; ");
      const short = reasons.slice(0, 2).join("; ");
      return h(
        TooltipProvider,
        {},
        {
          default: () =>
            h(
              Tooltip,
              {},
              {
                default: () => [
                  h(
                    TooltipTrigger,
                    { asChild: true },
                    {
                      default: () =>
                        h("span", { class: "line-clamp-1" }, `${short}; ...`),
                    },
                  ),
                  h(TooltipContent, {}, { default: () => reasons.join("\n") }),
                ],
              },
            ),
        },
      );
    },
  },
  {
    accessorKey: "lastUpdateDate",
    header: () =>
      h(
        Button,
        {
          variant: "ghost",
          class: "px-0",
          onClick: () => toggleSort("lastUpdateDate"),
        },
        () => "Обновлено",
      ),
    cell: ({ row }) => formatRelativeTime(row.original.lastUpdateDate),
  },
]);
</script>

<template>
  <Page>
    <PageHeader>
      <PageTitle>Подозрительные договоры</PageTitle>
    </PageHeader>

    <PageContent>
      <div class="space-y-4">
        <div
          v-if="stale"
          class="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-700"
        >
          Данные могут быть устаревшими.
          <span v-if="dataFreshness"
            >Последний пересчет: {{ dataFreshness }}</span
          >
        </div>

        <div class="rounded-lg border bg-card/50 p-3 shadow-sm">
          <div class="grid gap-2 md:grid-cols-3 lg:grid-cols-4">
            <Input v-model="regionId" type="number" placeholder="Регион ID" />
            <Input v-model="fromDate" type="date" />
            <Input v-model="toDate" type="date" />
            <Input
              v-model="minScore"
              type="number"
              min="0"
              max="100"
              placeholder="Min score"
            />
            <Select v-model="riskLevel">
              <SelectTrigger>
                <SelectValue placeholder="Уровень риска" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="high">Высокий</SelectItem>
                <SelectItem value="medium">Средний</SelectItem>
                <SelectItem value="low">Низкий</SelectItem>
              </SelectContent>
            </Select>
            <Input v-model="customerBin" placeholder="БИН заказчика" />
            <Input v-model="supplierBin" placeholder="БИН поставщика" />
            <Select v-model="pageSize">
              <SelectTrigger>
                <SelectValue placeholder="Размер страницы" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem :value="25">25</SelectItem>
                <SelectItem :value="50">50</SelectItem>
                <SelectItem :value="100">100</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="mt-3 flex flex-wrap items-center gap-2">
            <Button variant="secondary" size="sm" @click="applyPreset('high')"
              >Высокий риск</Button
            >
            <Button
              variant="secondary"
              size="sm"
              @click="applyPreset('score80')"
              >Score ≥ 80</Button
            >
            <Button variant="secondary" size="sm" @click="applyPreset('new24')"
              >Новые за 24ч</Button
            >
            <Button
              variant="ghost"
              size="sm"
              class="ml-auto"
              @click="clearFilters"
              >Сбросить</Button
            >

            <Button
              variant="outline"
              size="icon"
              :title="copied ? 'Скопировано' : 'Копировать ссылку'"
              @click="copyLink"
            >
              <Check v-if="copied" class="size-4 text-green-600" />
              <Link2 v-else class="size-4" />
            </Button>

            <DropdownMenu v-if="canExport">
              <DropdownMenuTrigger as-child>
                <Button
                  size="sm"
                  :disabled="
                    exportMutation.isPending.value || exceedsExportLimit
                  "
                >
                  <Loader2
                    v-if="exportMutation.isPending.value"
                    class="mr-2 size-4 animate-spin"
                  />
                  <FileDown v-else class="mr-2 size-4" />
                  Экспорт
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem @click="exportMutation.mutate('csv')"
                  >CSV</DropdownMenuItem
                >
                <DropdownMenuItem @click="exportMutation.mutate('xlsx')"
                  >XLSX</DropdownMenuItem
                >
              </DropdownMenuContent>
            </DropdownMenu>
          </div>

          <p v-if="exceedsExportLimit" class="mt-2 text-xs text-amber-700">
            Для экспорта доступно максимум
            {{ exportLimit.toLocaleString("ru-RU") }} записей. Сузьте фильтры.
          </p>

          <p v-if="dataFreshness" class="mt-2 text-xs text-muted-foreground">
            Последний пересчет: {{ formatRelativeTime(dataFreshness) }}
          </p>
        </div>

        <DataTable
          :columns="columns"
          :data="rows"
          :disabled="listQuery.isFetching.value"
          :on-row-click="openContract"
        />

        <div class="flex items-center justify-between">
          <p class="text-sm text-muted-foreground">
            {{ total.toLocaleString("ru-RU") }} записей · страница {{ page }} из
            {{ totalPages }}
          </p>
          <div class="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              :disabled="page <= 1"
              @click="page -= 1"
              >Назад</Button
            >
            <Button
              variant="outline"
              size="sm"
              :disabled="page >= totalPages"
              @click="page += 1"
            >
              Далее
            </Button>
          </div>
        </div>
      </div>
    </PageContent>

    <SuspiciousContractDrawer
      v-model:open="drawerOpen"
      :contract="selectedContract"
    />
  </Page>
</template>
