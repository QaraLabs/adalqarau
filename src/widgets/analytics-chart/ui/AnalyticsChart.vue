<script setup lang="ts">
import { computed, ref, type Ref } from "vue";
import { useQuery } from "@tanstack/vue-query";
import VChart from "vue-echarts";
import { use } from "echarts/core";
import { CanvasRenderer } from "echarts/renderers";
import { LineChart, BarChart, PieChart } from "echarts/charts";
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
} from "echarts/components";
import { Card, CardContent, CardHeader, CardTitle } from "@/shared/ui/card";
import { Button } from "@/shared/ui/button";
import { Skeleton } from "@/shared/ui/skeleton";
import { Code, X } from "lucide-vue-next";
import type { ChartConfig } from "../config";

// Register ECharts components
use([
  CanvasRenderer,
  LineChart,
  BarChart,
  PieChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
]);

const props = defineProps<{
  config: ChartConfig;
}>();

const emit = defineEmits<{
  (e: "show-json", data: unknown, title: string): void;
}>();

// Analytics data doesn't change frequently - use long cache times
const ANALYTICS_STALE_TIME = 30 * 60 * 1000; // 30 minutes
const ANALYTICS_GC_TIME = 60 * 60 * 1000; // 1 hour

const { data, isPending, isError } = useQuery({
  queryKey: computed(() => ["analytics", props.config.key]),
  queryFn: props.config.queryFn,
  staleTime: ANALYTICS_STALE_TIME,
  gcTime: ANALYTICS_GC_TIME,
});

// Click isolation - track which series is isolated
const isolatedSeriesName: Ref<string | null> = ref(null);

const baseChartOption = computed(() => {
  if (!data.value) return {};
  return props.config.transformer(data.value);
});

// Apply isolation filter to chart options
const chartOption = computed(() => {
  const options = baseChartOption.value;
  if (!isolatedSeriesName.value || !options.series) return options;

  // Filter series to only show isolated one
  const filteredSeries = (options.series as Array<{ name?: string }>).filter(
    (s) => s.name === isolatedSeriesName.value,
  );

  return {
    ...options,
    series: filteredSeries,
  };
});

// Handle chart click to isolate series
function handleChartClick(params: { seriesName?: string }) {
  if (params.seriesName && params.seriesName !== isolatedSeriesName.value) {
    isolatedSeriesName.value = params.seriesName;
  }
}

function resetIsolation() {
  isolatedSeriesName.value = null;
}
</script>

<template>
  <Card>
    <CardHeader
      class="flex flex-row items-center justify-between space-y-0 pb-2"
    >
      <div>
        <CardTitle class="text-base font-medium">
          {{ config.title }}
        </CardTitle>
        <p class="text-sm text-muted-foreground">
          {{ config.description }}
        </p>
      </div>
      <div class="flex items-center gap-1">
        <Button
          v-if="isolatedSeriesName"
          variant="outline"
          size="sm"
          class="h-8 gap-1 text-xs"
          @click="resetIsolation"
        >
          <X class="h-3 w-3" />
          {{ isolatedSeriesName }}
        </Button>
        <Button
          variant="ghost"
          size="icon"
          :disabled="isPending || isError"
          @click="emit('show-json', data, config.title)"
        >
          <Code class="h-4 w-4" />
        </Button>
      </div>
    </CardHeader>
    <CardContent>
      <Skeleton v-if="isPending" class="h-80 w-full" />
      <div
        v-else-if="isError"
        class="flex h-80 items-center justify-center text-muted-foreground"
      >
        Ошибка загрузки данных
      </div>
      <VChart
        v-else
        :option="chartOption"
        style="height: 320px; width: 100%"
        autoresize
        @click="handleChartClick"
      />
    </CardContent>
  </Card>
</template>
