<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery, keepPreviousData, useMutation } from "@tanstack/vue-query";
import { useRouteQuery } from "@vueuse/router";
import { useDebounce } from "@vueuse/core";
import { useRouter } from "vue-router";
import {
  FileWarning,
  TrendingDown,
  ArrowDownUp,
  Users,
  AlertTriangle,
  UserCheck,
  CircleDollarSign,
  Scissors,
  Building2,
  ChevronRight,
  Check,
  Copy,
  Eye,
  Download,
  Loader2,
} from "lucide-vue-next";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { Card, CardContent, CardHeader, CardTitle } from "@/shared/ui/card";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/shared/ui/tooltip";
import { api, type SortIndicator } from "@/shared/api";
import { getLastUpdated } from "@/shared/lib/last-updated";
import { TablePagination, TableWrapper } from "@/entities/indicator";

const INDICATOR_CONFIG = {
  contractSumIncrease: {
    key: "contractSumIncrease" as const,
    label: "Увеличение суммы",
    icon: ArrowDownUp,
    color: "text-blue-500",
    bgColor: "bg-blue-500/10",
    apiValue: "SORT_INDICATOR_CONTRACT_SUM_INCREASE" as SortIndicator,
  },
  partnershipIntensity: {
    key: "partnershipIntensity" as const,
    label: "Интенс. партнерства",
    icon: Users,
    color: "text-purple-500",
    bgColor: "bg-purple-500/10",
    apiValue: "SORT_INDICATOR_PARTNERSHIP_INTENSITY" as SortIndicator,
  },
  acceleratedPayments: {
    key: "acceleratedPayments" as const,
    label: "Ускор. согласование",
    icon: AlertTriangle,
    color: "text-amber-500",
    bgColor: "bg-amber-500/10",
    apiValue: "SORT_INDICATOR_ACCELERATED_PAYMENTS" as SortIndicator,
  },
  superDumping: {
    key: "superDumping" as const,
    label: "Сверх демпинг",
    icon: TrendingDown,
    color: "text-red-500",
    bgColor: "bg-red-500/10",
    apiValue: "SORT_INDICATOR_SUPER_DUMPING" as SortIndicator,
  },
  minimalDumping: {
    key: "minimalDumping" as const,
    label: "Мин. демпинг",
    icon: FileWarning,
    color: "text-orange-500",
    bgColor: "bg-orange-500/10",
    apiValue: "SORT_INDICATOR_MINIMAL_DUMPING" as SortIndicator,
  },
  jointBidders: {
    key: "jointBidders" as const,
    label: "Совм. участие",
    icon: UserCheck,
    color: "text-green-500",
    bgColor: "bg-green-500/10",
    apiValue: "SORT_INDICATOR_JOINT_BIDDERS" as SortIndicator,
  },
  anomalousPrices: {
    key: "anomalousPrices" as const,
    label: "Аномальные суммы",
    icon: CircleDollarSign,
    color: "text-pink-500",
    bgColor: "bg-pink-500/10",
    apiValue: "SORT_INDICATOR_ANOMALOUS_PRICES" as SortIndicator,
  },
  contractFragmentation: {
    key: "contractFragmentation" as const,
    label: "Фрагментация",
    icon: Scissors,
    color: "text-cyan-500",
    bgColor: "bg-cyan-500/10",
    apiValue: "SORT_INDICATOR_CONTRACT_FRAGMENTATION" as SortIndicator,
  },
} as const;

type IndicatorKey = keyof typeof INDICATOR_CONFIG;

const query = useRouteQuery<string>("query", "");
const page = useRouteQuery<number>("page", 1, { transform: Number });

const debouncedQuery = useDebounce(
  computed(() => (query.value || "").trim()),
  500,
);

// Query is valid if empty (show all) or has at least 2 chars
const isQueryValid = computed(
  () => debouncedQuery.value.length === 0 || debouncedQuery.value.length >= 2,
);
const hasAnyInput = computed(() => (query.value || "").trim().length > 0);

watch(
  () => query.value,
  (newVal, oldVal) => {
    if ((newVal || "").trim() !== (oldVal || "").trim()) {
      page.value = 1;
    }
  },
);

// Indicator filter state - all enabled by default
const enabledIndicators = ref<Set<IndicatorKey>>(
  new Set(Object.keys(INDICATOR_CONFIG) as IndicatorKey[]),
);

function toggleIndicator(key: IndicatorKey) {
  if (enabledIndicators.value.has(key)) {
    enabledIndicators.value.delete(key);
  } else {
    enabledIndicators.value.add(key);
  }
  enabledIndicators.value = new Set(enabledIndicators.value);
  page.value = 1;
}

function selectAllIndicators() {
  enabledIndicators.value = new Set(
    Object.keys(INDICATOR_CONFIG) as IndicatorKey[],
  );
  page.value = 1;
}

function deselectAllIndicators() {
  enabledIndicators.value = new Set();
  page.value = 1;
}

const excludedIndicators = computed<SortIndicator[]>(() => {
  const excluded: SortIndicator[] = [];
  for (const [key, config] of Object.entries(INDICATOR_CONFIG)) {
    if (!enabledIndicators.value.has(key as IndicatorKey)) {
      excluded.push(config.apiValue);
    }
  }
  return excluded;
});

const selectedIndicators = computed<SortIndicator[]>(() => {
  const selected: SortIndicator[] = [];
  for (const [key, config] of Object.entries(INDICATOR_CONFIG)) {
    if (enabledIndicators.value.has(key as IndicatorKey)) {
      selected.push(config.apiValue);
    }
  }

  return selected;
});

// Enable query when: (empty OR valid search) AND at least one indicator selected
const queryEnabled = computed(
  () => isQueryValid.value && enabledIndicators.value.size > 0,
);

const cacheConfig = { staleTime: 2 * 60 * 1000, gcTime: 10 * 60 * 1000 };

const { data, isFetching, isPending } = useQuery({
  queryKey: computed(() => [
    "private",
    "company_search",
    debouncedQuery.value,
    page.value,
    [...enabledIndicators.value].sort().join(","),
  ]),
  enabled: queryEnabled,
  queryFn: () =>
    api.searchCompanies({
      query: debouncedQuery.value,
      "pagination.page": page.value,
      "pagination.limit": 20,
      excludedIndicators: excludedIndicators.value,
    }),
  placeholderData: keepPreviousData,
  ...cacheConfig,
});

const companies = computed(() => data.value?.companies || []);
const pageInfo = computed(() => data.value?.page);

function copyBin(bin: string) {
  navigator.clipboard.writeText(bin);
}

const activeReportBin = ref<string | null>(null);

const { mutate: createCompanyReport } = useMutation({
  mutationFn: async (bin: string) => {
    activeReportBin.value = bin;
    return api.createCompanyReport(bin, selectedIndicators.value);
  },
  onSuccess: async (data) => {
    await startDownloadFromURL(data.url);
  },
  onSettled: () => {
    activeReportBin.value = null;
  },
});

async function startDownloadFromURL(url: string) {
  const response = await fetch(url);
  if (!response.ok) {
    throw new Error("Не удалось скачать файл отчета");
  }

  const blob = await response.blob();
  const objectURL = URL.createObjectURL(blob);

  const pathname = new URL(url).pathname;
  const fallbackName = "company-report.docx";
  const fileName = pathname.split("/").pop() || fallbackName;

  const link = document.createElement("a");
  link.href = objectURL;
  link.download = fileName;
  link.rel = "noopener noreferrer";
  link.click();

  URL.revokeObjectURL(objectURL);
}

const expandedRows = ref<Set<number>>(new Set());

function toggleRow(index: number) {
  if (expandedRows.value.has(index)) {
    expandedRows.value.delete(index);
  } else {
    expandedRows.value.add(index);
  }
  expandedRows.value = new Set(expandedRows.value);
}

const router = useRouter();

function openCompanyModal(company: (typeof companies.value)[number]) {
  const bin = company.company?.bin || "";
  if (bin) {
    router.push({
      path: "/indicators/COMPANY_INDICATORS",
      query: { bin },
    });
  }
}

function getIndicatorCount(
  indicatorCounts: (typeof companies.value)[number]["indicatorCounts"],
  key: IndicatorKey,
): number {
  return (indicatorCounts?.[key] as number) || 0;
}
</script>

<template>
  <div class="space-y-4">
    <!-- Description -->
    <Card>
      <CardContent class="py-4">
        <p class="text-sm text-muted-foreground">
          Топ компаний по количеству индикаторов. Используйте поиск по БИН
          (префикс) или наименованию для фильтрации.
        </p>
      </CardContent>
    </Card>

    <!-- Indicator Filter -->
    <Card>
      <CardHeader class="py-3">
        <div class="flex items-center justify-between">
          <CardTitle class="text-sm font-medium">
            Фильтр по индикаторам
          </CardTitle>
          <div class="flex gap-2">
            <Button variant="ghost" size="sm" @click="selectAllIndicators">
              Выбрать все
            </Button>
            <Button variant="ghost" size="sm" @click="deselectAllIndicators">
              Снять все
            </Button>
          </div>
        </div>
      </CardHeader>
      <CardContent class="pb-3">
        <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
          <TooltipProvider v-for="(config, key) in INDICATOR_CONFIG" :key="key">
            <Tooltip>
              <TooltipTrigger as-child>
                <button
                  :class="[
                    'flex items-center gap-2 rounded-md border px-3 py-2 text-sm transition-colors',
                    enabledIndicators.has(key as IndicatorKey)
                      ? `${config.bgColor} border-transparent`
                      : 'border-muted bg-muted/30 opacity-50',
                  ]"
                  @click="toggleIndicator(key as IndicatorKey)"
                >
                  <div
                    :class="[
                      'flex h-4 w-4 shrink-0 items-center justify-center rounded-[4px] border transition-colors',
                      enabledIndicators.has(key as IndicatorKey)
                        ? 'border-primary bg-primary text-primary-foreground'
                        : 'border-input bg-background',
                    ]"
                  >
                    <Check
                      v-if="enabledIndicators.has(key as IndicatorKey)"
                      class="h-3 w-3"
                    />
                  </div>
                  <component
                    :is="config.icon"
                    :class="['h-4 w-4', config.color]"
                  />
                  <span class="truncate">{{ config.label }}</span>
                </button>
              </TooltipTrigger>
              <TooltipContent>
                {{ config.label }}
              </TooltipContent>
            </Tooltip>
          </TooltipProvider>
        </div>
      </CardContent>
    </Card>

    <!-- Table Wrapper with Search -->
    <TableWrapper
      :is-pending="queryEnabled && isPending"
      :is-fetching="isFetching"
      :last-updated="getLastUpdated(data)"
    >
      <template #search>
        <div class="flex flex-wrap items-center gap-2">
          <input
            v-model="query"
            class="h-9 w-full min-w-40 flex-1 rounded-md border bg-background px-3 text-sm sm:w-80"
            placeholder="БИН или наименование компании..."
            autocomplete="off"
          />
          <span
            v-if="isFetching && !isPending"
            class="text-xs text-muted-foreground"
          >
            Загрузка...
          </span>
          <span
            v-else-if="hasAnyInput && !isQueryValid"
            class="text-xs text-muted-foreground"
          >
            Введите минимум 2 символа
          </span>
        </div>
      </template>

      <template #default>
        <div
          v-if="hasAnyInput && !isQueryValid"
          class="py-12 text-center text-muted-foreground"
        >
          <AlertTriangle class="mx-auto mb-4 h-12 w-12 opacity-50" />
          <p>Введите минимум 2 символа для поиска</p>
        </div>

        <div
          v-else-if="enabledIndicators.size === 0"
          class="py-12 text-center text-muted-foreground"
        >
          <AlertTriangle class="mx-auto mb-4 h-12 w-12 opacity-50" />
          <p>Выберите хотя бы один индикатор</p>
        </div>

        <div
          v-else-if="companies.length === 0 && !isFetching"
          class="py-12 text-center text-muted-foreground"
        >
          <Building2 class="mx-auto mb-4 h-12 w-12 opacity-50" />
          <p>Компании не найдены</p>
        </div>

        <div v-else class="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead class="w-12" />
                <TableHead>Компания</TableHead>
                <TableHead class="w-32 text-center">БИН</TableHead>
                <TableHead class="w-24 text-center">Всего</TableHead>
                <TableHead class="w-24 text-center">Действия</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <template v-for="(company, index) in companies" :key="index">
                <TableRow
                  class="cursor-pointer hover:bg-muted/50"
                  @click="toggleRow(index)"
                >
                  <TableCell class="w-12">
                    <ChevronRight
                      :class="[
                        'h-4 w-4 transition-transform',
                        expandedRows.has(index) && 'rotate-90',
                      ]"
                    />
                  </TableCell>
                  <TableCell>
                    <div class="flex flex-col gap-1">
                      <span class="font-medium">{{
                        company.company?.name
                      }}</span>
                      <span
                        v-if="
                          company.company?.fullName &&
                          company.company.fullName !== company.company.name
                        "
                        class="text-sm text-muted-foreground"
                      >
                        {{ company.company.fullName }}
                      </span>
                    </div>
                  </TableCell>
                  <TableCell class="text-center font-mono text-sm">
                    {{ company.company?.bin }}
                  </TableCell>
                  <TableCell class="text-center">
                    <Badge variant="secondary" class="text-base font-semibold">
                      {{ company.totalIndicatorCount }}
                    </Badge>
                  </TableCell>
                  <TableCell class="text-center">
                    <div class="flex items-center justify-center gap-1">
                      <TooltipProvider>
                        <Tooltip>
                          <TooltipTrigger as-child>
                            <Button
                              variant="ghost"
                              size="icon"
                              @click.stop="openCompanyModal(company)"
                            >
                              <Eye class="h-4 w-4" />
                            </Button>
                          </TooltipTrigger>
                          <TooltipContent>
                            Подробнее об индикаторах
                          </TooltipContent>
                        </Tooltip>
                      </TooltipProvider>
                      <TooltipProvider>
                        <Tooltip>
                          <TooltipTrigger as-child>
                            <Button
                              variant="ghost"
                              size="icon"
                              :disabled="
                                !company.company?.bin ||
                                activeReportBin === company.company?.bin
                              "
                              @click.stop="
                                company.company?.bin &&
                                createCompanyReport(company.company.bin)
                              "
                            >
                              <Loader2
                                v-if="activeReportBin === company.company?.bin"
                                class="h-4 w-4 animate-spin"
                              />
                              <Download v-else class="h-4 w-4" />
                            </Button>
                          </TooltipTrigger>
                          <TooltipContent>
                            Сформировать и скачать DOCX-отчет
                          </TooltipContent>
                        </Tooltip>
                      </TooltipProvider>
                      <TooltipProvider>
                        <Tooltip>
                          <TooltipTrigger as-child>
                            <Button
                              variant="ghost"
                              size="icon"
                              @click.stop="copyBin(company.company?.bin || '')"
                            >
                              <Copy class="h-4 w-4" />
                            </Button>
                          </TooltipTrigger>
                          <TooltipContent> Скопировать БИН </TooltipContent>
                        </Tooltip>
                      </TooltipProvider>
                    </div>
                  </TableCell>
                </TableRow>
                <TableRow v-if="expandedRows.has(index)">
                  <TableCell colspan="5" class="bg-muted/30 p-4">
                    <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
                      <template
                        v-for="(config, key) in INDICATOR_CONFIG"
                        :key="key"
                      >
                        <div
                          v-if="enabledIndicators.has(key as IndicatorKey)"
                          :class="[
                            'flex items-center gap-2 rounded-md px-3 py-2',
                            config.bgColor,
                          ]"
                        >
                          <component
                            :is="config.icon"
                            :class="['h-4 w-4', config.color]"
                          />
                          <span class="text-sm">{{ config.label }}</span>
                          <Badge variant="secondary" class="ml-auto">
                            {{
                              getIndicatorCount(
                                company.indicatorCounts,
                                key as IndicatorKey,
                              )
                            }}
                          </Badge>
                        </div>
                      </template>
                    </div>
                  </TableCell>
                </TableRow>
              </template>
            </TableBody>
          </Table>
        </div>
      </template>

      <template #pagination>
        <TablePagination v-model="page" :total="pageInfo?.totalPages" />
      </template>
    </TableWrapper>
  </div>
</template>
