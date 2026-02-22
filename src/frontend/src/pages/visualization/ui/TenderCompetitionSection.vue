<script setup lang="ts">
import { computed, ref } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { Users, RotateCcw } from "lucide-vue-next";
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
import { SEMANTIC_COLORS, CATEGORICAL_COLORS } from "@/shared/lib/chart-colors";
import { getLastUpdated } from "@/shared/lib/last-updated";
import LastUpdatedLabel from "@/shared/ui/last-updated/LastUpdatedLabel.vue";

const props = defineProps<{
  showCurrentYear: boolean;
  currentYear: number;
}>();

// Cache config for visualization queries
const cacheConfig = { staleTime: 30 * 60 * 1000, gcTime: 30 * 60 * 1000 };

// Fetch both with and without direct procurement
const { data: allData, isPending: allPending } = useQuery({
  queryKey: ["visualization", "tender-competition", "all"],
  queryFn: () => api.getTenderCompetition({ excludeDirectProcurement: false }),
  ...cacheConfig,
});

const { data: excludeData, isPending: excludePending } = useQuery({
  queryKey: ["visualization", "tender-competition", "exclude-direct"],
  queryFn: () => api.getTenderCompetition({ excludeDirectProcurement: true }),
  ...cacheConfig,
});

const { data: distAllData, isPending: distAllPending } = useQuery({
  queryKey: ["visualization", "tender-distribution", "all"],
  queryFn: () => api.getTenderDistribution({ excludeDirectProcurement: false }),
  ...cacheConfig,
});

const { data: distExcludeData, isPending: distExcludePending } = useQuery({
  queryKey: ["visualization", "tender-distribution", "exclude-direct"],
  queryFn: () => api.getTenderDistribution({ excludeDirectProcurement: true }),
  ...cacheConfig,
});

// Loading state for competition chart (needs both all and exclude data)
const competitionPending = computed(
  () => allPending.value || excludePending.value,
);

const lastUpdated = computed(
  () => getLastUpdated(allData.value) ?? getLastUpdated(distAllData.value),
);

// Chart refs for legend reset
const competitionChartRef = ref<InstanceType<typeof BaseChart> | null>(null);
const distributionPieChartRef = ref<InstanceType<typeof BaseChart> | null>(
  null,
);
const distributionBarChartRef = ref<InstanceType<typeof BaseChart> | null>(
  null,
);

// Track if any legend items are deselected
const competitionHasSelection = ref(false);
const distributionPieHasSelection = ref(false);
const distributionBarHasSelection = ref(false);

const handleCompetitionLegendChange = (selected: Record<string, boolean>) => {
  competitionHasSelection.value = Object.values(selected).some((v) => !v);
};

const handleDistributionPieLegendChange = (
  selected: Record<string, boolean>,
) => {
  distributionPieHasSelection.value = Object.values(selected).some((v) => !v);
};

const handleDistributionBarLegendChange = (
  selected: Record<string, boolean>,
) => {
  distributionBarHasSelection.value = Object.values(selected).some((v) => !v);
};

const resetCompetitionLegend = () => {
  competitionChartRef.value?.resetLegendSelection();
  competitionHasSelection.value = false;
};

const resetDistributionPieLegend = () => {
  distributionPieChartRef.value?.resetLegendSelection();
  distributionPieHasSelection.value = false;
};

const resetDistributionBarLegend = () => {
  distributionBarChartRef.value?.resetLegendSelection();
  distributionBarHasSelection.value = false;
};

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
  if (!filteredAllYears.value.length || !filteredExcludeYears.value.length)
    return {};

  const years = filteredAllYears.value
    .map((y) => y.year)
    .filter((y): y is number => y !== undefined);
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
        itemStyle: { color: SEMANTIC_COLORS.allTenders },
        symbol: "circle",
        symbolSize: 8,
      },
      {
        name: "Без прямых закупок",
        type: "line",
        data: excludeParticipants,
        smooth: true,
        itemStyle: { color: SEMANTIC_COLORS.competitiveTenders },
        symbol: "circle",
        symbolSize: 8,
      },
    ],
  };
});

const distributionChartOption = computed<EChartsOption>(() => {
  if (!distAllData.value?.buckets) return {};

  const labels = distAllData.value.buckets.map((b) => b.label);
  const counts = distAllData.value.buckets.map((b) =>
    Number(b.tenderCount || 0),
  );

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
          itemStyle: {
            color: CATEGORICAL_COLORS[i % CATEGORICAL_COLORS.length],
          },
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
        data: counts.map((count, i) => ({
          value: count,
          itemStyle: {
            color: CATEGORICAL_COLORS[i % CATEGORICAL_COLORS.length],
            borderRadius: [4, 4, 0, 0],
          },
        })),
      },
    ],
  };
});
</script>

<template>
  <section>
    <div class="mb-4 flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <Users class="h-5 w-5 text-primary" />
        <h2 class="text-lg font-semibold">Конкуренция в тендерах</h2>
      </div>
      <LastUpdatedLabel
        :value="lastUpdated"
        refresh-target="REFRESH_TARGET_VISUALIZATION"
      />
    </div>

    <div class="grid gap-6 lg:grid-cols-2">
      <!-- Average Participants -->
      <Card class="lg:col-span-2">
        <CardHeader class="flex-row items-center justify-between space-y-0">
          <div>
            <CardTitle>Среднее количество участников по годам</CardTitle>
            <CardDescription>
              Сравнение всех тендеров и тендеров без прямых закупок
            </CardDescription>
          </div>
          <Button
            v-if="competitionHasSelection"
            variant="outline"
            size="sm"
            @click="resetCompetitionLegend"
          >
            <RotateCcw class="mr-1 h-3 w-3" />
            Сбросить
          </Button>
        </CardHeader>
        <CardContent>
          <template v-if="competitionPending">
            <Skeleton class="h-[400px] w-full" />
          </template>
          <template v-else>
            <BaseChart
              ref="competitionChartRef"
              :option="competitionChartOption"
              height="400px"
              @legend-select-changed="handleCompetitionLegendChange"
            />
          </template>
        </CardContent>
      </Card>

      <!-- Distribution Pie -->
      <Card>
        <CardHeader class="flex-row items-center justify-between space-y-0">
          <div>
            <CardTitle>Распределение по числу участников</CardTitle>
            <CardDescription>Все тендеры</CardDescription>
          </div>
          <Button
            v-if="distributionPieHasSelection"
            variant="outline"
            size="sm"
            @click="resetDistributionPieLegend"
          >
            <RotateCcw class="mr-1 h-3 w-3" />
            Сбросить
          </Button>
        </CardHeader>
        <CardContent>
          <template v-if="distAllPending">
            <Skeleton class="h-[350px] w-full" />
          </template>
          <template v-else>
            <BaseChart
              ref="distributionPieChartRef"
              :option="distributionChartOption"
              height="350px"
              @legend-select-changed="handleDistributionPieLegendChange"
            />
          </template>
        </CardContent>
      </Card>

      <!-- Distribution Bar (without direct) -->
      <Card>
        <CardHeader class="flex-row items-center justify-between space-y-0">
          <div>
            <CardTitle>Распределение (без прямых закупок)</CardTitle>
            <CardDescription
              >Тендеры с конкурентными процедурами</CardDescription
            >
          </div>
          <Button
            v-if="distributionBarHasSelection"
            variant="outline"
            size="sm"
            @click="resetDistributionBarLegend"
          >
            <RotateCcw class="mr-1 h-3 w-3" />
            Сбросить
          </Button>
        </CardHeader>
        <CardContent>
          <template v-if="distExcludePending">
            <Skeleton class="h-[350px] w-full" />
          </template>
          <template v-else>
            <BaseChart
              ref="distributionBarChartRef"
              :option="distributionBarChartOption"
              height="350px"
              @legend-select-changed="handleDistributionBarLegendChange"
            />
          </template>
        </CardContent>
      </Card>
    </div>
  </section>
</template>
