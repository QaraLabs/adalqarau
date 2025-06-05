<script setup lang="ts">
import { ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { useRoute, useRouter } from "vue-router";
import { PageWrapper } from "@/entities/page";
import { UnloadPriorityBadge, UnloadStatusBadge } from "@/entities/unload";
import { RouteName } from "@/shared/lib/routes";
import { UNLOAD_INDICATOR_LABEL } from "@/shared/lib/bindings";
import { formatDate } from "@/shared/lib/formatters";
import { client } from "@/shared/api";
import { useUserStore } from "@/shared/stores/user";
import { Link } from "@/shared/ui/link";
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

const {
  data,
  isFetching,
  isPending,
  refetch: refetchUnloads,
} = useQuery({
  queryKey: ["private", "unloadAll", userStore.user],
  queryFn: async () => {
    const { data, error } = await client.GET("/v1/unload/{login}", {
      params: {
        path: { login: userStore.user?.login || "" },
      },
    });

    if (error) {
      throw error;
    }

    return data;
  },
  refetchInterval: 100 * 1000,
});

const highlightedUnloadId = ref<string>();

const removeHighlight = async () => {
  highlightedUnloadId.value = undefined;
  await router.replace({ query: { ...route.query, unloadId: undefined } });
};

watch(data, (value) => {
  highlightedUnloadId.value = route.query.unloadId as string;

  if (value && highlightedUnloadId.value) {
    setTimeout(() => {
      const el = document.getElementById(highlightedUnloadId.value!);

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
  <PageWrapper>
    <template #title>Выгрузки</template>
    <template #subtitle>
      <Link
        class="text-muted-foreground"
        :to="{ name: RouteName.Home }"
        underline
      >
        ← Индикаторы
      </Link>
    </template>
    <TableWrapper :is-pending>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead class="w-[40px]"> ID </TableHead>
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
              <TableCell>{{ unload.unloadId }}</TableCell>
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
                <div class="min-h-9">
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
  </PageWrapper>
</template>
