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
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/router/pages";
import SuspiciousContractDrawer from "./ui/SuspiciousContractDrawer.vue";

type SuspiciousContract =
  components["schemas"]["suspicious_contracts.v1.SuspiciousContract"];

type Region =
  | "REGION_UNSPECIFIED"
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

const REGION_IDS: Record<Region, number> = {
  REGION_UNSPECIFIED: 0,
  REGION_ASTANA: 1,
  REGION_ALMATY: 2,
  REGION_SHYMKENT: 3,
  REGION_ABAI: 4,
  REGION_AKMOLA: 5,
  REGION_AKTOBE: 6,
  REGION_ALMATY_REGION: 7,
  REGION_ATYRAU: 8,
  REGION_EAST_KAZAKHSTAN: 9,
  REGION_ZHAMBYL: 10,
  REGION_JETISU: 11,
  REGION_WEST_KAZAKHSTAN: 12,
  REGION_KARAGANDA: 13,
  REGION_KOSTANAY: 14,
  REGION_KYZYLORDA: 15,
  REGION_MANGYSTAU: 16,
  REGION_PAVLODAR: 17,
  REGION_NORTH_KAZAKHSTAN: 18,
  REGION_TURKESTAN: 19,
  REGION_ULYTAU: 20,
};

const REGION_LABELS: Record<Region, string> = {
  REGION_UNSPECIFIED: "Все регионы",
  REGION_ASTANA: "г. Астана",
  REGION_ALMATY: "г. Алматы",
  REGION_SHYMKENT: "г. Шымкент",
  REGION_ABAI: "Область Абай",
  REGION_AKMOLA: "Акмолинская область",
  REGION_AKTOBE: "Актюбинская область",
  REGION_ALMATY_REGION: "Алматинская область",
  REGION_ATYRAU: "Атырауская область",
  REGION_EAST_KAZAKHSTAN: "ВКО",
  REGION_ZHAMBYL: "Жамбылская область",
  REGION_JETISU: "Жетісу",
  REGION_WEST_KAZAKHSTAN: "ЗКО",
  REGION_KARAGANDA: "Карагандинская область",
  REGION_KOSTANAY: "Костанайская область",
  REGION_KYZYLORDA: "Кызылординская область",
  REGION_MANGYSTAU: "Мангистауская область",
  REGION_PAVLODAR: "Павлодарская область",
  REGION_NORTH_KAZAKHSTAN: "СКО",
  REGION_TURKESTAN: "Туркестанская область",
  REGION_ULYTAU: "Ұлытау",
};

const { canExport } = useRoles();
const userStore = useUserStore();
const router = useRouter();
const queryClient = useQueryClient();

// User's allowed regions from their JWT profile
const userRegions = computed(() => (userStore.user?.regions ?? []) as Region[]);
const availableRegions = computed<Region[]>(() => {
  if (userRegions.value.length === 0) {
    return Object.keys(REGION_IDS) as Region[];
  }
  return userRegions.value;
});

// URL-synced filter state
const page = useRouteQuery<number>("page", 1, { transform: Number });
const pageSize = useRouteQuery<number>("pageSize", 50, { transform: Number });
const regionKey = useRouteQuery<string>("region", "");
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

// Convert region key to numeric ID for API
const regionIdParam = computed<number | undefined>(() => {
  if (!regionKey.value) return undefined;
  const id = REGION_IDS[regionKey.value as Region];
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
    !!customerBin.value ||
    !!supplierBin.value,
);

// Summary stats
const highRiskCount = computed(
  () => rows.value.filter((r) => r.score >= 80).length,
);
const mediumRiskCount = computed(
  () => rows.value.filter((r) => r.score >= 60 && r.score < 80).length,
);
const avgScore = computed(() => {
  if (!rows.value.length) return 0;
  return Math.round(
    rows.value.reduce((sum, r) => sum + r.score, 0) / rows.value.length,
  );
});

watch(
  () => [
    pageSize.value,
    regionKey.value,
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

function riskBadgeClass(score: number) {
  if (score >= 80) return "bg-red-100 text-red-700 hover:bg-red-100";
  if (score >= 60) return "bg-amber-100 text-amber-700 hover:bg-amber-100";
  return "bg-emerald-100 text-emerald-700 hover:bg-emerald-100";
}

function riskLabel(score: number) {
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
    header: () => "Номер договора",
    cell: ({ row }) => {
      const num = String(
        row.original.contractNumber || row.original.contractId,
      );
      if (num.length <= 18) return num;
      const short = `${num.slice(0, 18)}…`;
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
                        h("span", { class: "font-mono text-xs" }, short),
                    },
                  ),
                  h(TooltipContent, {}, { default: () => num }),
                ],
              },
            ),
        },
      );
    },
  },
  {
    accessorKey: "customerBin",
    header: () => "БИН заказчика",
    cell: ({ row }) =>
      h("span", { class: "font-mono text-xs" }, row.original.customerBin),
  },
  {
    accessorKey: "supplierBin",
    header: () => "БИН поставщика",
    cell: ({ row }) =>
      h("span", { class: "font-mono text-xs" }, row.original.supplierBin),
  },
  {
    accessorKey: "contractSum",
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
    cell: ({ row }) =>
      h("div", { class: "flex items-center gap-1.5" }, [
        h(
          Badge,
          { class: riskBadgeClass(row.original.score) },
          () => row.original.score,
        ),
        h(
          "span",
          { class: "text-xs text-muted-foreground hidden md:block" },
          riskLabel(row.original.score),
        ),
      ]),
  },
  {
    accessorKey: "topReasons",
    header: () => "Основные риски",
    cell: ({ row }) => {
      const reasons = row.original.topReasons || [];
      const first = reasons[0] || "—";
      const extra = reasons.length - 1;
      if (extra <= 0) return h("span", { class: "text-sm" }, first);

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
                        h("div", { class: "text-sm" }, [
                          first,
                          h(
                            "span",
                            { class: "ml-1 text-xs text-muted-foreground" },
                            `+${extra}`,
                          ),
                        ]),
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
              <span class="text-2xl font-bold">{{ avgScore }}</span>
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
              <Select v-model="regionKey">
                <SelectTrigger>
                  <SelectValue placeholder="Все регионы" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">Все регионы</SelectItem>
                  <SelectItem v-for="r in availableRegions" :key="r" :value="r">
                    {{ REGION_LABELS[r] }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <!-- Risk level -->
            <div class="flex flex-col gap-1">
              <Label class="text-xs">Уровень риска</Label>
              <Select v-model="riskLevel">
                <SelectTrigger>
                  <SelectValue placeholder="Любой" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">Любой</SelectItem>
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
