<script setup lang="ts">
import { computed, h, ref, watch } from "vue";
import { useRouteQuery } from "@vueuse/router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { useRouter } from "vue-router";
import type { ColumnDef } from "@tanstack/vue-table";
import {
  AlertCircle,
  AlertTriangle,
  Check,
  CheckCircle2,
  Clock,
  FileDown,
  Link2,
  Loader2,
  ShieldAlert,
  TrendingUp,
} from "lucide-vue-next";
import { useRoles } from "@/shared/lib/use-roles";
import { dayjs } from "@/shared/lib/dayjs";
import { api } from "@/shared/api";
import type { components } from "@/shared/api/schema";
import { Page, PageContent, PageHeader, PageTitle } from "@/shared/ui/page";
import { DataTable } from "@/shared/ui/data-table";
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
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/shared/ui/tooltip";
import { Label } from "@/shared/ui/label";
import { Input } from "@/shared/ui/input";
import { formatCurrency, formatRelativeTime } from "@/shared/lib/formatters";
import { createContractURL } from "@/shared/lib/goszakup";
import { createCompanyIndicatorsURL } from "@/shared/lib/indicators";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/router/pages";
import SuspiciousContractDrawer from "./ui/SuspiciousContractDrawer.vue";

type SuspiciousContract =
  components["schemas"]["suspicious_contracts.v1.SuspiciousContract"];

type Region =
  | "REGION_ASTANA"
  | "REGION_ALMATY"
  | "REGION_SHYMKENT"
  | "REGION_ABAI"
  | "REGION_AKMOLA"
  | "REGION_AKTOBE"
  | "REGION_ALMATY_REGION"
  | "REGION_ATYRAU"
  | "REGION_EAST_KAZAKHSTAN"
  | "REGION_ZHAMBYL"
  | "REGION_JETISU"
  | "REGION_WEST_KAZAKHSTAN"
  | "REGION_KARAGANDA"
  | "REGION_KOSTANAY"
  | "REGION_KYZYLORDA"
  | "REGION_MANGYSTAU"
  | "REGION_PAVLODAR"
  | "REGION_NORTH_KAZAKHSTAN"
  | "REGION_TURKESTAN"
  | "REGION_ULYTAU";

const REGION_OPTIONS: Array<{ key: Region; id: number; label: string }> = [
  { key: "REGION_ASTANA", id: 1, label: "Город Астана" },
  { key: "REGION_ALMATY", id: 2, label: "Город Алматы" },
  { key: "REGION_SHYMKENT", id: 3, label: "Город Шымкент" },
  { key: "REGION_ABAI", id: 4, label: "Абайская область" },
  { key: "REGION_AKMOLA", id: 5, label: "Акмолинская область" },
  { key: "REGION_AKTOBE", id: 6, label: "Актюбинская область" },
  { key: "REGION_ALMATY_REGION", id: 7, label: "Алматинская область" },
  { key: "REGION_ATYRAU", id: 8, label: "Атырауская область" },
  {
    key: "REGION_EAST_KAZAKHSTAN",
    id: 9,
    label: "Восточно-Казахстанская область",
  },
  { key: "REGION_ZHAMBYL", id: 10, label: "Жамбылская область" },
  { key: "REGION_JETISU", id: 11, label: "Жетысуская область" },
  {
    key: "REGION_WEST_KAZAKHSTAN",
    id: 12,
    label: "Западно-Казахстанская область",
  },
  { key: "REGION_KARAGANDA", id: 13, label: "Карагандинская область" },
  { key: "REGION_KOSTANAY", id: 14, label: "Костанайская область" },
  { key: "REGION_KYZYLORDA", id: 15, label: "Кызылординская область" },
  { key: "REGION_MANGYSTAU", id: 16, label: "Мангистауская область" },
  { key: "REGION_PAVLODAR", id: 17, label: "Павлодарская область" },
  {
    key: "REGION_NORTH_KAZAKHSTAN",
    id: 18,
    label: "Северо-Казахстанская область",
  },
  { key: "REGION_TURKESTAN", id: 19, label: "Туркестанская область" },
  { key: "REGION_ULYTAU", id: 20, label: "Улытауская область" },
];

const REGION_IDS = Object.fromEntries(
  REGION_OPTIONS.map((region) => [region.key, region.id]),
) as Record<Region, number>;

const REGION_LABELS = Object.fromEntries(
  REGION_OPTIONS.map((region) => [region.key, region.label]),
) as Record<Region, string>;

const { canExport } = useRoles();
const userStore = useUserStore();
const router = useRouter();
const queryClient = useQueryClient();

const REGION_UNSPECIFIED = "REGION_UNSPECIFIED";

function isRegion(value: string): value is Region {
  return value in REGION_IDS;
}

const userRegions = computed(() => {
  const regions = (userStore.user?.regions ?? []) as string[];
  return regions.filter(isRegion);
});

const availableRegions = computed<Region[]>(() => {
  const regionsFromToken = (userStore.user?.regions ?? []) as string[];
  const hasAllRegionsAccess =
    regionsFromToken.length === 0 ||
    regionsFromToken.includes(REGION_UNSPECIFIED);

  if (hasAllRegionsAccess) {
    return REGION_OPTIONS.map((region) => region.key);
  }

  const allowedSet = new Set(userRegions.value);
  return REGION_OPTIONS.map((region) => region.key).filter((region) =>
    allowedSet.has(region),
  );
});

const page = useRouteQuery<number>("page", 1, { transform: Number });
const pageSize = useRouteQuery<number>("pageSize", 50, { transform: Number });
const regionKey = useRouteQuery<string>("region", "");
const fromDate = useRouteQuery<string>("fromDate", "");
const toDate = useRouteQuery<string>("toDate", "");
const minScore = useRouteQuery<string>("minScore", "");
const riskLevel = useRouteQuery<string>("riskLevel", "");
const contractStatus = useRouteQuery<string>("contractStatus", "");
const faktTradeMethod = useRouteQuery<string>("faktTradeMethod", "");
const customerBin = useRouteQuery<string>("customerBin", "");
const supplierBin = useRouteQuery<string>("supplierBin", "");
const sortBy = useRouteQuery<string>("sortBy", "score");
const sortOrder = useRouteQuery<string>("sortOrder", "desc");

const REGION_ALL_VALUE = "__all_regions__";
const RISK_ANY_VALUE = "__any_risk__";
const STATUS_ALL_VALUE = "__all_preventive_statuses__";
const METHOD_ALL_VALUE = "__all_methods__";

const CONTRACT_STATUS_OPTIONS = [
  {
    value: "active",
    label: "Действует",
    statusIds: [190, 290, 310],
  },
  {
    value: "changed",
    label: "Изменен",
    statusIds: [455],
  },
  {
    value: "extra_agreement",
    label: "Создано доп.соглашение",
    statusIds: [450],
  },
  {
    value: "termination_pending",
    label: "Ожидание расторжения",
    statusIds: [345],
  },
] as const;

const regionSelectValue = computed({
  get: () => regionKey.value || REGION_ALL_VALUE,
  set: (value: string) => {
    regionKey.value = value === REGION_ALL_VALUE ? "" : value;
  },
});

const riskSelectValue = computed({
  get: () => riskLevel.value || RISK_ANY_VALUE,
  set: (value: string) => {
    riskLevel.value = value === RISK_ANY_VALUE ? "" : value;
  },
});

const contractStatusSelectValue = computed({
  get: () => contractStatus.value || STATUS_ALL_VALUE,
  set: (value: string) => {
    contractStatus.value = value === STATUS_ALL_VALUE ? "" : value;
  },
});

const selectedStatusIDs = computed(() => {
  if (!contractStatus.value) return [];

  const option = CONTRACT_STATUS_OPTIONS.find(
    (item) => item.value === contractStatus.value,
  );

  return option ? [...option.statusIds] : [];
});

const methodSelectValue = computed({
  get: () => faktTradeMethod.value || METHOD_ALL_VALUE,
  set: (value: string) => {
    faktTradeMethod.value = value === METHOD_ALL_VALUE ? "" : value;
  },
});

const methodsQuery = useQuery({
  queryKey: ["private", "suspicious_contracts", "fakt_trade_methods"],
  queryFn: () => api.getFaktTradeMethods(),
});

const selectedContract = ref<SuspiciousContract | null>(null);
const drawerOpen = ref(false);
const copied = ref(false);

const regionIdParam = computed<number | undefined>(() => {
  if (!regionKey.value || !isRegion(regionKey.value)) return undefined;
  if (!availableRegions.value.includes(regionKey.value)) return undefined;

  const id = REGION_IDS[regionKey.value];
  return id !== undefined && id !== 0 ? id : undefined;
});

const queryParams = computed(() => ({
  page: page.value,
  pageSize: pageSize.value,
  regionId: regionIdParam.value,
  fromDate: fromDate.value || undefined,
  toDate: toDate.value || undefined,
  minScore: minScore.value ? Number(minScore.value) : undefined,
  riskLevel: riskLevel.value || undefined,
  statusIds: selectedStatusIDs.value.length
    ? selectedStatusIDs.value
    : undefined,
  faktTradeMethod: faktTradeMethod.value || undefined,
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

const presetNew24Date = computed(() =>
  dayjs().subtract(1, "day").format("YYYY-MM-DD"),
);
const highPresetActive = computed(() => riskLevel.value === "high");
const score80PresetActive = computed(() => minScore.value === "80");
const new24PresetActive = computed(
  () => fromDate.value === presetNew24Date.value,
);

const hasActiveFilters = computed(
  () =>
    !!regionKey.value ||
    !!fromDate.value ||
    !!toDate.value ||
    !!minScore.value ||
    !!riskLevel.value ||
    !!contractStatus.value ||
    !!faktTradeMethod.value ||
    !!customerBin.value ||
    !!supplierBin.value,
);

function normalizeScore(
  value: number | string | null | undefined,
): number | null {
  if (typeof value === "number") {
    return Number.isFinite(value) ? value : null;
  }

  if (typeof value === "string") {
    const parsed = Number(value);
    return Number.isFinite(parsed) ? parsed : null;
  }

  return null;
}

const scoredRows = computed(() =>
  rows.value
    .map((row) => normalizeScore(row.score))
    .filter((score): score is number => score !== null),
);

// Summary stats
const highRiskCount = computed(
  () => scoredRows.value.filter((score) => score >= 80).length,
);
const mediumRiskCount = computed(
  () => scoredRows.value.filter((score) => score >= 60 && score < 80).length,
);
const avgScore = computed<number | null>(() => {
  if (!scoredRows.value.length) return null;

  return Math.round(
    scoredRows.value.reduce((sum, score) => sum + score, 0) /
      scoredRows.value.length,
  );
});

watch(
  () => ({
    selectedRegion: regionKey.value,
    availableRegions: availableRegions.value,
  }),
  ({ selectedRegion, availableRegions: nextAvailableRegions }) => {
    if (!selectedRegion) return;
    if (!isRegion(selectedRegion)) {
      regionKey.value = "";
      return;
    }
    if (!nextAvailableRegions.includes(selectedRegion)) {
      regionKey.value = "";
    }
  },
  { immediate: true },
);

watch(
  () => [
    pageSize.value,
    regionKey.value,
    fromDate.value,
    toDate.value,
    minScore.value,
    riskLevel.value,
    contractStatus.value,
    faktTradeMethod.value,
    customerBin.value,
    supplierBin.value,
    sortBy.value,
    sortOrder.value,
  ],
  () => {
    page.value = 1;
  },
);

watch(
  () => ({
    totalPages: totalPages.value,
    isFetching: listQuery.isFetching.value,
  }),
  ({ totalPages: nextTotalPages, isFetching }) => {
    if (isFetching) return;
    if (page.value > nextTotalPages) {
      page.value = nextTotalPages;
    }
  },
);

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

function riskBadgeClass(score: number | null) {
  if (score === null) {
    return "bg-slate-100 text-slate-700 hover:bg-slate-100";
  }

  if (score >= 80) return "bg-red-100 text-red-700 hover:bg-red-100";
  if (score >= 60) return "bg-amber-100 text-amber-700 hover:bg-amber-100";
  return "bg-emerald-100 text-emerald-700 hover:bg-emerald-100";
}

function riskLabel(score: number | null) {
  if (score === null) return "Нет оценки";
  if (score >= 80) return "Высокий";
  if (score >= 60) return "Средний";
  return "Низкий";
}

function applyPreset(type: "high" | "score80" | "new24") {
  page.value = 1;
  if (type === "high") {
    riskLevel.value = highPresetActive.value ? "" : "high";
    return;
  }
  if (type === "score80") {
    minScore.value = score80PresetActive.value ? "" : "80";
    return;
  }
  fromDate.value = new24PresetActive.value ? "" : presetNew24Date.value;
}

function clearFilters() {
  page.value = 1;
  pageSize.value = 50;
  regionKey.value = "";
  fromDate.value = "";
  toDate.value = "";
  minScore.value = "";
  riskLevel.value = "";
  contractStatus.value = "";
  faktTradeMethod.value = "";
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

// Export via standard unload mechanism
const exportMutation = useMutation({
  mutationFn: async () => {
    if (!userStore.user) throw new Error("not authenticated");
    const result = await api.createUnload({
      priority: "PRIORITY_HIGH",
      indicator: "INDICATOR_SUSPICIOUS_CONTRACTS",
      author: userStore.user.username,
      request: {
        page: 1,
        limit: 0,
        isFetchAll: true,
        searchText: {},
      },
    });
    return result;
  },
  onSuccess: async (data) => {
    await queryClient.invalidateQueries({
      queryKey: ["private", "unloads-bundle"],
    });
    await router.push({
      name: RouteName.Unloads,
      query: { unloadId: String(data.unloadId) },
    });
  },
});

const sortIcon = (field: string) => {
  if (sortBy.value !== field) return "↕";
  return sortOrder.value === "desc" ? "↓" : "↑";
};

const columns = computed<ColumnDef<SuspiciousContract>[]>(() => [
  {
    accessorKey: "contractNumber",
    size: 220,
    minSize: 200,
    maxSize: 260,
    header: () => "Номер договора",
    cell: ({ row }) => {
      const num = String(
        row.original.contractNumber || row.original.contractId,
      );

      return h(
        "a",
        {
          href: createContractURL(String(row.original.contractId)),
          target: "_blank",
          rel: "noopener noreferrer",
          class:
            "block w-full truncate font-mono text-xs text-primary underline-offset-4 hover:underline",
          title: num,
          onClick: (event: MouseEvent) => event.stopPropagation(),
        },
        num,
      );
    },
  },
  {
    accessorKey: "customerBin",
    size: 340,
    minSize: 300,
    maxSize: 440,
    header: () => "Заказчик",
    cell: ({ row }) => {
      const customerName = row.original.customerName || "Без названия";
      const customerBin = (row.original.customerBin || "").trim();
      const customerBinLabel = customerBin || "—";
      const title = `${customerName} · БИН ${customerBinLabel}`;

      if (customerBin) {
        return h(
          "a",
          {
            href: createCompanyIndicatorsURL(customerBin),
            class:
              "block w-full truncate text-primary underline-offset-4 hover:underline",
            title,
            onClick: (event: MouseEvent) => event.stopPropagation(),
          },
          `${customerName} (${customerBinLabel})`,
        );
      }

      return h(
        "span",
        {},
        h("span", { class: "block w-full truncate", title }, title),
      );
    },
  },
  {
    accessorKey: "supplierBin",
    size: 340,
    minSize: 300,
    maxSize: 440,
    header: () => "Поставщик",
    cell: ({ row }) => {
      const supplierName = row.original.supplierName || "Без названия";
      const supplierBin = (row.original.supplierBin || "").trim();
      const supplierBinLabel = supplierBin || "—";
      const title = `${supplierName} · БИН ${supplierBinLabel}`;

      if (supplierBin) {
        return h(
          "a",
          {
            href: createCompanyIndicatorsURL(supplierBin),
            class:
              "block w-full truncate text-primary underline-offset-4 hover:underline",
            title,
            onClick: (event: MouseEvent) => event.stopPropagation(),
          },
          `${supplierName} (${supplierBinLabel})`,
        );
      }

      return h(
        "span",
        {},
        h("span", { class: "block w-full truncate", title }, title),
      );
    },
  },
  {
    accessorKey: "contractSum",
    size: 150,
    minSize: 130,
    maxSize: 180,
    header: () =>
      h(
        Button,
        {
          variant: "ghost",
          class: "px-0 font-medium",
          onClick: () => toggleSort("contractSum"),
        },
        () => `Сумма ${sortIcon("contractSum")}`,
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "whitespace-nowrap" },
        `${formatCurrency(row.original.contractSum)} ₸`,
      ),
  },
  {
    accessorKey: "score",
    size: 130,
    minSize: 120,
    maxSize: 160,
    header: () =>
      h(
        Button,
        {
          variant: "ghost",
          class: "px-0 font-medium",
          onClick: () => toggleSort("score"),
        },
        () => `Балл ${sortIcon("score")}`,
      ),
    cell: ({ row }) => {
      const score = normalizeScore(row.original.score);

      return h("div", { class: "flex items-center gap-1.5" }, [
        h(Badge, { class: riskBadgeClass(score) }, () =>
          score === null ? "—" : score,
        ),
        h(
          "span",
          { class: "text-xs text-muted-foreground hidden md:block" },
          riskLabel(score),
        ),
      ]);
    },
  },
  {
    accessorKey: "topReasons",
    size: 320,
    minSize: 280,
    maxSize: 420,
    header: () => "Основные риски",
    cell: ({ row }) => {
      const reasons = row.original.topReasons || [];
      const first = reasons[0] || "—";
      const extra = reasons.length - 1;
      if (extra <= 0) {
        return h(
          "span",
          { class: "block truncate text-sm", title: first },
          first,
        );
      }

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
                        h(
                          "div",
                          {
                            class: "flex max-w-full items-center gap-1 text-sm",
                          },
                          [
                            h(
                              "span",
                              { class: "truncate", title: first },
                              first,
                            ),
                            h(
                              "span",
                              {
                                class: "shrink-0 text-xs text-muted-foreground",
                              },
                              `+${extra}`,
                            ),
                          ],
                        ),
                    },
                  ),
                  h(
                    TooltipContent,
                    { class: "max-w-xs" },
                    { default: () => reasons.join("\n") },
                  ),
                ],
              },
            ),
        },
      );
    },
  },
  {
    accessorKey: "lastUpdateDate",
    size: 140,
    minSize: 120,
    maxSize: 180,
    header: () =>
      h(
        Button,
        {
          variant: "ghost",
          class: "px-0 font-medium",
          onClick: () => toggleSort("lastUpdateDate"),
        },
        () => `Обновлено ${sortIcon("lastUpdateDate")}`,
      ),
    cell: ({ row }) =>
      h(
        "span",
        { class: "text-xs text-muted-foreground whitespace-nowrap" },
        formatRelativeTime(row.original.lastUpdateDate),
      ),
  },
]);
</script>

<template>
  <Page>
    <PageHeader>
      <div class="flex items-center gap-2">
        <ShieldAlert class="size-5 text-amber-600" />
        <PageTitle>Подозрительные договоры</PageTitle>
      </div>
    </PageHeader>

    <PageContent>
      <div class="space-y-4">
        <!-- Description block -->
        <div
          class="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800"
        >
          <p class="font-medium">Раздел превентивного контроля</p>
          <p class="mt-0.5 text-amber-700">
            Показывает закупки, по которым
            <strong>ещё не выбран победитель</strong>, но уже выявлены признаки
            риска. Данные обновляются каждые 12 часов.
          </p>
        </div>

        <!-- Staleness warning -->
        <div
          v-if="stale"
          class="flex items-center gap-2 rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-700"
        >
          <AlertTriangle class="size-4 shrink-0" />
          <span>
            Данные устарели.
            <template v-if="dataFreshness">
              Последний пересчёт: {{ formatRelativeTime(dataFreshness) }}.
            </template>
            Следующий пересчёт — автоматически.
          </span>
        </div>

        <!-- Freshness info (not stale) -->
        <div
          v-else-if="dataFreshness"
          class="flex items-center gap-2 text-xs text-muted-foreground"
        >
          <Clock class="size-3" />
          <span
            >Данные пересчитаны {{ formatRelativeTime(dataFreshness) }}</span
          >
        </div>

        <!-- Summary cards (only when data is loaded) -->
        <div v-if="rows.length" class="grid grid-cols-3 gap-3">
          <div class="rounded-lg border bg-card p-3 text-center shadow-sm">
            <div class="flex items-center justify-center gap-1 text-red-600">
              <AlertCircle class="size-4" />
              <span class="text-2xl font-bold">{{ highRiskCount }}</span>
            </div>
            <p class="mt-1 text-xs text-muted-foreground">Высокий риск (≥80)</p>
          </div>
          <div class="rounded-lg border bg-card p-3 text-center shadow-sm">
            <div class="flex items-center justify-center gap-1 text-amber-600">
              <AlertTriangle class="size-4" />
              <span class="text-2xl font-bold">{{ mediumRiskCount }}</span>
            </div>
            <p class="mt-1 text-xs text-muted-foreground">
              Средний риск (60–79)
            </p>
          </div>
          <div class="rounded-lg border bg-card p-3 text-center shadow-sm">
            <div class="flex items-center justify-center gap-1 text-blue-600">
              <TrendingUp class="size-4" />
              <span class="text-2xl font-bold">{{ avgScore ?? "—" }}</span>
            </div>
            <p class="mt-1 text-xs text-muted-foreground">
              Средний балл на странице
            </p>
          </div>
        </div>

        <!-- Filters -->
        <div class="rounded-lg border bg-card/50 p-4 shadow-sm">
          <p
            class="mb-3 text-xs font-semibold tracking-wide text-muted-foreground uppercase"
          >
            Фильтры
          </p>

          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
            <!-- Region -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">Регион</Label>
              <Select v-model="regionSelectValue">
                <SelectTrigger>
                  <SelectValue placeholder="Все регионы" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem :value="REGION_ALL_VALUE">Все регионы</SelectItem>
                  <SelectItem v-for="r in availableRegions" :key="r" :value="r">
                    {{ REGION_LABELS[r] }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <!-- Risk level -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">Уровень риска</Label>
              <Select v-model="riskSelectValue">
                <SelectTrigger>
                  <SelectValue placeholder="Любой" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem :value="RISK_ANY_VALUE">Любой</SelectItem>
                  <SelectItem value="high">
                    <span class="flex items-center gap-2">
                      <span class="size-2 rounded-full bg-red-500" />
                      Высокий (≥80)
                    </span>
                  </SelectItem>
                  <SelectItem value="medium">
                    <span class="flex items-center gap-2">
                      <span class="size-2 rounded-full bg-amber-500" />
                      Средний (60–79)
                    </span>
                  </SelectItem>
                  <SelectItem value="low">
                    <span class="flex items-center gap-2">
                      <span class="size-2 rounded-full bg-emerald-500" />
                      Низкий (&lt;60)
                    </span>
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <!-- Contract status -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">Статус договора</Label>
              <Select v-model="contractStatusSelectValue">
                <SelectTrigger>
                  <SelectValue placeholder="Все превентивные" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem :value="STATUS_ALL_VALUE">
                    Все превентивные
                  </SelectItem>
                  <SelectItem
                    v-for="status in CONTRACT_STATUS_OPTIONS"
                    :key="status.value"
                    :value="status.value"
                  >
                    {{ status.label }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <!-- Procurement method -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">Тип закупки</Label>
              <Select v-model="methodSelectValue">
                <SelectTrigger>
                  <SelectValue placeholder="Все типы" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem :value="METHOD_ALL_VALUE">Все типы</SelectItem>
                  <SelectItem
                    v-for="method in methodsQuery.data.value
                      ?.faktTradeMethods || []"
                    :key="method"
                    :value="method"
                  >
                    {{ method }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <!-- Min score -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">Минимальный балл</Label>
              <Input
                v-model="minScore"
                type="number"
                min="0"
                max="100"
                placeholder="0–100"
              />
            </div>

            <!-- Date from -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">Обновлено с</Label>
              <Input v-model="fromDate" type="date" />
            </div>

            <!-- Date to -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">Обновлено по</Label>
              <Input v-model="toDate" type="date" />
            </div>

            <!-- Customer BIN -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">БИН заказчика</Label>
              <Input
                v-model="customerBin"
                placeholder="Введите БИН"
                maxlength="12"
              />
            </div>

            <!-- Supplier BIN -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">БИН поставщика</Label>
              <Input
                v-model="supplierBin"
                placeholder="Введите БИН"
                maxlength="12"
              />
            </div>

            <!-- Page size -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">Записей на странице</Label>
              <Select v-model="pageSize">
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem :value="25">25</SelectItem>
                  <SelectItem :value="50">50</SelectItem>
                  <SelectItem :value="100">100</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          <!-- Quick presets + actions -->
          <div class="mt-3 flex flex-wrap items-center gap-2">
            <span class="text-xs text-muted-foreground">Быстро:</span>
            <Button
              :variant="highPresetActive ? 'default' : 'secondary'"
              size="sm"
              @click="applyPreset('high')"
            >
              Высокий риск
            </Button>
            <Button
              :variant="score80PresetActive ? 'default' : 'secondary'"
              size="sm"
              @click="applyPreset('score80')"
            >
              Балл ≥ 80
            </Button>
            <Button
              :variant="new24PresetActive ? 'default' : 'secondary'"
              size="sm"
              @click="applyPreset('new24')"
            >
              За последние 24ч
            </Button>

            <div class="ml-auto flex items-center gap-2">
              <Button
                v-if="hasActiveFilters"
                variant="ghost"
                size="sm"
                @click="clearFilters"
              >
                Сбросить
              </Button>

              <Button
                variant="outline"
                size="icon"
                :title="
                  copied ? 'Скопировано' : 'Копировать ссылку с фильтрами'
                "
                @click="copyLink"
              >
                <Check v-if="copied" class="size-4 text-green-600" />
                <Link2 v-else class="size-4" />
              </Button>

              <!-- Export via standard unload queue -->
              <Button
                v-if="canExport"
                size="sm"
                :disabled="exportMutation.isPending.value"
                @click="exportMutation.mutate()"
              >
                <Loader2
                  v-if="exportMutation.isPending.value"
                  class="mr-2 size-4 animate-spin"
                />
                <FileDown v-else class="mr-2 size-4" />
                Запросить выгрузку
              </Button>
            </div>
          </div>

          <p
            v-if="exportMutation.isError.value"
            class="mt-2 text-xs text-destructive"
          >
            Не удалось создать выгрузку. Попробуйте ещё раз.
          </p>
        </div>

        <!-- Table -->
        <DataTable
          :columns="columns"
          :data="rows"
          :disabled="listQuery.isFetching.value"
          :on-row-click="openContract"
          table-class="min-w-[1630px]"
        />

        <!-- Pagination -->
        <div class="flex items-center justify-between">
          <p class="text-sm text-muted-foreground">
            {{ total.toLocaleString("ru-RU") }} записей · страница {{ page }} из
            {{ totalPages }}
            <template v-if="listQuery.isFetching.value">
              <Loader2 class="ml-1 inline size-3 animate-spin" />
            </template>
          </p>
          <div class="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              :disabled="page <= 1 || listQuery.isFetching.value"
              @click="page -= 1"
            >
              Назад
            </Button>
            <Button
              variant="outline"
              size="sm"
              :disabled="page >= totalPages || listQuery.isFetching.value"
              @click="page += 1"
            >
              Далее
            </Button>
          </div>
        </div>

        <!-- Empty state -->
        <div
          v-if="
            !listQuery.isFetching.value &&
            !rows.length &&
            !listQuery.error.value
          "
          class="flex flex-col items-center gap-2 py-12 text-muted-foreground"
        >
          <CheckCircle2 class="size-10 text-emerald-500" />
          <p class="text-sm font-medium">Подозрительных договоров не найдено</p>
          <p class="text-xs">
            По текущим фильтрам нет закупок с повышенным риском.
          </p>
        </div>
      </div>
    </PageContent>

    <SuspiciousContractDrawer
      v-model:open="drawerOpen"
      :contract="selectedContract"
    />
  </Page>
</template>
