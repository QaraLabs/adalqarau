<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import VChart from "vue-echarts";
import { use } from "echarts/core";
import { CanvasRenderer } from "echarts/renderers";
import { BarChart } from "echarts/charts";
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
} from "echarts/components";
import type { ComposeOption } from "echarts/core";
import type { BarSeriesOption } from "echarts/charts";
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
  BarChart,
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
  | BarSeriesOption
>;

const props = defineProps<{
  year?: number;
}>();

const { data, isPending } = useQuery({
  queryKey: computed(() => ["indicators-by-region", props.year]),
  queryFn: () =>
    api.getIndicatorsByRegion({
      year: props.year,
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
  if (!data.value?.regions) {
    return {};
  }

  // Sort regions by total flags count
  const sortedRegions = [...data.value.regions].sort((a, b) => {
    const totalA =
      a.indicators?.reduce((sum, ind) => sum + Number(ind.count || 0), 0) || 0;
    const totalB =
      b.indicators?.reduce((sum, ind) => sum + Number(ind.count || 0), 0) || 0;
    return totalB - totalA;
  });

  const regionNames = sortedRegions.map((r) => r.regionName || `Region ${r.regionId}`);

  // Get indicator names from first region
  const indicatorNames =
    sortedRegions[0]?.indicators?.map((i) => i.label || i.indicator || "") || [];

  // Build series for each indicator
  const series: BarSeriesOption[] = (sortedRegions[0]?.indicators || []).map(
    (ind, index) => ({
      name: ind.label || ind.indicator,
      type: "bar",
      stack: "total",
      emphasis: {
        focus: "series",
      },
      data: sortedRegions.map((region) => {
        const indicator = region.indicators?.[index];
        return Number(indicator?.count || 0);
      }),
      itemStyle: {
        color: indicatorColors[ind.indicator || ""] || "#64748b",
      },
    })
  );

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: {
        type: "shadow",
      },
    },
    legend: {
      type: "scroll",
      bottom: 0,
      data: indicatorNames,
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
      data: regionNames,
      axisLabel: {
        rotate: 45,
        fontSize: 10,
      },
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
      <CardTitle>Regional Distribution (Figure 3)</CardTitle>
    </CardHeader>
    <CardContent class="px-6">
      <div v-if="isPending" class="flex h-96 items-center justify-center">
        <div class="text-muted-foreground">Loading...</div>
      </div>
      <VChart
        v-else
        :option="chartOption"
        class="h-96 w-full"
        autoresize
      />
    </CardContent>
  </Card>
</template>
