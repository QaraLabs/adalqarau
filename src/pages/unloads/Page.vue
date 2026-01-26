<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { useRoute, useRouter } from "vue-router";
import { Download, Loader2 } from "lucide-vue-next";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import { EmptyState } from "@/shared/ui/empty-state";
import { UnloadPriorityBadge, UnloadStatusBadge } from "@/entities/unload";
import { UNLOAD_INDICATOR_LABEL } from "@/shared/lib/bindings";
import { formatDate } from "@/shared/lib/formatters";
import { api } from "@/shared/api";
import { useUserStore } from "@/shared/stores/user";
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
</script>

<template>
  <Page>
    <PageHeader>
      <PageTitle>Выгрузки</PageTitle>
    </PageHeader>
    <PageContent>
      <TableWrapper :is-pending="isPending">
        <!-- Empty state -->
        <template v-if="!data?.unloads?.length">
          <EmptyState
            :icon="Download"
            title="Нет выгрузок"
            description="Вы еще не создавали выгрузки данных. Перейдите в раздел индикаторов и нажмите кнопку выгрузки для экспорта данных."
          />
        </template>

        <!-- Data table -->
        <Table v-else>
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
            <template v-for="unload in data?.unloads" :key="unload.unloadId">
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
                          .map(([key, value]) => `, поиск: ${key}:"${value}"`)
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
                      v-else-if="unload.status === 'UNLOAD_STATUS_COMPLETED'"
                    >
                      <DownloadButton :unload-id="unload.unloadId" />
                    </template>
                    <template
                      v-else-if="unload.status === 'UNLOAD_STATUS_UNSPECIFIED'"
                    >
                      <!-- help -->
                    </template>
                  </div>
                </TableCell>
              </TableRow>
            </template>
          </TableBody>
        </Table>
      </TableWrapper>
    </PageContent>
  </Page>
</template>
