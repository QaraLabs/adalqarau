<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { Briefcase, ArrowRight } from "lucide-vue-next";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/shared/ui/card";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { Skeleton } from "@/shared/ui/skeleton";
import { api } from "@/shared/api";
import { RouteName } from "@/shared/router/pages";
import { INDICATOR_LABEL } from "@/shared/lib/bindings";
import { formatRelativeTime } from "@/shared/lib/formatters";

const { data, isPending } = useQuery({
  queryKey: ["home", "my-tasks"],
  queryFn: () => api.getMyTasks({ limit: 5 }),
});

const tasks = computed(() => data.value?.tasks || []);
const total = computed(() => Number(data.value?.total || 0));

function getIndicatorLabel(indicator: string) {
  return (
    INDICATOR_LABEL[indicator as keyof typeof INDICATOR_LABEL] || indicator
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
    <CardContent class="space-y-2">
      <!-- Loading state -->
      <template v-if="isPending">
        <div v-for="i in 3" :key="i" class="flex items-center gap-3 p-2">
          <Skeleton class="h-10 w-10 rounded" />
          <div class="flex-1 space-y-1.5">
            <Skeleton class="h-4 w-3/4" />
            <Skeleton class="h-3 w-1/2" />
          </div>
        </div>
      </template>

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
        <RouterLink
          v-for="task in tasks"
          :key="`${task.indicator}-${task.entityId}`"
          :to="getIndicatorRoute(task.indicator || '', task.entityId || '')"
          class="flex items-center gap-3 rounded-lg p-2 transition-colors hover:bg-muted/50"
        >
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <Badge variant="outline" class="shrink-0 font-mono text-xs">
                #{{ task.entityId }}
              </Badge>
              <span class="truncate text-sm font-medium">
                {{ task.description }}
              </span>
            </div>
            <div
              class="mt-1 flex items-center gap-2 text-xs text-muted-foreground"
            >
              <span class="truncate">{{
                getIndicatorLabel(task.indicator || "")
              }}</span>
              <span class="shrink-0">{{ task.mainValue }}</span>
              <span class="shrink-0 text-muted-foreground/50">·</span>
              <span class="shrink-0">{{
                formatRelativeTime(task.assignedAt || "")
              }}</span>
            </div>
          </div>
        </RouterLink>

        <!-- View all button -->
        <Button
          v-if="total > tasks.length"
          variant="ghost"
          class="w-full"
          as-child
        >
          <RouterLink :to="{ name: RouteName.Indicators }">
            Показать все
            <ArrowRight class="ml-1 h-4 w-4" />
          </RouterLink>
        </Button>
      </template>
    </CardContent>
  </Card>
</template>
