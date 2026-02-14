<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { Scale, CheckCircle2, XCircle, MessageSquare } from "lucide-vue-next";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/shared/ui/card";
import { Skeleton } from "@/shared/ui/skeleton";
import { ErrorState } from "@/shared/ui/error-state";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/shared/ui/tooltip";
import { api } from "@/shared/api";
import { RouteName } from "@/shared/router/pages";
import { formatRelativeTime } from "@/shared/lib/formatters";
import { useUserStore } from "@/shared/stores/user";

const userStore = useUserStore();

const isAdmin = computed(() =>
  userStore.user?.roles?.includes("USER_ROLE_ADMIN"),
);

const { data, isPending, isError, refetch } = useQuery({
  queryKey: ["home", "recent-decisions"],
  queryFn: () => api.getRecentDecisions({ limit: 10 }),
});

const items = computed(() => data.value?.items || []);

// Get region name from first item for non-admin description
const userRegionName = computed(() => {
  if (isAdmin.value) return null;
  const firstItem = items.value[0];
  return firstItem?.regionName || null;
});

const description = computed(() => {
  if (isAdmin.value) {
    return "Последние решения по всем регионам";
  }
  if (userRegionName.value) {
    return `Решено или отклонено в ${userRegionName.value}`;
  }
  return "Решено или отклонено командой";
});

function getActionLabel(status: string) {
  return status === "RESOLVED" ? "Решено" : "Отклонено";
}

function getIndicatorRoute(
  indicator: string,
  entityId: number | string,
  itemStatus: string,
) {
  return {
    name: RouteName.Indicator,
    params: { indicator },
    query: {
      search: String(entityId),
      status:
        itemStatus === "RESOLVED"
          ? "INDICATOR_STATUS_DONE"
          : "INDICATOR_STATUS_CANCELLED",
    },
  };
}
</script>

<template>
  <Card>
    <CardHeader class="pb-3">
      <div class="flex items-center gap-3">
        <div
          class="flex h-9 w-9 items-center justify-center rounded-lg bg-amber-500/10"
        >
          <Scale class="h-4 w-4 text-amber-500" />
        </div>
        <div>
          <CardTitle class="text-base">Последние решения</CardTitle>
          <CardDescription>{{ description }}</CardDescription>
        </div>
      </div>
    </CardHeader>
    <CardContent>
      <!-- Loading state -->
      <template v-if="isPending">
        <div class="space-y-1">
          <div v-for="i in 5" :key="i" class="flex items-center gap-3 p-2">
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
        description="Не удалось загрузить решения"
        @retry="refetch()"
      />

      <!-- Empty state -->
      <template v-else-if="items.length === 0">
        <div class="py-8 text-center">
          <Scale class="mx-auto h-10 w-10 text-muted-foreground/50" />
          <p class="mt-2 text-sm text-muted-foreground">Нет решений</p>
          <p class="text-xs text-muted-foreground/70">
            Решения команды появятся здесь
          </p>
        </div>
      </template>

      <!-- Decisions list -->
      <template v-else>
        <div class="space-y-1">
          <RouterLink
            v-for="item in items"
            :key="`${item.indicator}-${item.entityId}`"
            :to="
              getIndicatorRoute(
                item.indicator || '',
                item.entityId || '',
                item.status || '',
              )
            "
            class="flex items-center gap-3 rounded-lg p-2 transition-colors hover:bg-muted/50"
          >
            <!-- Icon -->
            <div
              class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full"
              :class="
                item.status === 'RESOLVED'
                  ? 'bg-green-500/10 text-green-500'
                  : 'bg-red-500/10 text-red-500'
              "
            >
              <CheckCircle2 v-if="item.status === 'RESOLVED'" class="h-4 w-4" />
              <XCircle v-else class="h-4 w-4" />
            </div>

            <!-- Content -->
            <div class="min-w-0 flex-1">
              <p class="text-sm">
                <span class="font-medium">{{
                  getActionLabel(item.status || "")
                }}</span>
                {{ " " }}
                <span class="text-muted-foreground">#{{ item.entityId }}</span>
              </p>
              <div
                class="flex items-center gap-2 text-xs text-muted-foreground"
              >
                <span class="truncate">{{ item.indicatorLabel }}</span>
                <span class="text-muted-foreground/50">|</span>
                <span>{{ item.resolvedBy }}</span>
                <span class="text-muted-foreground/50">|</span>
                <span class="shrink-0">{{
                  formatRelativeTime(item.resolvedAt || "")
                }}</span>
              </div>
            </div>

            <!-- Comment indicator -->
            <TooltipProvider v-if="item.comment">
              <Tooltip>
                <TooltipTrigger as-child>
                  <div class="shrink-0 text-muted-foreground">
                    <MessageSquare class="h-4 w-4" />
                  </div>
                </TooltipTrigger>
                <TooltipContent>
                  <p class="max-w-xs">{{ item.comment }}</p>
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </RouterLink>
        </div>
      </template>
    </CardContent>
  </Card>
</template>
