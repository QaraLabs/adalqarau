<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { Briefcase, PlayCircle } from "lucide-vue-next";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/shared/ui/card";
import { Badge } from "@/shared/ui/badge";
import { Skeleton } from "@/shared/ui/skeleton";
import { ErrorState } from "@/shared/ui/error-state";
import { api } from "@/shared/api";
import { RouteName } from "@/shared/router/pages";
import {
  INDICATOR_LABEL,
  BACKEND_INDICATOR_LABEL,
} from "@/shared/lib/bindings";
import { formatRelativeTime } from "@/shared/lib/formatters";

const { data, isPending, isError, refetch } = useQuery({
  queryKey: ["home", "my-tasks"],
  queryFn: () => api.getMyTasks({ limit: 5 }),
});

const tasks = computed(() => data.value?.tasks || []);
const total = computed(() => Number(data.value?.total || 0));

function getIndicatorLabel(indicator: string) {
  return (
    BACKEND_INDICATOR_LABEL[indicator] ||
    INDICATOR_LABEL[indicator as keyof typeof INDICATOR_LABEL] ||
    indicator
  );
}

function getIndicatorRoute(indicator: string, entityId: number | string) {
  return {
    name: RouteName.Indicator,
    params: { indicator },
    query: { search: String(entityId), status: "INDICATOR_STATUS_IN_PROGRESS" },
  };
}
</script>

<template>
  <Card>
    <CardHeader class="pb-3">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-3">
          <div
            class="flex h-9 w-9 items-center justify-center rounded-lg bg-blue-500/10"
          >
            <Briefcase class="h-4 w-4 text-blue-500" />
          </div>
          <div>
            <CardTitle class="text-base">Мои задачи</CardTitle>
            <CardDescription>Записи в работе</CardDescription>
          </div>
        </div>
        <Badge v-if="total > 0" variant="secondary">
          {{ total }}
        </Badge>
      </div>
    </CardHeader>
    <CardContent>
      <!-- Loading state -->
      <template v-if="isPending">
        <div class="space-y-1">
          <div v-for="i in 3" :key="i" class="flex items-center gap-3 p-2">
            <Skeleton class="h-7 w-7 rounded-full" />
            <div class="flex-1 space-y-1">
              <Skeleton class="h-4 w-3/4" />
              <Skeleton class="h-3 w-1/2" />
            </div>
          </div>
        </div>
      </template>

      <!-- Error state -->
      <ErrorState
        v-else-if="isError"
        class="min-h-[200px]"
        description="Не удалось загрузить задачи"
        @retry="refetch()"
      />

      <!-- Empty state -->
      <template v-else-if="tasks.length === 0">
        <div class="py-8 text-center">
          <Briefcase class="mx-auto h-10 w-10 text-muted-foreground/50" />
          <p class="mt-2 text-sm text-muted-foreground">Нет задач в работе</p>
          <p class="text-xs text-muted-foreground/70">
            Возьмите запись в работу на странице индикатора
          </p>
        </div>
      </template>

      <!-- Tasks list -->
      <template v-else>
        <div class="space-y-1">
          <RouterLink
            v-for="task in tasks"
            :key="`${task.indicator}-${task.entityId}`"
            :to="getIndicatorRoute(task.indicator || '', task.entityId || '')"
            class="flex items-center gap-3 rounded-lg p-2 transition-colors hover:bg-muted/50"
          >
            <!-- Icon -->
            <div
              class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-blue-500/10 text-blue-500"
            >
              <PlayCircle class="h-4 w-4" />
            </div>

            <!-- Content -->
            <div class="min-w-0 flex-1">
              <p class="text-sm">
                <span class="font-medium">#{{ task.entityId }}</span>
              </p>
              <div
                class="flex items-center gap-2 text-xs text-muted-foreground"
              >
                <span class="truncate">{{
                  getIndicatorLabel(task.indicator || "")
                }}</span>
                <span class="text-muted-foreground/50">|</span>
                <span class="shrink-0">{{
                  formatRelativeTime(task.assignedAt || "")
                }}</span>
              </div>
            </div>
          </RouterLink>
        </div>
      </template>
    </CardContent>
  </Card>
</template>
