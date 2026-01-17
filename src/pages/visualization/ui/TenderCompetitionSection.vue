<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { Users } from "lucide-vue-next";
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

const props = defineProps<{
  showCurrentYear: boolean;
  currentYear: number;
}>();

// Fetch both with and without direct procurement
const { data: allData, isPending: allPending } = useQuery({
  queryKey: ["visualization", "tender-competition", "all"],
  queryFn: () => api.getTenderCompetition({ excludeDirectProcurement: false }),
});

const { data: excludeData, isPending: excludePending } = useQuery({
  queryKey: ["visualization", "tender-competition", "exclude-direct"],
  queryFn: () => api.getTenderCompetition({ excludeDirectProcurement: true }),
});

const { data: distAllData, isPending: distAllPending } = useQuery({
  queryKey: ["visualization", "tender-distribution", "all"],
  queryFn: () => api.getTenderDistribution({ excludeDirectProcurement: false }),
});

const { data: distExcludeData, isPending: distExcludePending } = useQuery({
  queryKey: ["visualization", "tender-distribution", "exclude-direct"],
  queryFn: () => api.getTenderDistribution({ excludeDirectProcurement: true }),
});

const isPending = computed(
  () =>
    allPending.value ||
    excludePending.value ||
    distAllPending.value ||
    distExcludePending.value,
);

// Filter years based on toggle
const filteredAllYears = computed(() => {
  if (!allData.value?.years) return [];
  if (props.showCurrentYear) return allData.value.years;
  return allData.value.years.filter((y) => y.year !== props.currentYear);
});

const filteredExcludeYears = computed(() => {
  if (!excludeData.value?.years) return [];
  if (props.showCurrentYear) return excludeData.value.years;
  return excludeData.value.years.filter((y) => y.year !== props.currentYear);
});

const competitionChartOption = computed<EChartsOption>(() => {
  if (!filteredAllYears.value.length || !filteredExcludeYears.value.length) return {};

  const years = filteredAllYears.value.map((y) => y.year).filter((y): y is number => y !== undefined);
  const allParticipants = filteredAllYears.value.map((y) =>
    Number(y.avgParticipants?.toFixed(2) || 0),
  );
  const excludeParticipants = filteredExcludeYears.value.map((y) =>
    Number(y.avgParticipants?.toFixed(2) || 0),
  );

  return {
    tooltip: {
      trigger: "axis",
    },
    legend: {
      data: ["Все тендеры", "Без прямых закупок"],
      bottom: 0,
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
      name: "Среднее кол-во участников",
      nameLocation: "middle",
      nameGap: 50,
    },
    series: [
      {
        name: "Все тендеры",
        type: "line",
        data: allParticipants,
        smooth: true,
        itemStyle: { color: "#3b82f6" },
        symbol: "circle",
        symbolSize: 8,
      },
      {
        name: "Без прямых закупок",
        type: "line",
        data: excludeParticipants,
        smooth: true,
        itemStyle: { color: "#10b981" },
        symbol: "circle",
        symbolSize: 8,
      },
    ],
  };
});

const distributionChartOption = computed<EChartsOption>(() => {
  if (!distAllData.value?.buckets) return {};

  const labels = distAllData.value.buckets.map((b) => b.label);
  const counts = distAllData.value.buckets.map((b) => Number(b.tenderCount || 0));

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
        name: "Распределение",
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
          position: "center",
        },
        emphasis: {
          label: {
            show: true,
            fontSize: 16,
            fontWeight: "bold",
          },
        },
        labelLine: {
          show: false,
        },
        data: labels.map((label, i) => ({
          value: counts[i],
          name: `${label} участн.`,
        })),
      },
    ],
  };
});

const distributionBarChartOption = computed<EChartsOption>(() => {
  if (!distExcludeData.value?.buckets) return {};

  const labels = distExcludeData.value.buckets.map((b) => `${b.label} участн.`);
  const counts = distExcludeData.value.buckets.map((b) =>
    Number(b.tenderCount || 0),
  );

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
    },
    grid: {
      left: "3%",
      right: "4%",
      bottom: "3%",
      containLabel: true,
    },
    xAxis: {
      type: "category",
      data: labels,
    },
    yAxis: {
      type: "value",
      axisLabel: {
        formatter: (value: number) => {
          if (value >= 1000000) return `${(value / 1000000).toFixed(1)}M`;
          if (value >= 1000) return `${(value / 1000).toFixed(0)}K`;
          return String(value);
        },
      },
    },
    series: [
      {
        type: "bar",
        data: counts,
        itemStyle: {
          color: "#10b981",
          borderRadius: [4, 4, 0, 0],
        },
      },
    ],
  };
});
</script>

<template>
  <section>
    <div class="mb-4 flex items-center gap-2">
      <Users class="h-5 w-5 text-primary" />
      <h2 class="text-lg font-semibold">Конкуренция в тендерах</h2>
    </div>

    <div class="grid gap-6 lg:grid-cols-2">
      <!-- Average Participants -->
      <Card class="lg:col-span-2">
        <CardHeader>
          <CardTitle>Среднее количество участников по годам</CardTitle>
          <CardDescription>
            Сравнение всех тендеров и тендеров без прямых закупок
          </CardDescription>
        </CardHeader>
        <CardContent>
          <template v-if="isPending">
            <Skeleton class="h-[400px] w-full" />
          </template>
          <template v-else>
            <BaseChart :option="competitionChartOption" height="400px" />
          </template>
        </CardContent>
      </Card>

      <!-- Distribution Pie -->
      <Card>
        <CardHeader>
          <CardTitle>Распределение по числу участников</CardTitle>
          <CardDescription>Все тендеры</CardDescription>
        </CardHeader>
        <CardContent>
          <template v-if="isPending">
            <Skeleton class="h-[350px] w-full" />
          </template>
          <template v-else>
            <BaseChart :option="distributionChartOption" height="350px" />
          </template>
        </CardContent>
      </Card>

      <!-- Distribution Bar (without direct) -->
      <Card>
        <CardHeader>
          <CardTitle>Распределение (без прямых закупок)</CardTitle>
          <CardDescription>Тендеры с конкурентными процедурами</CardDescription>
        </CardHeader>
        <CardContent>
          <template v-if="isPending">
            <Skeleton class="h-[350px] w-full" />
          </template>
          <template v-else>
            <BaseChart :option="distributionBarChartOption" height="350px" />
          </template>
        </CardContent>
      </Card>
    </div>
  </section>
</template>
