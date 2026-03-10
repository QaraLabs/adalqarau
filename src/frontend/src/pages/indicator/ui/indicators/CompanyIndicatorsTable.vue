<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery, keepPreviousData } from "@tanstack/vue-query";
import { useRouteQuery } from "@vueuse/router";
import { useDebounce } from "@vueuse/core";
import {
  FileWarning,
  TrendingDown,
  ArrowDownUp,
  Users,
  AlertTriangle,
  UserCheck,
  Building2,
  ExternalLink,
  ShieldAlert,
  X,
  CircleDollarSign,
  Scissors,
} from "lucide-vue-next";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { Card, CardContent } from "@/shared/ui/card";
import { Skeleton } from "@/shared/ui/skeleton";
import { Badge } from "@/shared/ui/badge";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/shared/ui/tooltip";
import { api, type SortIndicator } from "@/shared/api";
import type { components } from "@/shared/api/schema";
import { SORT_INDICATOR_LABEL } from "@/shared/lib/bindings";
import {
  formatCurrency,
  formatDate,
  formatPercent,
} from "@/shared/lib/formatters";
import { createContractURL } from "@/shared/lib/goszakup";
import { getLastUpdated } from "@/shared/lib/last-updated";
import {
  TablePagination,
  TableWrapper,
  YearPicker,
} from "@/entities/indicator";

const ROLE_LABEL: Record<string, string> = {
  COMPANY_ROLE_CUSTOMER: "Заказчик",
  COMPANY_ROLE_SUPPLIER: "Исполнитель",
  COMPANY_ROLE_TENDER_PARTICIPANT: "Участник тендера",
  COMPANY_ROLE_UNSPECIFIED: "-",
};

type SuspiciousContract =
  components["schemas"]["suspicious_contracts.v1.SuspiciousContract"];

type SuspiciousContractEntry = {
  contract: SuspiciousContract;
  isCustomer: boolean;
  isSupplier: boolean;
};

const suspiciousContractsPreviewLimit = 20;

function getSuspiciousDateBounds(selectedYear: string): {
  fromDate?: string;
  toDate?: string;
} {
  if (!selectedYear) return {};

  const parsedYear = Number(selectedYear);
  if (!Number.isInteger(parsedYear) || parsedYear <= 0) {
    return {};
  }

  return {
    fromDate: `${parsedYear}-01-01`,
    toDate: `${parsedYear}-12-31`,
  };
}

function toTimestamp(value: string | null | undefined): number {
  if (!value) return 0;

  const timestamp = Date.parse(value);
  return Number.isFinite(timestamp) ? timestamp : 0;
}

function formatSuspiciousRole(entry: SuspiciousContractEntry): string {
  if (entry.isCustomer && entry.isSupplier) {
    return "Заказчик и поставщик";
  }
  if (entry.isCustomer) {
    return "Заказчик";
  }
  if (entry.isSupplier) {
    return "Поставщик";
  }

  return "-";
}

// Map indicator type to route param and search type
const INDICATOR_ROUTE_MAP: Record<
  string,
  { route: string; searchType: string }
> = {
  SORT_INDICATOR_CONTRACT_SUM_INCREASE: {
    route: "CONTRACT_DIFF",
    searchType: "id",
  },
  SORT_INDICATOR_SUPER_DUMPING: {
    route: "DUMPING_CONTRACT",
    searchType: "id",
  },
  SORT_INDICATOR_MINIMAL_DUMPING: {
    route: "MINIMAL_DUMPING_CONTRACT",
    searchType: "id",
  },
  SORT_INDICATOR_PARTNERSHIP_INTENSITY: {
    route: "CUSTOMER_SUPPLIER_PAIR",
    searchType: "id",
  },
  SORT_INDICATOR_ACCELERATED_PAYMENTS: {
    route: "PROBLEMATIC_CONTRACT",
    searchType: "id",
  },
  SORT_INDICATOR_JOINT_BIDDERS: {
    route: "FREQUENT_COBIDDERS",
    searchType: "id",
  },
  SORT_INDICATOR_ANOMALOUS_PRICES: {
    route: "ANOMALOUS_PRICES",
    searchType: "id",
  },
  SORT_INDICATOR_CONTRACT_FRAGMENTATION: {
    route: "CONTRACT_FRAGMENTATION",
    searchType: "id",
  },
};

// Map summary card key to SortIndicator API value
const CARD_KEY_TO_INDICATOR: Record<string, SortIndicator> = {
  contract_diff: "SORT_INDICATOR_CONTRACT_SUM_INCREASE",
  problematic: "SORT_INDICATOR_ACCELERATED_PAYMENTS",
  customer_supplier: "SORT_INDICATOR_PARTNERSHIP_INTENSITY",
  dumping: "SORT_INDICATOR_SUPER_DUMPING",
  minimal_dumping: "SORT_INDICATOR_MINIMAL_DUMPING",
  frequent_cobidders: "SORT_INDICATOR_JOINT_BIDDERS",
  anomalous_prices: "SORT_INDICATOR_ANOMALOUS_PRICES",
  contract_fragmentation: "SORT_INDICATOR_CONTRACT_FRAGMENTATION",
};

function getIndicatorLabel(indicatorType: string): string {
  return (
    SORT_INDICATOR_LABEL[indicatorType as keyof typeof SORT_INDICATOR_LABEL] ||
    indicatorType
  );
}

function buildIndicatorRoute(indicatorType: string, id: number | string) {
  const mapping = INDICATOR_ROUTE_MAP[indicatorType];
  if (!mapping) return null;

  // Ensure ID is properly converted to string and not empty
  const searchId = String(id).trim();
  if (!searchId) return null;

  // Build URL string directly to ensure query params are included
  const params = new URLSearchParams({
    search: searchId,
    searchType: mapping.searchType,
  });

  return `/indicators/${mapping.route}?${params.toString()}`;
}

const bin = useRouteQuery<string>("bin", "");
const page = useRouteQuery<number>("page", 1, { transform: Number });
const year = useRouteQuery<string>("year", "");

// Selected indicator filter (clickable cards)
const selectedIndicatorKey = ref<string | null>(null);

const selectedIndicatorType = computed<SortIndicator | undefined>(() => {
  if (!selectedIndicatorKey.value) return undefined;
  return CARD_KEY_TO_INDICATOR[selectedIndicatorKey.value];
});

function toggleIndicatorFilter(key: string) {
  if (!(key in CARD_KEY_TO_INDICATOR)) return;

  if (selectedIndicatorKey.value === key) {
    selectedIndicatorKey.value = null;
  } else {
    selectedIndicatorKey.value = key;
  }
  page.value = 1;
}

function clearIndicatorFilter() {
  selectedIndicatorKey.value = null;
  page.value = 1;
}

const debouncedBin = useDebounce(
  computed(() => (bin.value || "").trim()),
  500,
);

const isBinValid = computed(() => /^\d{12}$/.test(debouncedBin.value));
const hasAnyBinInput = computed(() => (bin.value || "").trim().length > 0);

watch(
  () => bin.value,
  (newVal, oldVal) => {
    if ((newVal || "").trim() !== (oldVal || "").trim()) {
      page.value = 1;
      selectedIndicatorKey.value = null;
    }
  },
);

watch(
  () => year.value,
  (newVal, oldVal) => {
    if (newVal !== oldVal) {
      page.value = 1;
    }
  },
);

const queryEnabled = computed(() => isBinValid.value);

// Cache config - 2 minutes stale time, 10 minutes gc time
const cacheConfig = { staleTime: 2 * 60 * 1000, gcTime: 10 * 60 * 1000 };

// Main data query
const { data, isFetching, isPending } = useQuery({
  queryKey: computed(() => [
    "private",
    "company_indicators",
    debouncedBin.value,
    page.value,
    year.value,
    selectedIndicatorType.value,
  ]),
  enabled: queryEnabled,
  queryFn: () =>
    api.getCompanyIndicators(
      { bin: debouncedBin.value },
      {
        "pagination.page": page.value,
        year: year.value ? parseInt(year.value) : undefined,
        indicatorType: selectedIndicatorType.value,
      },
    ),
  placeholderData: keepPreviousData,
  ...cacheConfig,
});

// Summary query
const { data: summaryData, isPending: isSummaryPending } = useQuery({
  queryKey: computed(() => [
    "private",
    "company_indicators_summary",
    debouncedBin.value,
    year.value,
  ]),
  enabled: queryEnabled,
  queryFn: () =>
    api.getCompanyIndicatorsSummary(
      { bin: debouncedBin.value },
      { year: year.value ? parseInt(year.value) : undefined },
    ),
  ...cacheConfig,
});

const { data: suspiciousData, isPending: isSuspiciousPending } = useQuery({
  queryKey: computed(() => [
    "private",
    "company_indicators_suspicious_contracts",
    debouncedBin.value,
    year.value,
  ]),
  enabled: queryEnabled,
  queryFn: async () => {
    const dateBounds = getSuspiciousDateBounds(year.value);
    const commonParams = {
      page: 1,
      pageSize: 50,
      sortBy: "lastUpdateDate" as const,
      sortOrder: "desc" as const,
      ...dateBounds,
    };

    const [customerResult, supplierResult] = await Promise.all([
      api.getSuspiciousContracts({
        ...commonParams,
        customerBin: debouncedBin.value,
      }),
      api.getSuspiciousContracts({
        ...commonParams,
        supplierBin: debouncedBin.value,
      }),
    ]);

    const merged = new Map<string, SuspiciousContractEntry>();

    const appendContracts = (
      contracts: SuspiciousContract[] | undefined,
      role: "customer" | "supplier",
    ) => {
      if (!contracts) return;

      for (const contract of contracts) {
        const contractKey = String(contract.contractId);
        const existing = merged.get(contractKey) ?? {
          contract,
          isCustomer: false,
          isSupplier: false,
        };

        existing.contract = contract;
        if (role === "customer") {
          existing.isCustomer = true;
        } else {
          existing.isSupplier = true;
        }

        merged.set(contractKey, existing);
      }
    };

    appendContracts(customerResult.items, "customer");
    appendContracts(supplierResult.items, "supplier");

    const items = Array.from(merged.values())
      .sort(
        (left, right) =>
          toTimestamp(right.contract.lastUpdateDate) -
          toTimestamp(left.contract.lastUpdateDate),
      )
      .slice(0, suspiciousContractsPreviewLimit);

    return {
      total:
        Number(customerResult.meta?.total || 0) +
        Number(supplierResult.meta?.total || 0),
      items,
    };
  },
  ...cacheConfig,
});

const suspiciousContracts = computed(() => suspiciousData.value?.items || []);
const suspiciousContractsTotal = computed(
  () => suspiciousData.value?.total || 0,
);

const totalRecords = computed(
  () =>
    (summaryData.value?.summary?.totalCount || 0) +
    suspiciousContractsTotal.value,
);

// Format count with yearly in parentheses
function formatCountWithYearly(allTime: number, yearly: number): string {
  return `${allTime} (${yearly})`;
}

// Format joint bidders with breakdown: X/Y (A/B)
// X = pairs all-time, Y = triples all-time, A = pairs yearly, B = triples yearly
function formatJointBidders(
  pairs: number,
  triples: number,
  pairsYearly: number,
  triplesYearly: number,
): string {
  return `${pairs}/${triples} (${pairsYearly}/${triplesYearly})`;
}

// Summary cards config
const allSummaryCards = computed(() => {
  const summary = summaryData.value?.summary;

  // Build tooltip for Partnership Intensity: X (Y) -> "За все время: X, По годам: Y"
  const partnershipTooltip =
    summary?.customerSupplierPairCount != null &&
    summary?.customerSupplierPairYearlyCount != null
      ? `За все время: ${summary.customerSupplierPairCount}\nПо годам (сумма): ${summary.customerSupplierPairYearlyCount}`
      : null;

  // Build tooltip for Joint Bidders: X/Y (A,B)
  // "За все время: X пар, Y троек\nПо годам: A пар, B троек"
  const jointBiddersTooltip =
    summary?.frequentCobiddersPairsCount != null &&
    summary?.frequentCobiddersTriplesCount != null
      ? `За все время: ${summary.frequentCobiddersPairsCount} пар, ${summary.frequentCobiddersTriplesCount} троек\nПо годам (сумма): ${summary.frequentCobiddersPairsYearlyCount ?? 0} пар, ${summary.frequentCobiddersTriplesYearlyCount ?? 0} троек`
      : null;

  return [
    {
      key: "contract_diff",
      label: "Увеличение суммы",
      count: summary?.contractDiffCount || 0,
      displayCount: String(summary?.contractDiffCount || 0),
      tooltip: null,
      icon: ArrowDownUp,
      color: "text-blue-500",
      bgColor: "bg-blue-500/10",
      ringColor: "ring-blue-500",
      filterable: true,
    },
    {
      key: "problematic",
      label: "Ускор. согласование",
      count: summary?.problematicContractsCount || 0,
      displayCount: String(summary?.problematicContractsCount || 0),
      tooltip: null,
      icon: AlertTriangle,
      color: "text-amber-500",
      bgColor: "bg-amber-500/10",
      ringColor: "ring-amber-500",
      filterable: true,
    },
    {
      key: "customer_supplier",
      label: "Интенс. партнерства",
      count: summary?.customerSupplierPairCount || 0,
      displayCount: formatCountWithYearly(
        summary?.customerSupplierPairCount || 0,
        summary?.customerSupplierPairYearlyCount || 0,
      ),
      tooltip: partnershipTooltip,
      icon: Users,
      color: "text-purple-500",
      bgColor: "bg-purple-500/10",
      ringColor: "ring-purple-500",
      filterable: true,
    },
    {
      key: "dumping",
      label: "Сверх демпинг",
      count: summary?.dumpingContractsCount || 0,
      displayCount: String(summary?.dumpingContractsCount || 0),
      tooltip: null,
      icon: TrendingDown,
      color: "text-red-500",
      bgColor: "bg-red-500/10",
      ringColor: "ring-red-500",
      filterable: true,
    },
    {
      key: "minimal_dumping",
      label: "Мин. демпинг",
      count: summary?.minimalDumpingContractsCount || 0,
      displayCount: String(summary?.minimalDumpingContractsCount || 0),
      tooltip: null,
      icon: FileWarning,
      color: "text-orange-500",
      bgColor: "bg-orange-500/10",
      ringColor: "ring-orange-500",
      filterable: true,
    },
    {
      key: "frequent_cobidders",
      label: "Совм. участие",
      count: summary?.frequentCobiddersCount || 0,
      displayCount: formatJointBidders(
        summary?.frequentCobiddersPairsCount || 0,
        summary?.frequentCobiddersTriplesCount || 0,
        summary?.frequentCobiddersPairsYearlyCount || 0,
        summary?.frequentCobiddersTriplesYearlyCount || 0,
      ),
      tooltip: jointBiddersTooltip,
      icon: UserCheck,
      color: "text-green-500",
      bgColor: "bg-green-500/10",
      ringColor: "ring-green-500",
      filterable: true,
    },
    {
      key: "anomalous_prices",
      label: "Аномальные суммы",
      count: summary?.anomalousPricesCount || 0,
      displayCount: String(summary?.anomalousPricesCount || 0),
      tooltip: null,
      icon: CircleDollarSign,
      color: "text-pink-500",
      bgColor: "bg-pink-500/10",
      ringColor: "ring-pink-500",
      filterable: true,
    },
    {
      key: "contract_fragmentation",
      label: "Фрагментация",
      count: summary?.contractFragmentationCount || 0,
      displayCount: String(summary?.contractFragmentationCount || 0),
      tooltip: null,
      icon: Scissors,
      color: "text-lime-500",
      bgColor: "bg-lime-500/10",
      ringColor: "ring-lime-500",
      filterable: true,
    },
    {
      key: "suspicious_contracts",
      label: "Подозрительные договоры",
      count: suspiciousContractsTotal.value,
      displayCount: String(suspiciousContractsTotal.value),
      tooltip: null,
      icon: ShieldAlert,
      color: "text-amber-700",
      bgColor: "bg-amber-500/10",
      ringColor: "ring-amber-500",
      filterable: false,
    },
  ];
});

// Filtered summary cards - only show cards with count > 0
const summaryCards = computed(() =>
  allSummaryCards.value.filter(
    (card) => card.count > 0 || card.key === "suspicious_contracts",
  ),
);

// Get selected card label for badge
const selectedCardLabel = computed(() => {
  if (!selectedIndicatorKey.value) return null;
  const card = allSummaryCards.value.find(
    (c) => c.key === selectedIndicatorKey.value,
  );
  return card?.label || null;
});
</script>

<template>
  <div class="space-y-6">
    <!-- Company Info Card -->
    <Card v-if="queryEnabled && (summaryData?.company || isSummaryPending)">
      <CardContent class="pt-6">
        <div class="flex items-start gap-4">
          <div
            class="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-primary/10"
          >
            <Building2 class="h-6 w-6 text-primary" />
          </div>
          <div v-if="isSummaryPending" class="flex-1 space-y-2">
            <Skeleton class="h-5 w-48" />
            <Skeleton class="h-4 w-64" />
          </div>
          <div v-else-if="summaryData?.company" class="flex-1">
            <h3 class="font-semibold">
              {{ summaryData.company.name || summaryData.company.bin }}
            </h3>
            <p class="text-sm text-muted-foreground">
              БИН: {{ summaryData.company.bin }}
              <span v-if="summaryData.company.fullName" class="ml-2">
                | {{ summaryData.company.fullName }}
              </span>
            </p>
          </div>
          <div v-if="summaryData?.summary" class="text-right">
            <div class="text-2xl font-bold">
              {{ totalRecords }}
            </div>
            <div class="text-xs text-muted-foreground">всего записей</div>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- Summary Cards -->
    <TooltipProvider>
      <div
        v-if="queryEnabled && (summaryData || isSummaryPending)"
        class="flex flex-wrap gap-3"
      >
        <template v-if="isSummaryPending">
          <Card v-for="i in 6" :key="i" class="min-w-32 flex-1 animate-pulse">
            <CardContent class="p-4">
              <Skeleton class="mb-2 h-8 w-8 rounded-lg" />
              <Skeleton class="mb-1 h-6 w-10" />
              <Skeleton class="h-3 w-20" />
            </CardContent>
          </Card>
        </template>
        <template v-else>
          <Tooltip v-for="card in summaryCards" :key="card.key">
            <TooltipTrigger as-child>
              <Card
                :class="[
                  'min-w-32 flex-1 transition-all',
                  card.filterable && 'cursor-pointer hover:bg-secondary/50',
                  card.filterable &&
                    selectedIndicatorKey === card.key &&
                    'ring-2 ' + card.ringColor,
                ]"
                @click="toggleIndicatorFilter(card.key)"
              >
                <CardContent class="p-4">
                  <div
                    :class="[
                      'mb-2 flex h-8 w-8 items-center justify-center rounded-lg',
                      card.bgColor,
                    ]"
                  >
                    <component
                      :is="card.icon"
                      :class="['h-4 w-4', card.color]"
                    />
                  </div>
                  <div class="text-2xl font-bold">{{ card.displayCount }}</div>
                  <div class="text-xs text-muted-foreground">
                    {{ card.label }}
                  </div>
                </CardContent>
              </Card>
            </TooltipTrigger>
            <TooltipContent v-if="card.tooltip" class="whitespace-pre-line">
              {{ card.tooltip }}
            </TooltipContent>
          </Tooltip>
        </template>
      </div>
    </TooltipProvider>

    <!-- Table -->
    <TableWrapper
      :is-pending="queryEnabled ? isPending : false"
      :last-updated="getLastUpdated(data)"
    >
      <template #search>
        <div class="flex flex-wrap items-center gap-2">
          <input
            v-model="bin"
            class="h-9 w-full min-w-40 flex-1 rounded-md border bg-background px-3 text-sm sm:w-64"
            placeholder="Введите BIN (12 цифр)"
            inputmode="numeric"
            autocomplete="off"
          />
          <span
            v-if="hasAnyBinInput && !/^\d{12}$/.test(bin.trim())"
            class="text-xs text-destructive"
          >
            BIN должен быть 12 цифр
          </span>
          <Badge
            v-if="selectedCardLabel"
            variant="secondary"
            class="cursor-pointer gap-1"
            @click="clearIndicatorFilter"
          >
            {{ selectedCardLabel }}
            <X class="h-3 w-3" />
          </Badge>
        </div>
      </template>

      <template #year>
        <YearPicker v-model="year" />
      </template>

      <Table class="table-auto">
        <TableHeader>
          <TableRow>
            <TableHead class="whitespace-nowrap">ID</TableHead>
            <TableHead class="whitespace-nowrap">Тип индикатора</TableHead>
            <TableHead class="whitespace-nowrap">Роль</TableHead>
            <TableHead class="whitespace-nowrap">Партнер</TableHead>
            <TableHead class="whitespace-nowrap">Год</TableHead>
            <TableHead class="whitespace-nowrap">Детали</TableHead>
          </TableRow>
        </TableHeader>

        <TableBody :disabled="isFetching">
          <TableRow v-if="!hasAnyBinInput">
            <TableCell colspan="100%" class="text-center text-muted-foreground">
              Введите BIN (12 цифр), чтобы загрузить данные
            </TableCell>
          </TableRow>

          <TableRow v-else-if="!queryEnabled">
            <TableCell colspan="100%" class="text-center text-muted-foreground">
              BIN должен быть ровно 12 цифр
            </TableCell>
          </TableRow>

          <template v-else-if="data?.appearances?.length">
            <TableRow
              v-for="appearance in data.appearances"
              :key="appearance.id"
            >
              <!-- Clickable ID -->
              <TableCell>
                <RouterLink
                  v-if="
                    buildIndicatorRoute(appearance.indicatorType, appearance.id)
                  "
                  :to="
                    buildIndicatorRoute(
                      appearance.indicatorType,
                      appearance.id,
                    )!
                  "
                  class="inline-flex items-center gap-1 font-medium text-primary hover:underline"
                >
                  {{ appearance.id }}
                  <ExternalLink class="h-3 w-3" />
                </RouterLink>
                <span v-else>{{ appearance.id }}</span>
              </TableCell>

              <TableCell>
                {{ getIndicatorLabel(appearance.indicatorType) }}
              </TableCell>

              <TableCell>
                {{ ROLE_LABEL[appearance.role] ?? appearance.role }}
              </TableCell>

              <TableCell>
                <div v-if="appearance.counterparty.bin" class="space-y-1">
                  <div class="font-mono">{{ appearance.counterparty.bin }}</div>
                  <div
                    v-if="appearance.counterparty.name"
                    class="text-xs text-muted-foreground"
                  >
                    {{ appearance.counterparty.name }}
                  </div>
                </div>
                <span v-else class="text-muted-foreground">-</span>
              </TableCell>

              <TableCell>{{ appearance.year || "-" }}</TableCell>

              <TableCell class="min-w-[300px]">
                <div class="space-y-2 text-sm">
                  <!-- Dumping Contract Details -->
                  <template v-if="appearance.details.dumpingContract">
                    <div class="space-y-1.5 rounded-md bg-red-500/5 p-2.5">
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">Демпинг:</span>
                        <span class="font-semibold text-red-600">
                          {{
                            formatPercent(
                              appearance.details.dumpingContract
                                .dumpingPercentage,
                            )
                          }}
                        </span>
                      </div>
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">План. сумма:</span>
                        <span class="font-medium">
                          {{
                            formatCurrency(
                              appearance.details.dumpingContract
                                .totalPlannedSum,
                            )
                          }}
                        </span>
                      </div>
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">Договор:</span>
                        <span class="font-medium">
                          {{
                            formatCurrency(
                              appearance.details.dumpingContract
                                .totalContractSum,
                            )
                          }}
                        </span>
                      </div>
                    </div>
                  </template>

                  <!-- Contract Diff Details -->
                  <template v-else-if="appearance.details.contractDiff">
                    <div class="space-y-1.5 rounded-md bg-blue-500/5 p-2.5">
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground"
                          >Увеличение суммы:</span
                        >
                        <span class="font-semibold text-blue-600">
                          {{
                            formatPercent(
                              appearance.details.contractDiff
                                .contractSumDiffPercent,
                            )
                          }}
                        </span>
                      </div>
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground"
                          >Кол-во договоров:</span
                        >
                        <span class="font-medium">
                          {{ appearance.details.contractDiff.contractCount }}
                        </span>
                      </div>
                    </div>
                  </template>

                  <!-- Customer Supplier Pair Details -->
                  <template v-else-if="appearance.details.customerSupplierPair">
                    <div class="space-y-1.5 rounded-md bg-purple-500/5 p-2.5">
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">Договоров:</span>
                        <span class="font-semibold text-purple-600">
                          {{ appearance.details.customerSupplierPair.count }}
                        </span>
                      </div>
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">% заказчика:</span>
                        <span class="font-medium">
                          {{
                            formatPercent(
                              appearance.details.customerSupplierPair
                                .customerPercentage,
                            )
                          }}
                        </span>
                      </div>
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">% поставщика:</span>
                        <span class="font-medium">
                          {{
                            formatPercent(
                              appearance.details.customerSupplierPair
                                .supplierPercentage,
                            )
                          }}
                        </span>
                      </div>
                    </div>
                  </template>

                  <!-- Problematic Contract Details -->
                  <template v-else-if="appearance.details.problematicContract">
                    <div class="space-y-1.5 rounded-md bg-amber-500/5 p-2.5">
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">№ договора:</span>
                        <span class="text-xs font-medium">
                          {{
                            appearance.details.problematicContract
                              .contractNumberSys
                          }}
                        </span>
                      </div>
                      <div
                        v-if="
                          appearance.details.problematicContract.crdate &&
                          appearance.details.problematicContract.payDate
                        "
                        class="flex items-center justify-between"
                      >
                        <span class="text-muted-foreground">Ускорение:</span>
                        <span class="font-semibold text-amber-600">
                          {{
                            Math.abs(
                              Math.round(
                                (new Date(
                                  appearance.details.problematicContract
                                    .payDate,
                                ).getTime() -
                                  new Date(
                                    appearance.details.problematicContract
                                      .crdate,
                                  ).getTime()) /
                                  (1000 * 60 * 60 * 24),
                              ),
                            )
                          }}
                          дней
                        </span>
                      </div>
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">Сумма оплаты:</span>
                        <span class="font-medium">
                          {{
                            formatCurrency(
                              appearance.details.problematicContract.paySum,
                            )
                          }}
                        </span>
                      </div>
                    </div>
                  </template>

                  <!-- Frequent Cobidders Details -->
                  <template v-else-if="appearance.details.frequentCobidders">
                    <div class="space-y-1.5 rounded-md bg-green-500/5 p-2.5">
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground"
                          >Совм. тендеров:</span
                        >
                        <span class="font-semibold text-green-600">
                          {{
                            appearance.details.frequentCobidders
                              .jointTenderCount
                          }}
                        </span>
                      </div>
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">Компания:</span>
                        <span class="font-medium">
                          {{
                            formatPercent(
                              appearance.details.frequentCobidders
                                .participantPercentage,
                            )
                          }}
                        </span>
                      </div>
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">Партнер:</span>
                        <span class="font-medium">
                          {{
                            formatPercent(
                              appearance.details.frequentCobidders
                                .counterpartyPercentage,
                            )
                          }}
                        </span>
                      </div>
                    </div>
                  </template>

                  <!-- Anomalous Prices Details -->
                  <template v-else-if="appearance.details.anomalousPrices">
                    <div class="space-y-1.5 rounded-md bg-pink-500/5 p-2.5">
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">Цена:</span>
                        <span class="font-semibold text-pink-600">
                          {{
                            formatCurrency(
                              appearance.details.anomalousPrices.actualPrice,
                            )
                          }}
                        </span>
                      </div>
                      <div
                        v-if="
                          appearance.details.anomalousPrices
                            .enstruDeviationPercentage != null
                        "
                        class="flex items-center justify-between"
                      >
                        <span class="text-muted-foreground"
                          >Откл. ENS-TRU:</span
                        >
                        <span class="font-medium">
                          {{
                            formatPercent(
                              appearance.details.anomalousPrices
                                .enstruDeviationPercentage,
                            )
                          }}
                        </span>
                      </div>
                      <div
                        v-if="
                          appearance.details.anomalousPrices
                            .goszakupDeviationPercentage != null
                        "
                        class="flex items-center justify-between"
                      >
                        <span class="text-muted-foreground"
                          >Откл. ГосЗакуп:</span
                        >
                        <span class="font-medium">
                          {{
                            formatPercent(
                              appearance.details.anomalousPrices
                                .goszakupDeviationPercentage,
                            )
                          }}
                        </span>
                      </div>
                      <div
                        v-if="appearance.details.anomalousPrices.refEnstruCode"
                        class="flex items-center justify-between"
                      >
                        <span class="text-muted-foreground">Код ТРУ:</span>
                        <span class="font-mono text-xs">
                          {{ appearance.details.anomalousPrices.refEnstruCode }}
                        </span>
                      </div>
                    </div>
                  </template>

                  <!-- Contract Fragmentation Details -->
                  <template
                    v-else-if="appearance.details.contractFragmentation"
                  >
                    <div class="space-y-1.5 rounded-md bg-lime-500/5 p-2.5">
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">Период:</span>
                        <span class="font-semibold text-lime-600">
                          {{
                            appearance.details.contractFragmentation.monthStart
                          }}
                          -
                          {{
                            appearance.details.contractFragmentation.monthEnd
                          }}
                          мес.
                        </span>
                      </div>
                      <div
                        v-if="
                          appearance.details.contractFragmentation
                            .faktTradeMethod
                        "
                        class="flex items-center justify-between"
                      >
                        <span class="text-muted-foreground"
                          >Метод закупки:</span
                        >
                        <span class="text-xs font-medium">
                          {{
                            appearance.details.contractFragmentation
                              .faktTradeMethod
                          }}
                        </span>
                      </div>
                      <div
                        v-if="
                          appearance.details.contractFragmentation.refEnstruCode
                        "
                        class="flex items-center justify-between"
                      >
                        <span class="text-muted-foreground">Код ТРУ:</span>
                        <span class="font-mono text-xs">
                          {{
                            appearance.details.contractFragmentation
                              .refEnstruCode
                          }}
                        </span>
                      </div>
                    </div>
                  </template>

                  <template v-else>
                    <span class="text-muted-foreground">-</span>
                  </template>
                </div>
              </TableCell>
            </TableRow>
          </template>

          <TableRow v-else>
            <TableCell colspan="100%" class="text-center text-muted-foreground">
              Нет данных
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <template #pagination>
        <TablePagination v-model="page" :total="data?.page.totalPages" />
      </template>
    </TableWrapper>

    <Card
      v-if="
        queryEnabled &&
        (isSuspiciousPending ||
          suspiciousContractsTotal > 0 ||
          suspiciousContracts.length > 0)
      "
    >
      <CardContent class="space-y-4 pt-6">
        <div class="flex items-start justify-between gap-3">
          <div>
            <h3 class="text-sm font-semibold">Подозрительные договоры</h3>
            <p class="text-xs text-muted-foreground">
              Показаны последние {{ suspiciousContractsPreviewLimit }} записей
              для выбранного БИН.
            </p>
          </div>
          <Badge variant="secondary" class="text-base font-semibold">
            {{ suspiciousContractsTotal }}
          </Badge>
        </div>

        <div v-if="isSuspiciousPending" class="space-y-2">
          <Skeleton class="h-9 w-full" />
          <Skeleton class="h-9 w-full" />
          <Skeleton class="h-9 w-full" />
        </div>

        <div v-else-if="suspiciousContracts.length" class="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead class="whitespace-nowrap">Договор</TableHead>
                <TableHead class="whitespace-nowrap">Роль</TableHead>
                <TableHead class="whitespace-nowrap">Балл</TableHead>
                <TableHead class="whitespace-nowrap">Сумма</TableHead>
                <TableHead class="whitespace-nowrap">Обновлено</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="entry in suspiciousContracts"
                :key="entry.contract.contractId"
              >
                <TableCell>
                  <a
                    :href="createContractURL(String(entry.contract.contractId))"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="inline-flex items-center gap-1 text-primary hover:underline"
                  >
                    {{
                      entry.contract.contractNumber || entry.contract.contractId
                    }}
                    <ExternalLink class="h-3 w-3" />
                  </a>
                </TableCell>
                <TableCell>{{ formatSuspiciousRole(entry) }}</TableCell>
                <TableCell>{{ entry.contract.score ?? "—" }}</TableCell>
                <TableCell>
                  {{ formatCurrency(entry.contract.contractSum) }}
                </TableCell>
                <TableCell>
                  {{
                    entry.contract.lastUpdateDate
                      ? formatDate(entry.contract.lastUpdateDate, "short")
                      : "—"
                  }}
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>

        <p v-else class="text-sm text-muted-foreground">
          Для выбранного БИН подозрительные договоры не найдены.
        </p>
      </CardContent>
    </Card>
  </div>
</template>
