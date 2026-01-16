<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { AlertTriangle } from "lucide-vue-next";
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
import { api } from "@/shared/api";

const { data: indicatorsData, isPending: indicatorsPending } = useQuery({
  queryKey: ["visualization", "indicators-by-year"],
  queryFn: () => api.getIndicatorsByYear({}),
});

const { data: statusData, isPending: statusPending } = useQuery({
  queryKey: ["visualization", "indicator-status-distribution"],
  queryFn: () => api.getIndicatorStatusDistribution({}),
});

const { data: cobiddersData, isPending: cobiddersPending } = useQuery({
  queryKey: ["visualization", "high-risk-cobidders"],
  queryFn: () => api.getHighRiskCobidders({ threshold: 70, participantCount: 2 }),
});

const isPending = computed(
  () => indicatorsPending.value || statusPending.value || cobiddersPending.value,
);

// Color palette for indicators
const indicatorColors = [
  "#3b82f6", // blue
  "#10b981", // green
  "#f59e0b", // amber
  "#ef4444", // red
  "#8b5cf6", // violet
  "#ec4899", // pink
  "#06b6d4", // cyan
  "#84cc16", // lime
];

const indicatorTrendsChartOption = computed<EChartsOption>(() => {
  if (!indicatorsData.value?.indicators) return {};

  const allYears = new Set<number>();
  indicatorsData.value.indicators.forEach((ind) => {
    ind.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });
  const years = Array.from(allYears).sort((a, b) => a - b);

  const series = indicatorsData.value.indicators.map((ind, i) => {
    const yearMap = new Map(ind.years?.map((y) => [y.year, y.count]) || []);
    const data = years.map((y) => Number(yearMap.get(y) || 0));

    return {
      name: ind.label || ind.indicator || `Indicator ${i + 1}`,
      type: "line" as const,
      data,
      smooth: true,
      itemStyle: { color: indicatorColors[i % indicatorColors.length] },
      symbol: "circle",
      symbolSize: 6,
    };
  });

  return {
    tooltip: {
      trigger: "axis",
    },
    legend: {
      data: indicatorsData.value.indicators.map(
        (ind) => ind.label || ind.indicator || "",
      ).filter(Boolean),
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

const statusDistributionChartOption = computed<EChartsOption>(() => {
  if (!statusData.value) return {};

  const data = [
    {
      value: Number(statusData.value.pending || 0),
      name: "Ожидает",
      itemStyle: { color: "#f59e0b" },
    },
    {
      value: Number(statusData.value.inProgress || 0),
      name: "В работе",
      itemStyle: { color: "#3b82f6" },
    },
    {
      value: Number(statusData.value.resolved || 0),
      name: "Решено",
      itemStyle: { color: "#10b981" },
    },
    {
      value: Number(statusData.value.rejected || 0),
      name: "Отклонено",
      itemStyle: { color: "#6b7280" },
    },
  ];

  return {
    tooltip: {
      trigger: "item",
      formatter: "{b}: {c} ({d}%)",
    },
    legend: {
      orient: "vertical",
      left: "left",
      top: "center",
    },
    series: [
      {
        name: "Статусы",
        type: "pie",
        radius: ["40%", "70%"],
        center: ["60%", "50%"],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 4,
          borderColor: "#fff",
          borderWidth: 2,
        },
        label: {
          show: false,
        },
        emphasis: {
          label: {
            show: true,
            fontSize: 16,
            fontWeight: "bold",
          },
        },
        data,
      },
    ],
  };
});

const cobiddersChartOption = computed<EChartsOption>(() => {
  if (!cobiddersData.value?.years) return {};

  const years = cobiddersData.value.years.map((y) => y.year).filter((y): y is number => y !== undefined);
  const counts = cobiddersData.value.years.map((y) => Number(y.pairCount || 0));

  return {
    tooltip: {
      trigger: "axis",
    },
    grid: {
      left: "3%",
      right: "4%",
      bottom: "3%",
      containLabel: true,
    },
    xAxis: {
      type: "category",
      data: years,
      boundaryGap: false,
    },
    yAxis: {
      type: "value",
      name: "Кол-во пар",
      nameLocation: "middle",
      nameGap: 40,
    },
    series: [
      {
        name: "Высокорисковые пары",
        type: "line",
        data: counts,
        smooth: true,
        itemStyle: { color: "#ef4444" },
        areaStyle: { opacity: 0.2 },
        symbol: "circle",
        symbolSize: 8,
      },
    ],
  };
});
</script>

<template>
  <section>
    <div class="mb-4 flex items-center gap-2">
      <AlertTriangle class="h-5 w-5 text-primary" />
      <h2 class="text-lg font-semibold">Тренды индикаторов</h2>
    </div>

    <div class="grid gap-6 lg:grid-cols-2">
      <!-- Indicator Trends -->
      <Card class="lg:col-span-2">
        <CardHeader>
          <CardTitle>Количество индикаторов по годам</CardTitle>
          <CardDescription>
            Динамика выявленных индикаторов риска
          </CardDescription>
        </CardHeader>
        <CardContent>
          <template v-if="isPending">
            <Skeleton class="h-[400px] w-full" />
          </template>
          <template v-else>
            <BaseChart :option="indicatorTrendsChartOption" height="400px" />
          </template>
        </CardContent>
      </Card>

      <!-- Status Distribution -->
      <Card>
        <CardHeader>
          <CardTitle>Распределение по статусам</CardTitle>
          <CardDescription>Текущее состояние всех индикаторов</CardDescription>
        </CardHeader>
        <CardContent>
          <template v-if="isPending">
            <Skeleton class="h-[350px] w-full" />
          </template>
          <template v-else>
            <BaseChart :option="statusDistributionChartOption" height="350px" />
          </template>
        </CardContent>
      </Card>

      <!-- High-Risk Cobidders -->
      <Card>
        <CardHeader>
          <CardTitle>Высокорисковые совместные участники</CardTitle>
          <CardDescription>
            Пары с долей совместного участия более 70%
          </CardDescription>
        </CardHeader>
        <CardContent>
          <template v-if="isPending">
            <Skeleton class="h-[350px] w-full" />
          </template>
          <template v-else>
            <BaseChart :option="cobiddersChartOption" height="350px" />
          </template>
        </CardContent>
      </Card>
    </div>
  </section>
</template>
