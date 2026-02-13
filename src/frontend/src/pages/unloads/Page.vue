<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { useRoute, useRouter } from "vue-router";
import {
  AlertCircle,
  ChevronDown,
  Download,
  Loader2,
  List,
} from "lucide-vue-next";
import { TablePagination } from "@/entities/indicator";
import { UnloadPriorityBadge, UnloadStatusBadge } from "@/entities/unload";
import { api } from "@/shared/api";
import {
  UNLOAD_INDICATOR_LABEL,
  UNLOAD_PRIORITY_LABEL,
} from "@/shared/lib/bindings";
import { formatDate } from "@/shared/lib/formatters";
import { useUserStore } from "@/shared/stores/user";
import { useReportStore } from "@/shared/stores/report";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/shared/ui/collapsible";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/shared/ui/dialog";
import { EmptyState } from "@/shared/ui/empty-state";
import { Page, PageContent, PageHeader, PageTitle } from "@/shared/ui/page";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import TableWrapper from "./ui/TableWrapper.vue";
import CancelButton from "./ui/CancelButton.vue";
import DownloadButton from "./ui/DownloadButton.vue";

type UnloadBundleResponse = Awaited<
  ReturnType<typeof api.getUnloadsByLogin>
> & {
  reports?: CompanyReport[];
};

type CompanyReport = {
  id: string;
  bin: string;
  name?: string;
  companyName?: string;
  reportDate?: string;
  createdAt: string;
  indicatorsScope?: string;
  indicatorCounts?: Record<string, number>;
  url?: string;
  isLocalLoading?: boolean;
};

const PAGE_SIZE = 20;

const INDICATOR_TOKEN_LABEL: Record<string, string> = {
  "1": "Увеличение суммы договора",
  "2": "Анализ интенсивности партнерства",
  "3": "Ускоренное согласование оплаты",
  "4": "Все индикаторы",
  "5": "Сверх демпинговые договора",
  "6": "Договора с минимальным демпингом",
  "7": "Частые совместные участия в тендерах",
  "8": "Аномальные цены",
  "9": "Фрагментация договора",
  SORT_INDICATOR_CONTRACT_SUM_INCREASE: "Увеличение суммы договора",
  SORT_INDICATOR_PARTNERSHIP_INTENSITY: "Анализ интенсивности партнерства",
  SORT_INDICATOR_ACCELERATED_PAYMENTS: "Ускоренное согласование оплаты",
  SORT_INDICATOR_SUPER_DUMPING: "Сверх демпинговые договора",
  SORT_INDICATOR_MINIMAL_DUMPING: "Договора с минимальным демпингом",
  SORT_INDICATOR_JOINT_BIDDERS: "Частые совместные участия в тендерах",
  SORT_INDICATOR_ANOMALOUS_PRICES: "Аномальные цены",
  SORT_INDICATOR_CONTRACT_FRAGMENTATION: "Фрагментация договора",
  INDICATOR_CONTRACT_SUM_INCREASE: "Увеличение суммы договора",
  INDICATOR_PARTNERSHIP_INTENSITY: "Анализ интенсивности партнерства",
  INDICATOR_ACCELERATED_PAYMENTS: "Ускоренное согласование оплаты",
  INDICATOR_SUPER_DUMPING: "Сверх демпинговые договора",
  INDICATOR_MINIMAL_DUMPING: "Договора с минимальным демпингом",
  INDICATOR_JOINT_BIDDERS: "Частые совместные участия в тендерах",
  INDICATOR_ANOMALOUS_PRICES: "Аномальные цены",
  INDICATOR_CONTRACT_FRAGMENTATION: "Фрагментация договора",
};

const INDICATOR_COUNT_FIELDS = [
  {
    label: "Увеличение суммы договора",
    keys: ["contractSumIncrease", "contractSumIncreaseCount"],
  },
  {
    label: "Анализ интенсивности партнерства",
    keys: ["partnershipIntensity", "partnershipIntensityCount"],
  },
  {
    label: "Ускоренное согласование оплаты",
    keys: ["acceleratedPayments", "problematicContractsCount"],
  },
  {
    label: "Сверх демпинговые договора",
    keys: ["superDumping", "dumpingContractsCount"],
  },
  {
    label: "Договора с минимальным демпингом",
    keys: ["minimalDumping", "minimalDumpingContractsCount"],
  },
  {
    label: "Частые совместные участия в тендерах",
    keys: ["jointBidders", "frequentCobiddersCount"],
  },
  {
    label: "Аномальные цены",
    keys: ["anomalousPrices", "anomalousPricesCount"],
  },
  {
    label: "Фрагментация договора",
    keys: ["contractFragmentation", "contractFragmentationCount"],
  },
] as const;

const userStore = useUserStore();
const reportStore = useReportStore();
const route = useRoute();
const router = useRouter();

const username = computed(() => userStore.user?.username || "");

const pollStep = ref(0);
const lastDataUpdatedAt = ref(0);

function hasLoadingItems(data?: UnloadBundleResponse): boolean {
  const hasLocalLoadingReports = reportStore.reports.some(
    (report) => report.status === "generating",
  );

  if (!data) return hasLocalLoadingReports;

  const hasLoadingUnloads = (data.unloads || []).some(
    (unload) =>
      unload.status === "UNLOAD_STATUS_PENDING" ||
      unload.status === "UNLOAD_STATUS_PROCESSING",
  );

  return hasLoadingUnloads || hasLocalLoadingReports;
}

const {
  data: unloadBundleData,
  isFetching: unloadsFetching,
  isPending,
  refetch: refetchUnloads,
} = useQuery<UnloadBundleResponse>({
  queryKey: ["private", "unloads-bundle", username],
  queryFn: async () =>
    (await api.getUnloadsByLogin({
      login: username.value,
    })) as UnloadBundleResponse,
  refetchInterval: (query) => {
    const data = query.state.data;

    if (!hasLoadingItems(data)) {
      pollStep.value = 0;
      lastDataUpdatedAt.value = 0;
      return false;
    }

    const updatedAt = query.state.dataUpdatedAt;
    if (updatedAt && updatedAt !== lastDataUpdatedAt.value) {
      lastDataUpdatedAt.value = updatedAt;
      pollStep.value = Math.min(pollStep.value + 1, 3);
    }

    if (pollStep.value <= 1) return 1000;
    if (pollStep.value === 2) return 2000;
    return 3000;
  },
});

watch(username, () => {
  pollStep.value = 0;
  lastDataUpdatedAt.value = 0;
});

const allReports = computed(() => {
  const serverReports = (unloadBundleData.value?.reports || []).map(
    (report) => ({
      ...report,
      indicatorCounts: report.indicatorCounts,
      isLocalLoading: false,
    }),
  );

  const loadingReports = reportStore.reports
    .filter((report) => report.status === "generating")
    .filter(
      (report) =>
        !serverReports.some((serverReport) => serverReport.bin === report.bin),
    )
    .map(
      (report): CompanyReport => ({
        id: `local-${report.bin}-${report.createdAt.getTime()}`,
        bin: report.bin,
        companyName: report.companyName,
        createdAt: report.createdAt.toISOString(),
        indicatorsScope: report.indicators.join(","),
        indicatorCounts: undefined,
        isLocalLoading: true,
      }),
    );

  return [...loadingReports, ...serverReports];
});
const allUnloads = computed(() => unloadBundleData.value?.unloads || []);

const reportPage = ref(1);
const unloadPage = ref(1);

const reportTotalPages = computed(
  () => Math.max(1, Math.ceil(allReports.value.length / PAGE_SIZE)) || 1,
);
const unloadTotalPages = computed(
  () => Math.max(1, Math.ceil(allUnloads.value.length / PAGE_SIZE)) || 1,
);

watch(reportTotalPages, (total) => {
  if (reportPage.value > total) {
    reportPage.value = total;
  }
});

watch(unloadTotalPages, (total) => {
  if (unloadPage.value > total) {
    unloadPage.value = total;
  }
});

const paginatedReports = computed(() => {
  const start = (reportPage.value - 1) * PAGE_SIZE;
  return allReports.value.slice(start, start + PAGE_SIZE);
});

const paginatedUnloads = computed(() => {
  const start = (unloadPage.value - 1) * PAGE_SIZE;
  return allUnloads.value.slice(start, start + PAGE_SIZE);
});

const reportsOpen = ref(true);
const unloadsOpen = ref(true);

const indicatorsModalOpen = ref(false);
const selectedReport = ref<CompanyReport | null>(null);

function openIndicatorsModal(report: CompanyReport) {
  selectedReport.value = report;
  indicatorsModalOpen.value = true;
}

function normalizeIndicatorToken(token: string): string {
  return token.trim();
}

function indicatorLabel(token: string): string {
  const normalized = normalizeIndicatorToken(token);
  return INDICATOR_TOKEN_LABEL[normalized] || normalized;
}

const reportIndicators = computed(() => {
  const report = selectedReport.value;
  if (!report) return [] as Array<{ name: string; count: number }>;

  if (report.indicatorCounts) {
    const fromCounts = INDICATOR_COUNT_FIELDS.map((field) => {
      const matchedKey = field.keys.find(
        (key) => typeof report.indicatorCounts?.[key] === "number",
      );

      return {
        name: field.label,
        count: matchedKey
          ? Number(report.indicatorCounts?.[matchedKey] || 0)
          : 0,
      };
    });

    if (fromCounts.length > 0) return fromCounts;
  }

  const scope = report.indicatorsScope?.trim() || "";

  if (!scope) return [];

  if (scope === "all") {
    return [{ name: "Все индикаторы", count: 1 }];
  }

  return scope
    .split(",")
    .map((token) => token.trim())
    .filter((token) => token.length > 0)
    .map((token) => ({ name: indicatorLabel(token), count: 1 }));
});

// ── Highlight logic for unloads ────────────────────────────────
const highlightedUnloadId = ref<string>();

const removeHighlight = async () => {
  highlightedUnloadId.value = undefined;
  await router.replace({ query: { ...route.query, unloadId: undefined } });
};

watch(unloadBundleData, (value) => {
  const serverBins = new Set(
    (value?.reports || []).map((report) => report.bin),
  );
  reportStore.reconcileWithServer(serverBins);

  highlightedUnloadId.value = route.query.unloadId as string;

  if (value && highlightedUnloadId.value) {
    const unloadId = highlightedUnloadId.value;
    setTimeout(() => {
      const el = document.getElementById(unloadId);

      if (el) {
        el.scrollIntoView({ behavior: "smooth" });
      }

      setTimeout(() => {
        removeHighlight();
      }, 3_000);
    }, 100);
  }
});

const hasReports = computed(() => allReports.value.length > 0);
const hasUnloads = computed(() => allUnloads.value.length > 0);
const isEmpty = computed(() => !hasReports.value && !hasUnloads.value);

function reportName(report: CompanyReport): string {
  return report.name || report.companyName || "Без названия";
}

function reportDate(report: CompanyReport): string {
  if (report.reportDate) return formatDate(report.reportDate, "shortDate");
  return formatDate(report.createdAt, "shortDate");
}

function openReport(url: string) {
  const newWindow = window.open(url, "_blank", "noopener,noreferrer");
  if (newWindow) {
    newWindow.opener = null;
  }
}
</script>

<template>
  <Page>
    <PageHeader>
      <PageTitle>Выгрузки и отчеты</PageTitle>
    </PageHeader>
    <PageContent>
      <TableWrapper :is-pending="isPending">
        <template v-if="isEmpty && !unloadsFetching">
          <EmptyState
            :icon="Download"
            title="Нет выгрузок и отчетов"
            description="Вы еще не создавали выгрузки данных или отчеты по компаниям. Перейдите в раздел индикаторов или поиск компаний."
          />
        </template>

        <div v-else class="space-y-4">
          <Collapsible v-model:open="reportsOpen">
            <div class="rounded-lg border">
              <CollapsibleTrigger as-child>
                <button
                  type="button"
                  class="flex w-full items-center justify-between px-4 py-3 text-left"
                >
                  <div class="flex items-center gap-3">
                    <span class="font-medium">Отчеты по компаниям</span>
                    <Badge variant="secondary">{{ allReports.length }}</Badge>
                  </div>
                  <ChevronDown
                    class="h-4 w-4 transition-transform"
                    :class="{ 'rotate-180': reportsOpen }"
                  />
                </button>
              </CollapsibleTrigger>

              <CollapsibleContent>
                <div class="border-t p-4 pt-3">
                  <div
                    v-if="!hasReports"
                    class="py-6 text-center text-sm text-muted-foreground"
                  >
                    Нет отчетов по компаниям
                  </div>

                  <div v-else class="space-y-3">
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead>Название</TableHead>
                          <TableHead>БИН</TableHead>
                          <TableHead>Дата</TableHead>
                          <TableHead>Индикаторы</TableHead>
                          <TableHead class="text-right">Действие</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        <TableRow
                          v-for="report in paginatedReports"
                          :key="report.id"
                        >
                          <TableCell>
                            <div class="font-medium">
                              {{ reportName(report) }}
                            </div>
                            <div
                              v-if="report.isLocalLoading"
                              class="mt-1 flex items-center gap-1 text-xs text-muted-foreground"
                            >
                              <Loader2 class="h-3.5 w-3.5 animate-spin" />
                              Формируется
                            </div>
                          </TableCell>
                          <TableCell class="font-mono text-sm">{{
                            report.bin
                          }}</TableCell>
                          <TableCell>{{ reportDate(report) }}</TableCell>
                          <TableCell>
                            <Button
                              variant="outline"
                              size="sm"
                              class="gap-2"
                              :disabled="report.isLocalLoading"
                              @click="openIndicatorsModal(report)"
                            >
                              <List class="h-4 w-4" />
                              Показать
                            </Button>
                          </TableCell>
                          <TableCell class="text-right">
                            <Button
                              v-if="report.url"
                              variant="link"
                              :disabled="report.isLocalLoading"
                              @click="openReport(report.url)"
                            >
                              Скачать
                            </Button>
                          </TableCell>
                        </TableRow>
                      </TableBody>
                    </Table>

                    <div v-if="reportTotalPages > 1" class="flex justify-end">
                      <TablePagination
                        v-model="reportPage"
                        :total="reportTotalPages"
                      />
                    </div>
                  </div>
                </div>
              </CollapsibleContent>
            </div>
          </Collapsible>

          <Collapsible v-model:open="unloadsOpen">
            <div class="rounded-lg border">
              <CollapsibleTrigger as-child>
                <button
                  type="button"
                  class="flex w-full items-center justify-between px-4 py-3 text-left"
                >
                  <div class="flex items-center gap-3">
                    <span class="font-medium">Выгрузки данных</span>
                    <Badge variant="secondary">{{ allUnloads.length }}</Badge>
                  </div>
                  <ChevronDown
                    class="h-4 w-4 transition-transform"
                    :class="{ 'rotate-180': unloadsOpen }"
                  />
                </button>
              </CollapsibleTrigger>

              <CollapsibleContent>
                <div class="border-t p-4 pt-3">
                  <div
                    v-if="!hasUnloads"
                    class="py-6 text-center text-sm text-muted-foreground"
                  >
                    Нет выгрузок данных
                  </div>

                  <div v-else class="space-y-3">
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead>Название индикатора</TableHead>
                          <TableHead>Запрос</TableHead>
                          <TableHead>Priority</TableHead>
                          <TableHead>Создано</TableHead>
                          <TableHead>Status</TableHead>
                          <TableHead class="text-right">Действие</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody :disabled="unloadsFetching">
                        <TableRow
                          v-for="unload in paginatedUnloads"
                          :id="unload.unloadId"
                          :key="unload.unloadId"
                          :class="{
                            'bg-secondary':
                              highlightedUnloadId === unload.unloadId,
                          }"
                        >
                          <TableCell>{{
                            UNLOAD_INDICATOR_LABEL[unload.indicator]
                          }}</TableCell>
                          <TableCell>
                            {{
                              unload.request.isFetchAll
                                ? "Все страницы"
                                : `${unload.request.page} страница, лимит ${unload.request.limit}`
                            }}{{
                              unload.request.searchText
                                ? Object.entries(
                                    unload.request.searchText || {},
                                  )
                                    .filter(([_, value]) => value.trim() !== "")
                                    .map(
                                      ([key, value]) =>
                                        `, поиск: ${key}:"${value}"`,
                                    )
                                    .join("")
                                : ""
                            }}
                          </TableCell>
                          <TableCell>
                            <div class="flex items-center gap-2">
                              <UnloadPriorityBadge
                                :priority="unload.priority"
                              />
                              <span class="text-xs text-muted-foreground">
                                {{ UNLOAD_PRIORITY_LABEL[unload.priority] }}
                              </span>
                            </div>
                          </TableCell>
                          <TableCell>{{
                            formatDate(unload.createdAt, "shortDate")
                          }}</TableCell>
                          <TableCell>
                            <div class="flex min-h-9 items-center gap-2">
                              <UnloadStatusBadge :status="unload.status" />
                              <template
                                v-if="
                                  unload.status === 'UNLOAD_STATUS_PENDING' ||
                                  unload.status === 'UNLOAD_STATUS_PROCESSING'
                                "
                              >
                                <Loader2
                                  class="h-4 w-4 animate-spin text-muted-foreground"
                                />
                              </template>
                              <template
                                v-else-if="
                                  unload.status === 'UNLOAD_STATUS_FAILED'
                                "
                              >
                                <AlertCircle class="h-4 w-4 text-destructive" />
                              </template>
                            </div>
                          </TableCell>
                          <TableCell class="text-right">
                            <template
                              v-if="
                                unload.status === 'UNLOAD_STATUS_PENDING' ||
                                unload.status === 'UNLOAD_STATUS_PROCESSING'
                              "
                            >
                              <CancelButton
                                :unload-id="unload.unloadId"
                                @refetch="refetchUnloads"
                              />
                            </template>
                            <template
                              v-else-if="
                                unload.status === 'UNLOAD_STATUS_COMPLETED'
                              "
                            >
                              <DownloadButton :unload-id="unload.unloadId" />
                            </template>
                          </TableCell>
                        </TableRow>
                      </TableBody>
                    </Table>

                    <div v-if="unloadTotalPages > 1" class="flex justify-end">
                      <TablePagination
                        v-model="unloadPage"
                        :total="unloadTotalPages"
                      />
                    </div>
                  </div>
                </div>
              </CollapsibleContent>
            </div>
          </Collapsible>
        </div>
      </TableWrapper>

      <Dialog
        :open="indicatorsModalOpen"
        @update:open="indicatorsModalOpen = $event"
      >
        <DialogContent class="max-w-lg">
          <DialogHeader>
            <DialogTitle>Индикаторы по отчету</DialogTitle>
          </DialogHeader>

          <div v-if="selectedReport" class="space-y-3">
            <div class="rounded-md bg-muted/60 p-3 text-sm">
              <div>
                <span class="text-muted-foreground">Название:</span>
                {{ reportName(selectedReport) }}
              </div>
              <div>
                <span class="text-muted-foreground">БИН:</span>
                {{ selectedReport.bin }}
              </div>
            </div>

            <div
              v-if="reportIndicators.length === 0"
              class="py-4 text-center text-sm text-muted-foreground"
            >
              Нет данных по индикаторам
            </div>

            <div v-else class="max-h-[50vh] space-y-2 overflow-y-auto pr-1">
              <div
                v-for="(indicator, index) in reportIndicators"
                :key="`${indicator.name}-${index}`"
                class="flex items-center justify-between rounded-md border px-3 py-2 text-sm"
              >
                <span class="mr-3">{{ indicator.name }}</span>
                <Badge variant="secondary">{{ indicator.count }}</Badge>
              </div>
            </div>
          </div>
        </DialogContent>
      </Dialog>
    </PageContent>
  </Page>
</template>
