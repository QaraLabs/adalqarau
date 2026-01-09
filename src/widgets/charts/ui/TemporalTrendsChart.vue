<script setup lang="ts">
import { computed, ref } from "vue";
import { useQuery } from "@tanstack/vue-query";
import VChart from "vue-echarts";
import { use } from "echarts/core";
import { CanvasRenderer } from "echarts/renderers";
import { LineChart } from "echarts/charts";
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
} from "echarts/components";
import type { ComposeOption } from "echarts/core";
import type { LineSeriesOption } from "echarts/charts";
import type {
  TitleComponentOption,
  TooltipComponentOption,
  LegendComponentOption,
  GridComponentOption,
} from "echarts/components";
import { api } from "@/shared/api";
import { Card, CardContent, CardHeader, CardTitle } from "@/shared/ui/card";

// Register ECharts components
use([
  CanvasRenderer,
  LineChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
]);

type EChartsOption = ComposeOption<
  | TitleComponentOption
  | TooltipComponentOption
  | LegendComponentOption
  | GridComponentOption
  | LineSeriesOption
>;

const props = defineProps<{
  fromYear?: number;
  toYear?: number;
}>();

const { data, isPending } = useQuery({
  queryKey: computed(() => ["indicators-by-year", props.fromYear, props.toYear]),
  queryFn: () =>
    api.getIndicatorsByYear({
      fromYear: props.fromYear,
      toYear: props.toYear,
    }),
});

// Color palette for indicators
const indicatorColors: Record<string, string> = {
  CONTRACT_DIFF: "#3b82f6", // blue
  DUMPING_CONTRACT: "#ef4444", // red
  MINIMAL_DUMPING_CONTRACT: "#f97316", // orange
  PROBLEMATIC_CONTRACT: "#eab308", // yellow
  CUSTOMER_SUPPLIER_PAIR: "#22c55e", // green
  FREQUENT_COBIDDERS: "#8b5cf6", // purple
  ANOMALOUS_PRICES: "#ec4899", // pink
};

const chartOption = computed<EChartsOption>(() => {
  if (!data.value?.indicators) {
    return {};
  }

  // Collect all unique years
  const allYears = new Set<number>();
  data.value.indicators.forEach((indicator) => {
    indicator.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });
  const years = Array.from(allYears).sort((a, b) => a - b);

  // Build series for each indicator
  const series: LineSeriesOption[] = data.value.indicators.map((indicator) => {
    const yearMap = new Map<number, number>();
    indicator.years?.forEach((y) => {
      if (y.year && y.count !== undefined) {
        yearMap.set(y.year, Number(y.count));
      }
    });

    return {
      name: indicator.label || indicator.indicator,
      type: "line",
      smooth: true,
      data: years.map((year) => yearMap.get(year) || 0),
      itemStyle: {
        color: indicatorColors[indicator.indicator || ""] || "#64748b",
      },
      lineStyle: {
        width: 2,
      },
    };
  });

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: {
        type: "cross",
      },
    },
    legend: {
      type: "scroll",
      bottom: 0,
      data: data.value.indicators.map((i) => i.label || i.indicator || ""),
    },
    grid: {
      left: "3%",
      right: "4%",
      bottom: "15%",
      top: "3%",
      containLabel: true,
    },
    xAxis: {
      type: "category",
      boundaryGap: false,
      data: years.map(String),
    },
    yAxis: {
      type: "value",
      axisLabel: {
        formatter: (value: number) => {
          if (value >= 1000) {
            return (value / 1000).toFixed(0) + "K";
          }
          return value.toString();
        },
      },
    },
    series,
  };
});
</script>

<template>
  <Card>
    <CardHeader class="px-6">
      <CardTitle>Temporal Trends (Figure 2)</CardTitle>
    </CardHeader>
    <CardContent class="px-6">
      <div v-if="isPending" class="flex h-80 items-center justify-center">
        <div class="text-muted-foreground">Loading...</div>
      </div>
      <VChart
        v-else
        :option="chartOption"
        class="h-80 w-full"
        autoresize
      />
    </CardContent>
  </Card>
</template>
