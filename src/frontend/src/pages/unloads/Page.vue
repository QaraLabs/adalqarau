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

const {
  data,
  isFetching,
  isPending,
  refetch: refetchUnloads,
} = useQuery({
  queryKey: ["private", "unloads", username],
  queryFn: () => api.getUnloadsByLogin({ login: username.value }),
  refetchInterval: (query) => {
    // Poll every 5 seconds if there are pending items, otherwise 100 seconds
    const hasPending = query.state.data?.unloads?.some(
      (u) =>
        u.status === "UNLOAD_STATUS_PENDING" ||
        u.status === "UNLOAD_STATUS_PROCESSING",
    );
    return hasPending ? 5000 : 100000;
  },
});

const highlightedUnloadId = ref<string>();

const removeHighlight = async () => {
  highlightedUnloadId.value = undefined;
  await router.replace({ query: { ...route.query, unloadId: undefined } });
};

watch(data, (value) => {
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

const hasReports = computed(() => reportStore.reports.length > 0);
const hasUnloads = computed(() => (data.value?.unloads?.length ?? 0) > 0);
const isEmpty = computed(() => !hasReports.value && !hasUnloads.value);
</script>

<template>
  <Page>
    <PageHeader>
      <PageTitle>Выгрузки и отчеты</PageTitle>
    </PageHeader>
    <PageContent>
      <TableWrapper :is-pending="isPending">
        <!-- Empty state -->
        <template v-if="isEmpty && !isFetching">
          <EmptyState
            :icon="Download"
            title="Нет выгрузок и отчетов"
            description="Вы еще не создавали выгрузки данных или отчеты по компаниям. Перейдите в раздел индикаторов для экспорта данных или в поиск компаний для формирования отчетов."
          />
        </template>

        <div v-else class="space-y-6">
          <!-- Company Reports Section -->
          <div v-if="hasReports">
            <h3 class="mb-3 text-sm font-medium text-muted-foreground">
              Отчеты по компаниям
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
                  :key="`report-${index}`"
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
                          variant="link"
                          @click="reportStore.downloadReport(report)"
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

          <!-- Unloads Section -->
          <div v-if="hasUnloads">
            <h3
              v-if="hasReports"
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
              <TableBody :disabled="isFetching">
                <template
                  v-for="unload in data?.unloads"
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
