<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { MapPin } from "lucide-vue-next";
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/shared/ui/select";
import { api } from "@/shared/api";

const selectedRegionId = ref<string | undefined>(undefined);

const { data: regionsData, isPending: regionsPending } = useQuery({
  queryKey: ["visualization", "indicators-by-region"],
  queryFn: () => api.getIndicatorsByRegion({}),
});

const { data: trendsData, isPending: trendsPending } = useQuery({
  queryKey: ["visualization", "regional-trends", selectedRegionId],
  queryFn: () =>
    api.getRegionalTrends({ regionId: Number(selectedRegionId.value) }),
  enabled: computed(() => !!selectedRegionId.value),
});

// Set default region when data loads
watch(regionsData, (data) => {
  if (data?.regions?.length && !selectedRegionId.value) {
    selectedRegionId.value = String(data.regions[0]?.regionId);
  }
});

const regionOptions = computed(() =>
  (regionsData.value?.regions || []).map((r) => ({
    value: String(r.regionId),
    label: r.regionName || `Регион ${r.regionId}`,
  })),
);

// Color palette for indicators
const indicatorColors: Record<string, string> = {
  CONTRACT_DIFF: "#3b82f6",
  DUMPING_CONTRACT: "#ef4444",
  MINIMAL_DUMPING_CONTRACT: "#f97316",
  PROBLEMATIC_CONTRACT: "#8b5cf6",
  ANOMALOUS_PRICES: "#ec4899",
  FREQUENT_COBIDDERS: "#06b6d4",
  CUSTOMER_SUPPLIER_PAIR: "#10b981",
};

const regionBarChartOption = computed<EChartsOption>(() => {
  if (!regionsData.value?.regions) return {};

  // Get all unique indicators
  const allIndicators = new Set<string>();
  regionsData.value.regions.forEach((r) => {
    r.indicators?.forEach((ind) => {
      if (ind.indicator) allIndicators.add(ind.indicator);
    });
  });

  const indicators = Array.from(allIndicators);
  const regions = regionsData.value.regions.map((r) => r.regionName || "");

  const series = indicators.map((indicator) => {
    const data = regionsData.value?.regions?.map((r) => {
      const ind = r.indicators?.find((i) => i.indicator === indicator);
      return Number(ind?.count || 0);
    }) || [];

    const label =
      regionsData.value?.regions?.[0]?.indicators?.find(
        (i) => i.indicator === indicator,
      )?.label || indicator;

    return {
      name: label,
      type: "bar" as const,
      stack: "total",
      emphasis: { focus: "series" as const },
      data,
      itemStyle: { color: indicatorColors[indicator] || "#94a3b8" },
    };
  });

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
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
      data: regions,
      axisLabel: {
        rotate: 45,
        interval: 0,
      },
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

const normalizedBarChartOption = computed<EChartsOption>(() => {
  if (!regionsData.value?.regions) return {};

  // Get all unique indicators
  const allIndicators = new Set<string>();
  regionsData.value.regions.forEach((r) => {
    r.indicators?.forEach((ind) => {
      if (ind.indicator) allIndicators.add(ind.indicator);
    });
  });

  const indicators = Array.from(allIndicators);
  const regions = regionsData.value.regions
    .filter((r) => Number(r.totalContracts || 0) > 0)
    .map((r) => r.regionName || "");

  const series = indicators.map((indicator) => {
    const data =
      regionsData.value?.regions
        ?.filter((r) => Number(r.totalContracts || 0) > 0)
        .map((r) => {
          const ind = r.indicators?.find((i) => i.indicator === indicator);
          const count = Number(ind?.count || 0);
          const total = Number(r.totalContracts || 1);
          // Per 1000 contracts
          return Number(((count / total) * 1000).toFixed(2));
        }) || [];

    const label =
      regionsData.value?.regions?.[0]?.indicators?.find(
        (i) => i.indicator === indicator,
      )?.label || indicator;

    return {
      name: label,
      type: "bar" as const,
      stack: "total",
      emphasis: { focus: "series" as const },
      data,
      itemStyle: { color: indicatorColors[indicator] || "#94a3b8" },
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
        const region = items[0]?.axisValue || "";
        let html = `<strong>${region}</strong><br/>`;
        items.forEach((item) => {
          html += `${item.marker} ${item.seriesName}: ${item.value} на 1000 контрактов<br/>`;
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
      data: regions,
      axisLabel: {
        rotate: 45,
        interval: 0,
      },
    },
    yAxis: {
      type: "value",
      name: "На 1000 контрактов",
      nameLocation: "middle",
      nameGap: 50,
    },
    series,
  };
});

const regionalTrendsChartOption = computed<EChartsOption>(() => {
  if (!trendsData.value?.indicators) return {};

  const allYears = new Set<number>();
  trendsData.value.indicators.forEach((ind) => {
    ind.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });
  const years = Array.from(allYears).sort((a, b) => a - b);

  const series = trendsData.value.indicators.map((ind) => {
    const yearMap = new Map(ind.years?.map((y) => [y.year, y.count]) || []);
    const data = years.map((y) => Number(yearMap.get(y) || 0));

    return {
      name: ind.label || ind.indicator,
      type: "line" as const,
      data,
      smooth: true,
      itemStyle: {
        color: indicatorColors[ind.indicator || ""] || "#94a3b8",
      },
      symbol: "circle",
      symbolSize: 6,
    };
  });

  return {
    tooltip: {
      trigger: "axis",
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
      boundaryGap: false,
    },
    yAxis: {
      type: "value",
    },
    series,
  };
});
</script>

<template>
  <section>
    <div class="mb-4 flex items-center gap-2">
      <MapPin class="h-5 w-5 text-primary" />
      <h2 class="text-lg font-semibold">Региональный анализ</h2>
    </div>

    <div class="grid gap-6">
      <!-- Indicators by Region -->
      <Card>
        <CardHeader>
          <CardTitle>Индикаторы по регионам</CardTitle>
          <CardDescription>
            Общее количество индикаторов в каждом регионе
          </CardDescription>
        </CardHeader>
        <CardContent>
          <template v-if="regionsPending">
            <Skeleton class="h-[450px] w-full" />
          </template>
          <template v-else>
            <BaseChart :option="regionBarChartOption" height="450px" />
          </template>
        </CardContent>
      </Card>

      <!-- Normalized by Region -->
      <Card>
        <CardHeader>
          <CardTitle>Индикаторы на 1000 контрактов</CardTitle>
          <CardDescription>
            Нормализованное распределение для сравнения регионов
          </CardDescription>
        </CardHeader>
        <CardContent>
          <template v-if="regionsPending">
            <Skeleton class="h-[450px] w-full" />
          </template>
          <template v-else>
            <BaseChart :option="normalizedBarChartOption" height="450px" />
          </template>
        </CardContent>
      </Card>

      <!-- Regional Trends -->
      <Card>
        <CardHeader class="flex-row items-center justify-between space-y-0">
          <div>
            <CardTitle>Тренды по региону</CardTitle>
            <CardDescription>
              Динамика индикаторов в выбранном регионе
            </CardDescription>
          </div>
          <Select v-model="selectedRegionId">
            <SelectTrigger class="w-[200px]">
              <SelectValue placeholder="Выберите регион" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem
                v-for="option in regionOptions"
                :key="option.value"
                :value="option.value"
              >
                {{ option.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </CardHeader>
        <CardContent>
          <template v-if="trendsPending">
            <Skeleton class="h-[400px] w-full" />
          </template>
          <template v-else-if="!selectedRegionId">
            <div class="flex h-[400px] items-center justify-center">
              <p class="text-muted-foreground">Выберите регион для просмотра</p>
            </div>
          </template>
          <template v-else>
            <BaseChart :option="regionalTrendsChartOption" height="400px" />
          </template>
        </CardContent>
      </Card>
    </div>
  </section>
</template>
