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
  X,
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
import { api, type SortIndicator } from "@/shared/api";
import { INDICATOR_LABEL } from "@/shared/lib/bindings";
import { formatCurrency, formatCurrencyAligned, formatPercent } from "@/shared/lib/formatters";
import { createSupplierURL, createSearchByBinURL } from "@/shared/lib/goszakup";
import { Button } from "@/shared/ui/button";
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

// Map indicator type to route param and search type
const INDICATOR_ROUTE_MAP: Record<
  string,
  { route: string; searchType: string }
> = {
  SORT_INDICATOR_CONTRACT_DIFF: { route: "CONTRACT_DIFF", searchType: "id" },
  SORT_INDICATOR_DUMPING_CONTRACT: {
    route: "DUMPING_CONTRACT",
    searchType: "id",
  },
  SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT: {
    route: "MINIMAL_DUMPING_CONTRACT",
    searchType: "id",
  },
  SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR: {
    route: "CUSTOMER_SUPPLIER_PAIR",
    searchType: "id",
  },
  SORT_INDICATOR_PROBLEMATIC_CONTRACT: {
    route: "PROBLEMATIC_CONTRACT",
    searchType: "id",
  },
  SORT_INDICATOR_FREQUENT_COBIDDERS: {
    route: "FREQUENT_COBIDDERS",
    searchType: "id",
  },
};

// Map summary card key to SortIndicator API value
const CARD_KEY_TO_INDICATOR: Record<string, SortIndicator> = {
  contract_diff: "SORT_INDICATOR_CONTRACT_DIFF",
  problematic: "SORT_INDICATOR_PROBLEMATIC_CONTRACT",
  customer_supplier: "SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR",
  dumping: "SORT_INDICATOR_DUMPING_CONTRACT",
  minimal_dumping: "SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT",
  frequent_cobidders: "SORT_INDICATOR_FREQUENT_COBIDDERS",
};

function getIndicatorLabel(indicatorType: string): string {
  const key = indicatorType.replace(/^SORT_INDICATOR_/, "");
  return INDICATOR_LABEL[key as keyof typeof INDICATOR_LABEL] || indicatorType;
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
});

// Summary cards config
const summaryCards = computed(() => [
  {
    key: "contract_diff",
    label: "Увеличение суммы",
    count: summaryData.value?.summary.contractDiffCount || 0,
    icon: ArrowDownUp,
    color: "text-blue-500",
    bgColor: "bg-blue-500/10",
    ringColor: "ring-blue-500",
  },
  {
    key: "problematic",
    label: "Ускор. согласование",
    count: summaryData.value?.summary.problematicContractsCount || 0,
    icon: AlertTriangle,
    color: "text-amber-500",
    bgColor: "bg-amber-500/10",
    ringColor: "ring-amber-500",
  },
  {
    key: "customer_supplier",
    label: "Интенс. партнерства",
    count: summaryData.value?.summary.customerSupplierPairCount || 0,
    icon: Users,
    color: "text-purple-500",
    bgColor: "bg-purple-500/10",
    ringColor: "ring-purple-500",
  },
  {
    key: "dumping",
    label: "Сверх демпинг",
    count: summaryData.value?.summary.dumpingContractsCount || 0,
    icon: TrendingDown,
    color: "text-red-500",
    bgColor: "bg-red-500/10",
    ringColor: "ring-red-500",
  },
  {
    key: "minimal_dumping",
    label: "Мин. демпинг",
    count: summaryData.value?.summary.minimalDumpingContractsCount || 0,
    icon: FileWarning,
    color: "text-orange-500",
    bgColor: "bg-orange-500/10",
    ringColor: "ring-orange-500",
  },
  {
    key: "frequent_cobidders",
    label: "Совм. участие",
    count: summaryData.value?.summary.frequentCobiddersCount || 0,
    icon: UserCheck,
    color: "text-green-500",
    bgColor: "bg-green-500/10",
    ringColor: "ring-green-500",
  },
]);

// Get selected card label for badge
const selectedCardLabel = computed(() => {
  if (!selectedIndicatorKey.value) return null;
  const card = summaryCards.value.find(
    (c) => c.key === selectedIndicatorKey.value,
  );
  return card?.label || null;
});

// Get goszakup URL - prefer supplier URL with pid, fallback to search by BIN
const goszakupUrl = computed(() => {
  const company = summaryData.value?.company;
  if (!company) return null;
  if (company.pid) {
    return createSupplierURL(company.pid);
  }
  if (company.bin) {
    return createSearchByBinURL(company.bin);
  }
  return null;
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
              <a
                v-if="goszakupUrl"
                :href="goszakupUrl"
                target="_blank"
                class="inline-flex items-center gap-1 hover:text-primary hover:underline"
              >
                {{ summaryData.company.fullName || summaryData.company.name || summaryData.company.bin }}
                <ExternalLink class="h-4 w-4" />
              </a>
              <span v-else>
                {{ summaryData.company.fullName || summaryData.company.name || summaryData.company.bin }}
              </span>
            </h3>
            <p class="text-sm text-muted-foreground">
              БИН: <span class="font-mono">{{ summaryData.company.bin }}</span>
            </p>
          </div>
          <div class="flex items-center gap-4">
            <div v-if="summaryData?.summary" class="text-right">
              <div class="text-2xl font-bold">
                {{ summaryData.summary.totalCount }}
              </div>
              <div class="text-xs text-muted-foreground">всего записей</div>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- Summary Cards -->
    <div
      v-if="queryEnabled && (summaryData || isSummaryPending)"
      class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6"
    >
      <template v-if="isSummaryPending">
        <Card v-for="i in 6" :key="i" class="animate-pulse">
          <CardContent class="p-4">
            <Skeleton class="mb-2 h-8 w-8 rounded-lg" />
            <Skeleton class="mb-1 h-6 w-10" />
            <Skeleton class="h-3 w-20" />
          </CardContent>
        </Card>
      </template>
      <template v-else>
        <Card
          v-for="card in summaryCards"
          :key="card.key"
          :class="[
            'cursor-pointer transition-all hover:bg-secondary/50',
            selectedIndicatorKey === card.key && 'ring-2 ' + card.ringColor,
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
              <component :is="card.icon" :class="['h-4 w-4', card.color]" />
            </div>
            <div class="text-2xl font-bold">{{ card.count }}</div>
            <div class="text-xs text-muted-foreground">{{ card.label }}</div>
          </CardContent>
        </Card>
      </template>
    </div>

    <!-- Table -->
    <TableWrapper :is-pending="queryEnabled ? isPending : false">
      <template #search>
        <div class="flex items-center gap-2">
          <input
            v-model="bin"
            class="h-9 w-64 rounded-md border bg-background px-3 text-sm"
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
                  <RouterLink
                    :to="`/indicators/COMPANY_INDICATORS?bin=${appearance.counterparty.bin}`"
                    class="font-mono text-primary hover:underline"
                  >
                    {{ appearance.counterparty.bin }}
                  </RouterLink>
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
                        <span class="font-medium font-mono tabular-nums">
                          {{
                            formatCurrencyAligned(
                              appearance.details.dumpingContract
                                .totalPlannedSum,
                              appearance.details.dumpingContract
                                .totalContractSum,
                            )
                          }}
                        </span>
                      </div>
                      <div class="flex items-center justify-between">
                        <span class="text-muted-foreground">Контракт:</span>
                        <span class="font-medium font-mono tabular-nums">
                          {{
                            formatCurrencyAligned(
                              appearance.details.dumpingContract
                                .totalContractSum,
                              appearance.details.dumpingContract
                                .totalPlannedSum,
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
                        <span class="text-muted-foreground">Факт. увел.:</span>
                        <span class="font-semibold text-blue-600">
                          {{
                            formatPercent(
                              appearance.details.contractDiff
                                .faktSumDiffPercent,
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
                        <span class="text-muted-foreground">Контрактов:</span>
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
                        <span class="text-muted-foreground">№ контракта:</span>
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
  </div>
</template>
