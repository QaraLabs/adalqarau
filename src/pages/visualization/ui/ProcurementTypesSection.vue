<script setup lang="ts">
import { computed, ref } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { FileText, RotateCcw } from "lucide-vue-next";
import type { EChartsOption } from "echarts";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/shared/ui/card";
import { BaseChart } from "@/shared/ui/chart";
import { Skeleton } from "@/shared/ui/skeleton";
import { Button } from "@/shared/ui/button";
import { api } from "@/shared/api";

const props = defineProps<{
  showCurrentYear: boolean;
  currentYear: number;
}>();

const { data, isPending } = useQuery({
  queryKey: ["visualization", "procurement-by-trade-method"],
  queryFn: () => api.getProcurementByTradeMethod({}),
  staleTime: 5 * 60 * 1000, // 5 minutes
  gcTime: 30 * 60 * 1000, // 30 minutes
});

// Chart refs for legend reset
const stackedBarChartRef = ref<InstanceType<typeof BaseChart> | null>(null);
const stackedAreaChartRef = ref<InstanceType<typeof BaseChart> | null>(null);

// Track if any legend items are deselected
const stackedBarHasSelection = ref(false);
const stackedAreaHasSelection = ref(false);

const handleStackedBarLegendChange = (selected: Record<string, boolean>) => {
  stackedBarHasSelection.value = Object.values(selected).some((v) => !v);
};

const handleStackedAreaLegendChange = (selected: Record<string, boolean>) => {
  stackedAreaHasSelection.value = Object.values(selected).some((v) => !v);
};

const resetStackedBarLegend = () => {
  stackedBarChartRef.value?.resetLegendSelection();
  stackedBarHasSelection.value = false;
};

const resetStackedAreaLegend = () => {
  stackedAreaChartRef.value?.resetLegendSelection();
  stackedAreaHasSelection.value = false;
};

// Color palette for trade methods
const tradeMethodColors = [
  "#3b82f6", // blue
  "#10b981", // green
  "#f59e0b", // amber
  "#ef4444", // red
  "#8b5cf6", // violet
  "#ec4899", // pink
  "#06b6d4", // cyan
  "#84cc16", // lime
  "#f97316", // orange
  "#6366f1", // indigo
];

const stackedBarChartOption = computed<EChartsOption>(() => {
  if (!data.value?.tradeMethods) return {};

  // Get all years
  const allYears = new Set<number>();
  data.value.tradeMethods.forEach((tm) => {
    tm.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });

  // Filter years based on showCurrentYear toggle
  let years = Array.from(allYears).sort((a, b) => a - b);
  if (!props.showCurrentYear) {
    years = years.filter((y) => y !== props.currentYear);
  }

  const series = data.value.tradeMethods.map((tm, i) => {
    const yearMap = new Map(tm.years?.map((y) => [y.year, y.count]) || []);
    const seriesData = years.map((y) => Number(yearMap.get(y) || 0));

    return {
      name: tm.tradeMethod || `Способ ${i + 1}`,
      type: "bar" as const,
      stack: "total",
      emphasis: { focus: "series" as const },
      data: seriesData,
      itemStyle: { color: tradeMethodColors[i % tradeMethodColors.length] },
    };
  });

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      formatter: (params) => {
        if (!Array.isArray(params)) return "";
        const items = params as unknown as Array<{
          marker: string;
          seriesName: string;
          value: number;
          axisValue: string;
        }>;
        const year = items[0]?.axisValue || "";
        let html = `<strong>${year}</strong><br/>`;
        // Filter out items with zero values
        items
          .filter((item) => item.value > 0)
          .forEach((item) => {
            html += `${item.marker} ${item.seriesName}: ${item.value}<br/>`;
          });
        return html;
      },
    },
    legend: {
      bottom: 0,
      type: "scroll",
    },
    grid: {
      left: "3%",
      right: "4%",
      bottom: "15%",
      containLabel: true,
    },
    xAxis: {
      type: "category",
      data: years,
    },
    yAxis: {
      type: "value",
      axisLabel: {
        formatter: (value: number) => {
          if (value >= 1000) return `${(value / 1000).toFixed(0)}K`;
          return String(value);
        },
      },
    },
    series,
  };
});

const stackedAreaChartOption = computed<EChartsOption>(() => {
  if (!data.value?.tradeMethods) return {};

  // Get all years
  const allYears = new Set<number>();
  data.value.tradeMethods.forEach((tm) => {
    tm.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });

  // Filter years based on showCurrentYear toggle
  let years = Array.from(allYears).sort((a, b) => a - b);
  if (!props.showCurrentYear) {
    years = years.filter((y) => y !== props.currentYear);
  }

  // Calculate totals per year for percentage
  const yearTotals = new Map<number, number>();
  years.forEach((year) => {
    let total = 0;
    data.value?.tradeMethods?.forEach((tm) => {
      const yData = tm.years?.find((y) => y.year === year);
      total += Number(yData?.count || 0);
    });
    yearTotals.set(year, total);
  });

  const series = data.value.tradeMethods.map((tm, i) => {
    const yearMap = new Map(tm.years?.map((y) => [y.year, y.count]) || []);
    const seriesData = years.map((y) => {
      const count = Number(yearMap.get(y) || 0);
      const total = yearTotals.get(y) || 1;
      return Number(((count / total) * 100).toFixed(2));
    });

    return {
      name: tm.tradeMethod || `Способ ${i + 1}`,
      type: "line" as const,
      stack: "Total",
      areaStyle: {},
      emphasis: { focus: "series" as const },
      data: seriesData,
      itemStyle: { color: tradeMethodColors[i % tradeMethodColors.length] },
    };
  });

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "cross" },
      formatter: (params) => {
        if (!Array.isArray(params)) return "";
        const items = params as unknown as Array<{
          marker: string;
          seriesName: string;
          value: number;
          axisValue: string;
        }>;
        const year = items[0]?.axisValue || "";
        let html = `<strong>${year}</strong><br/>`;
        // Filter out items with zero percentage
        items
          .filter((item) => item.value > 0)
          .forEach((item) => {
            html += `${item.marker} ${item.seriesName}: ${item.value}%<br/>`;
          });
        return html;
      },
    },
    legend: {
      bottom: 0,
      type: "scroll" as const,
    },
    grid: {
      left: "3%",
      right: "4%",
      bottom: "15%",
      containLabel: true,
    },
    xAxis: {
      type: "category",
      data: years,
      boundaryGap: false,
    },
    yAxis: {
      type: "value",
      max: 100,
      axisLabel: {
        formatter: "{value}%",
      },
    },
    series,
  };
});
</script>

<template>
  <section>
    <div class="mb-4 flex items-center gap-2">
      <FileText class="h-5 w-5 text-primary" />
      <h2 class="text-lg font-semibold">Способы закупки</h2>
    </div>

    <div class="grid gap-6 lg:grid-cols-2">
      <!-- Stacked Bar Chart -->
      <Card>
        <CardHeader class="flex-row items-center justify-between space-y-0">
          <div>
            <CardTitle>Партнерства по способам закупки</CardTitle>
            <CardDescription>
              Распределение партнерств по годам и способам
            </CardDescription>
          </div>
          <Button
            v-if="stackedBarHasSelection"
            variant="outline"
            size="sm"
            @click="resetStackedBarLegend"
          >
            <RotateCcw class="mr-1 h-3 w-3" />
            Сбросить
          </Button>
        </CardHeader>
        <CardContent>
          <template v-if="isPending">
            <Skeleton class="h-[400px] w-full" />
          </template>
          <template v-else>
            <BaseChart
              ref="stackedBarChartRef"
              :option="stackedBarChartOption"
              height="400px"
              @legend-select-changed="handleStackedBarLegendChange"
            />
          </template>
        </CardContent>
      </Card>

      <!-- Stacked Area Chart (Normalized) -->
      <Card>
        <CardHeader class="flex-row items-center justify-between space-y-0">
          <div>
            <CardTitle>Доля способов закупки</CardTitle>
            <CardDescription> Процентное соотношение по годам </CardDescription>
          </div>
          <Button
            v-if="stackedAreaHasSelection"
            variant="outline"
            size="sm"
            @click="resetStackedAreaLegend"
          >
            <RotateCcw class="mr-1 h-3 w-3" />
            Сбросить
          </Button>
        </CardHeader>
        <CardContent>
          <template v-if="isPending">
            <Skeleton class="h-[400px] w-full" />
          </template>
          <template v-else>
            <BaseChart
              ref="stackedAreaChartRef"
              :option="stackedAreaChartOption"
              height="400px"
              @legend-select-changed="handleStackedAreaLegendChange"
            />
          </template>
        </CardContent>
      </Card>
    </div>
  </section>
</template>
