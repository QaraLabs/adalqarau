<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { Activity, CheckCircle2, XCircle, PlayCircle } from "lucide-vue-next";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/shared/ui/card";
import { Badge } from "@/shared/ui/badge";
import { Skeleton } from "@/shared/ui/skeleton";
import { api } from "@/shared/api";
import { RouteName } from "@/shared/router/pages";
import { formatRelativeTime } from "@/shared/lib/formatters";

const { data, isPending } = useQuery({
  queryKey: ["home", "my-activity"],
  queryFn: () => api.getMyActivity({ limit: 8 }),
});

const items = computed(() => data.value?.items || []);

const actionIcons = {
  resolved: CheckCircle2,
  rejected: XCircle,
  took_in_progress: PlayCircle,
} as const;

const actionColors = {
  resolved: "text-green-500 bg-green-500/10",
  rejected: "text-red-500 bg-red-500/10",
  took_in_progress: "text-blue-500 bg-blue-500/10",
} as const;

function getActionIcon(action: string) {
  return actionIcons[action as keyof typeof actionIcons] || Activity;
}

function getActionColor(action: string) {
  return (
    actionColors[action as keyof typeof actionColors] ||
    "text-muted-foreground bg-muted"
  );
}

const actionToStatus = {
  resolved: "INDICATOR_STATUS_DONE",
  rejected: "INDICATOR_STATUS_CANCELLED",
  took_in_progress: "INDICATOR_STATUS_IN_PROGRESS",
} as const;

function getIndicatorRoute(indicator: string, entityId: string, action: string) {
  return {
    name: RouteName.Indicator,
    params: { indicator },
    query: {
      search: entityId,
      status: actionToStatus[action as keyof typeof actionToStatus] || "INDICATOR_STATUS_UNSPECIFIED",
    },
  };
}
</script>

<template>
  <Card>
    <CardHeader class="pb-3">
      <div class="flex items-center gap-3">
        <div
          class="flex h-9 w-9 items-center justify-center rounded-lg bg-purple-500/10"
        >
          <Activity class="h-4 w-4 text-purple-500" />
        </div>
        <div>
          <CardTitle class="text-base">Моя активность</CardTitle>
          <CardDescription>История действий</CardDescription>
        </div>
      </div>
    </CardHeader>
    <CardContent>
      <!-- Loading state -->
      <template v-if="isPending">
        <div class="space-y-3">
          <div v-for="i in 4" :key="i" class="flex items-start gap-3">
            <Skeleton class="h-8 w-8 rounded-full" />
            <div class="flex-1 space-y-1">
              <Skeleton class="h-4 w-full" />
              <Skeleton class="h-3 w-1/3" />
            </div>
          </div>
        </div>
      </template>

      <!-- Empty state -->
      <template v-else-if="items.length === 0">
        <div class="py-8 text-center">
          <Activity class="mx-auto h-10 w-10 text-muted-foreground/50" />
          <p class="mt-2 text-sm text-muted-foreground">Нет активности</p>
          <p class="text-xs text-muted-foreground/70">
            Ваши действия появятся здесь
          </p>
        </div>
      </template>

      <!-- Activity list -->
      <template v-else>
        <div class="space-y-2">
            <component
              :is="item.indicator ? RouterLink : 'div'"
              v-for="item in items"
              :key="item.id"
              :to="
                item.indicator
                  ? getIndicatorRoute(item.indicator, item.entityId || '', item.action || '')
                  : undefined
              "
              class="flex items-center gap-3 rounded-lg p-2 transition-colors hover:bg-muted/50"
            >
              <!-- Icon -->
              <div
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full"
                :class="getActionColor(item.action || '')"
              >
                <component
                  :is="getActionIcon(item.action || '')"
                  class="h-4 w-4"
                />
              </div>

              <!-- Content -->
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <Badge variant="outline" class="shrink-0 font-mono text-xs">
                    #{{ item.entityId }}
                  </Badge>
                  <span class="truncate text-sm font-medium">
                    {{ item.actionLabel }}
                  </span>
                </div>
                <div
                  class="mt-1 flex items-center gap-2 text-xs text-muted-foreground"
                >
                  <span class="truncate">{{ item.entityLabel }}</span>
                  <template v-if="item.comment">
                    <span class="shrink-0 text-muted-foreground/50">·</span>
                    <span class="truncate italic">"{{ item.comment }}"</span>
                  </template>
                  <span class="shrink-0 text-muted-foreground/50">·</span>
                  <span class="shrink-0">{{
                    formatRelativeTime(item.timestamp || "")
                  }}</span>
                </div>
              </div>
            </component>
          </div>
      </template>
    </CardContent>
  </Card>
</template>
