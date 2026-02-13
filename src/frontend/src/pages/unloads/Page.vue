<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { useRoute, useRouter } from "vue-router";
import { Download, Loader2, FileText, X, AlertCircle } from "lucide-vue-next";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import { EmptyState } from "@/shared/ui/empty-state";
import { UnloadPriorityBadge, UnloadStatusBadge } from "@/entities/unload";
import { UNLOAD_INDICATOR_LABEL } from "@/shared/lib/bindings";
import { formatDate } from "@/shared/lib/formatters";
import { api } from "@/shared/api";
import { useUserStore } from "@/shared/stores/user";
import { useReportStore } from "@/shared/stores/report";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import TableWrapper from "./ui/TableWrapper.vue";
import DownloadButton from "./ui/DownloadButton.vue";
import CancelButton from "./ui/CancelButton.vue";

const userStore = useUserStore();
const reportStore = useReportStore();

const route = useRoute();
const router = useRouter();

const username = computed(() => userStore.user?.username || "");

// ── Unloads query ──────────────────────────────────────────────
const {
  data: unloadsData,
  isFetching: unloadsFetching,
  isPending: unloadsPending,
  refetch: refetchUnloads,
} = useQuery({
  queryKey: ["private", "unloads", username],
  queryFn: () => api.getUnloadsByLogin({ login: username.value }),
  refetchInterval: (query) => {
    const hasPending = query.state.data?.unloads?.some(
      (u) =>
        u.status === "UNLOAD_STATUS_PENDING" ||
        u.status === "UNLOAD_STATUS_PROCESSING",
    );
    return hasPending ? 5000 : 100000;
  },
});

// ── Server reports query with progressive polling ──────────────
const reportPollInterval = ref(0);
const reportPollStart = ref(0);
const MAX_POLL_DURATION = 10 * 60 * 1000; // 10 min

function nextPollInterval(current: number): number {
  if (current === 0) return 1000;
  return Math.min(current * 2, 4000);
}

const { data: serverReportsData, isPending: serverReportsPending } = useQuery({
  queryKey: ["private", "my-reports"],
  queryFn: () => api.listMyCompanyReports(),
  refetchInterval: () => {
    if (reportPollInterval.value === 0) return false;
    const elapsed = Date.now() - reportPollStart.value;
    if (elapsed > MAX_POLL_DURATION) {
      reportPollInterval.value = 0;
      return false;
    }
    return reportPollInterval.value;
  },
});

// Start progressive polling when in-flight reports exist
watch(
  () => reportStore.reports.some((r) => r.status === "generating"),
  (hasGenerating) => {
    if (hasGenerating && reportPollInterval.value === 0) {
      reportPollStart.value = Date.now();
      reportPollInterval.value = 1000;
    }
    if (!hasGenerating) {
      reportPollInterval.value = 0;
    }
  },
  { immediate: true },
);

// Advance polling interval after each fetch
watch(serverReportsData, () => {
  if (reportPollInterval.value > 0) {
    reportPollInterval.value = nextPollInterval(reportPollInterval.value);
  }
});

// Reconcile in-flight store entries with server data
watch(serverReportsData, (data) => {
  if (!data?.reports?.length) return;
  const serverBins = new Set(data.reports.map((r) => r.bin));
  reportStore.reconcileWithServer(serverBins);
});

// ── Highlight logic for unloads ────────────────────────────────
const highlightedUnloadId = ref<string>();

const removeHighlight = async () => {
  highlightedUnloadId.value = undefined;
  await router.replace({ query: { ...route.query, unloadId: undefined } });
};

watch(unloadsData, (value) => {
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

// ── Computed helpers ───────────────────────────────────────────
const hasInFlightReports = computed(() => reportStore.reports.length > 0);
const hasServerReports = computed(
  () => (serverReportsData.value?.reports?.length ?? 0) > 0,
);
const hasUnloads = computed(
  () => (unloadsData.value?.unloads?.length ?? 0) > 0,
);
const isPending = computed(
  () => unloadsPending.value && serverReportsPending.value,
);
const isEmpty = computed(
  () =>
    !hasInFlightReports.value && !hasServerReports.value && !hasUnloads.value,
);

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
        <!-- Empty state -->
        <template v-if="isEmpty && !unloadsFetching">
          <EmptyState
            :icon="Download"
            title="Нет выгрузок и отчетов"
            description="Вы еще не создавали выгрузки данных или отчеты по компаниям. Перейдите в раздел индикаторов для экспорта данных или в поиск компаний для формирования отчетов."
          />
        </template>

        <div v-else class="space-y-6">
          <!-- In-flight Reports Section -->
          <div v-if="hasInFlightReports">
            <h3 class="mb-3 text-sm font-medium text-muted-foreground">
              Формируемые отчеты
            </h3>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead> Компания </TableHead>
                  <TableHead> БИН </TableHead>
                  <TableHead> Создано </TableHead>
                  <TableHead> Статус </TableHead>
                  <TableHead class="text-right"> </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow
                  v-for="(report, index) in reportStore.reports"
                  :key="`inflight-${index}`"
                >
                  <TableCell>
                    <div class="flex items-center gap-2">
                      <FileText class="h-4 w-4 text-muted-foreground" />
                      {{ report.companyName }}
                    </div>
                  </TableCell>
                  <TableCell class="font-mono text-sm">
                    {{ report.bin }}
                  </TableCell>
                  <TableCell>
                    {{
                      formatDate(report.createdAt.toISOString(), "shortDate")
                    }}
                  </TableCell>
                  <TableCell>
                    <Badge
                      v-if="report.status === 'generating'"
                      variant="secondary"
                      class="gap-1"
                    >
                      <Loader2 class="h-3 w-3 animate-spin" />
                      Формирование...
                    </Badge>
                    <Badge
                      v-else-if="report.status === 'completed'"
                      variant="default"
                      class="bg-green-600"
                    >
                      Готов
                    </Badge>
                    <Badge
                      v-else-if="report.status === 'failed'"
                      variant="destructive"
                      class="gap-1"
                    >
                      <AlertCircle class="h-3 w-3" />
                      Ошибка
                    </Badge>
                  </TableCell>
                  <TableCell class="text-right">
                    <div class="flex min-h-9 items-center justify-end gap-2">
                      <template v-if="report.status === 'generating'">
                        <span
                          class="flex items-center gap-2 text-sm text-muted-foreground"
                        >
                          <Loader2 class="h-4 w-4 animate-spin" />
                          <span>Обработка...</span>
                        </span>
                      </template>
                      <template v-else-if="report.status === 'completed'">
                        <Button
                          v-if="report.url"
                          variant="link"
                          @click="openReport(report.url!)"
                        >
                          Скачать
                        </Button>
                      </template>
                      <Button
                        v-if="report.status !== 'generating'"
                        variant="ghost"
                        size="icon"
                        @click="reportStore.removeReport(index)"
                      >
                        <X class="h-4 w-4" />
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>

          <!-- Server Reports Section -->
          <div v-if="hasServerReports">
            <h3 class="mb-3 text-sm font-medium text-muted-foreground">
              Отчеты по компаниям
            </h3>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead> БИН </TableHead>
                  <TableHead> Дата отчета </TableHead>
                  <TableHead> Индикаторы </TableHead>
                  <TableHead> Создано </TableHead>
                  <TableHead class="text-right"> </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow
                  v-for="report in serverReportsData?.reports"
                  :key="report.id"
                >
                  <TableCell class="font-mono text-sm">
                    {{ report.bin }}
                  </TableCell>
                  <TableCell>
                    {{ formatDate(report.reportDate, "shortDate") }}
                  </TableCell>
                  <TableCell>
                    <Badge variant="secondary">
                      {{
                        report.indicatorsScope === "all"
                          ? "Все"
                          : report.indicatorsScope
                      }}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    {{ formatDate(report.createdAt, "short") }}
                  </TableCell>
                  <TableCell class="text-right">
                    <Button variant="link" @click="openReport(report.url)">
                      Скачать
                    </Button>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>

          <!-- Unloads Section -->
          <div v-if="hasUnloads">
            <h3
              v-if="hasInFlightReports || hasServerReports"
              class="mb-3 text-sm font-medium text-muted-foreground"
            >
              Выгрузки данных
            </h3>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead> Индикатор </TableHead>
                  <TableHead> Запрос </TableHead>
                  <TableHead> Приоритет </TableHead>
                  <TableHead> Создано </TableHead>
                  <TableHead> Обновлено </TableHead>
                  <TableHead> Статус </TableHead>
                  <TableHead class="text-right"> </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody :disabled="unloadsFetching">
                <template
                  v-for="unload in unloadsData?.unloads"
                  :key="unload.unloadId"
                >
                  <TableRow
                    :id="unload.unloadId"
                    :class="{
                      'bg-secondary': highlightedUnloadId === unload.unloadId,
                    }"
                  >
                    <TableCell>
                      {{ UNLOAD_INDICATOR_LABEL[unload.indicator] }}
                    </TableCell>
                    <TableCell>
                      {{
                        unload.request.isFetchAll
                          ? "Все страницы"
                          : `${unload.request.page} страница, лимит ${unload.request.limit}`
                      }}{{
                        unload.request.searchText
                          ? Object.entries(unload.request.searchText || {})
                              .filter(([_, value]) => value.trim() !== "")
                              .map(
                                ([key, value]) => `, поиск: ${key}:"${value}"`,
                              )
                              .join("")
                          : ""
                      }}
                    </TableCell>
                    <TableCell>
                      <UnloadPriorityBadge :priority="unload.priority" />
                    </TableCell>
                    <TableCell>
                      {{ formatDate(unload.createdAt, "shortDate") }}
                    </TableCell>
                    <TableCell>
                      {{ formatDate(unload.updatedAt, "shortDate") }}
                    </TableCell>
                    <TableCell>
                      <UnloadStatusBadge :status="unload.status" />
                    </TableCell>
                    <TableCell class="text-right">
                      <div class="flex min-h-9 items-center justify-end gap-2">
                        <template
                          v-if="
                            unload.status === 'UNLOAD_STATUS_PENDING' ||
                            unload.status === 'UNLOAD_STATUS_PROCESSING'
                          "
                        >
                          <span
                            class="flex items-center gap-2 text-sm text-muted-foreground"
                          >
                            <Loader2 class="h-4 w-4 animate-spin" />
                            <span>Обработка...</span>
                          </span>
                          <CancelButton
                            :unload-id="unload.unloadId"
                            @refetch="refetchUnloads"
                          />
                        </template>
                        <template
                          v-else-if="
                            unload.status === 'UNLOAD_STATUS_FAILED' ||
                            unload.status === 'UNLOAD_STATUS_CANCELLED'
                          "
                        >
                          <!-- TODO: Add retry button -->
                        </template>
                        <template
                          v-else-if="
                            unload.status === 'UNLOAD_STATUS_COMPLETED'
                          "
                        >
                          <DownloadButton :unload-id="unload.unloadId" />
                        </template>
                        <template
                          v-else-if="
                            unload.status === 'UNLOAD_STATUS_UNSPECIFIED'
                          "
                        >
                          <!-- help -->
                        </template>
                      </div>
                    </TableCell>
                  </TableRow>
                </template>
              </TableBody>
            </Table>
          </div>
        </div>
      </TableWrapper>
    </PageContent>
  </Page>
</template>
