<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import {
  Clock,
  PlayCircle,
  CheckCircle2,
  XCircle,
  RefreshCw,
} from "lucide-vue-next";
import { Card, CardHeader, CardTitle, CardContent } from "@/shared/ui/card";
import { Badge } from "@/shared/ui/badge";
import { RouteName } from "@/shared/router/pages";
import type { components } from "@/shared/api/schema";
import { formatRelativeTime } from "@/shared/lib/formatters";

type IndicatorSummary = components["schemas"]["home.v1.IndicatorSummary"];

const props = defineProps<{
  indicator: IndicatorSummary;
}>();

const indicatorRoute = computed(() => ({
  name: RouteName.Indicator,
  params: { indicator: props.indicator.indicator },
}));

const total = computed(() => {
  const i = props.indicator;
  return (
    Number(i.pending || 0) +
    Number(i.inProgress || 0) +
    Number(i.resolved || 0) +
    Number(i.rejected || 0)
  );
});

const lastUpdatedText = computed(() => {
  if (!props.indicator.lastUpdated) return null;
  return formatRelativeTime(props.indicator.lastUpdated);
});
</script>

<template>
  <RouterLink :to="indicatorRoute" class="block">
    <Card
      class="h-full cursor-pointer transition-all hover:border-primary/50 hover:shadow-md"
    >
      <CardHeader class="pb-2">
        <div class="flex items-start justify-between gap-2">
          <CardTitle class="text-sm leading-tight font-medium">
            {{ indicator.label }}
          </CardTitle>
          <Badge variant="secondary" class="shrink-0">
            {{ total }}
          </Badge>
        </div>
      </CardHeader>
      <CardContent class="space-y-3">
        <!-- Status grid -->
        <div class="grid grid-cols-2 gap-2 text-xs">
          <div
            class="flex items-center justify-between gap-2 rounded-md bg-amber-500/10 px-2 py-1.5"
          >
            <div class="flex items-center gap-1.5">
              <Clock class="h-3.5 w-3.5 text-amber-500" />
              <span class="text-muted-foreground">Ожидает</span>
            </div>
            <span class="font-medium tabular-nums">
              {{ indicator.pending || 0 }}
            </span>
          </div>
          <div
            class="flex items-center justify-between gap-2 rounded-md bg-blue-500/10 px-2 py-1.5"
          >
            <div class="flex items-center gap-1.5">
              <PlayCircle class="h-3.5 w-3.5 text-blue-500" />
              <span class="text-muted-foreground">В работе</span>
            </div>
            <span class="font-medium tabular-nums">
              {{ indicator.inProgress || 0 }}
            </span>
          </div>
          <div
            class="flex items-center justify-between gap-2 rounded-md bg-green-500/10 px-2 py-1.5"
          >
            <div class="flex items-center gap-1.5">
              <CheckCircle2 class="h-3.5 w-3.5 text-green-500" />
              <span class="text-muted-foreground">Решено</span>
            </div>
            <span class="font-medium tabular-nums">
              {{ indicator.resolved || 0 }}
            </span>
          </div>
          <div
            class="flex items-center justify-between gap-2 rounded-md bg-red-500/10 px-2 py-1.5"
          >
            <div class="flex items-center gap-1.5">
              <XCircle class="h-3.5 w-3.5 text-red-500" />
              <span class="text-muted-foreground">Отклонено</span>
            </div>
            <span class="font-medium tabular-nums">
              {{ indicator.rejected || 0 }}
            </span>
          </div>
        </div>

        <!-- Last updated -->
        <div
          v-if="lastUpdatedText"
          class="flex items-center gap-1.5 text-xs text-muted-foreground"
        >
          <RefreshCw class="h-3 w-3" />
          <span>Обновлено {{ lastUpdatedText }}</span>
        </div>
      </CardContent>
    </Card>
  </RouterLink>
</template>
