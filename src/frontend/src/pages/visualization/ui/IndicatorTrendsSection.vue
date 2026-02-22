<script setup lang="ts">
import { computed, ref } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { AlertTriangle, RotateCcw } from "lucide-vue-next";
import type { EChartsOption } from "echarts";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/shared/ui/card";
import { Tabs, TabsList, TabsTrigger } from "@/shared/ui/tabs";
import { BaseChart } from "@/shared/ui/chart";
import { Skeleton } from "@/shared/ui/skeleton";
import { Switch } from "@/shared/ui/switch";
import { Label } from "@/shared/ui/label";
import { Button } from "@/shared/ui/button";
import { api } from "@/shared/api";
import { getIndicatorColor } from "@/shared/lib/chart-colors";
import { getLastUpdated } from "@/shared/lib/last-updated";
import LastUpdatedLabel from "@/shared/ui/last-updated/LastUpdatedLabel.vue";

const props = defineProps<{
  showCurrentYear: boolean;
  currentYear: number;
}>();

// Indicator type filter: 'main' for contract indicators, 'partnership' for partnership indicators, 'all' for both
type IndicatorType = "main" | "partnership" | "all";
const selectedIndicatorType = ref<IndicatorType>("main");

// Main indicators (contract-level)
const MAIN_INDICATORS = [
  "CONTRACT_SUM_INCREASE",
  "CONTRACT_FRAGMENTATION",
  "SUPER_DUMPING",
  "MINIMAL_DUMPING",
  "ACCELERATED_PAYMENTS",
  "ANOMALOUS_PRICES",
];

// Partnership indicators (higher volumes)
const PARTNERSHIP_INDICATORS = ["PARTNERSHIP_INTENSITY", "JOINT_BIDDERS"];

// Normalized toggle for indicator trends
const showNormalized = ref(false);

// Logarithmic scale toggle
const showLogScale = ref(false);

// Chart ref for legend reset
const indicatorTrendsChartRef = ref<InstanceType<typeof BaseChart> | null>(
  null,
);

// Track if any legend items are deselected
const indicatorTrendsHasSelection = ref(false);

const handleIndicatorTrendsLegendChange = (
  selected: Record<string, boolean>,
) => {
  indicatorTrendsHasSelection.value = Object.values(selected).some((v) => !v);
};

const resetIndicatorTrendsLegend = () => {
  indicatorTrendsChartRef.value?.resetLegendSelection();
  indicatorTrendsHasSelection.value = false;
};

// Cache config for visualization queries
const cacheConfig = { staleTime: 30 * 60 * 1000, gcTime: 30 * 60 * 1000 };

const { data: indicatorsData, isPending: indicatorsPending } = useQuery({
  queryKey: ["visualization", "indicators-by-year"],
  queryFn: () => api.getIndicatorsByYear({}),
  ...cacheConfig,
});

// Fetch market stats to get contracts count for normalization
const { data: marketData, isPending: marketPending } = useQuery({
  queryKey: ["visualization", "market-stats"],
  queryFn: () => api.getMarketStats({}),
  ...cacheConfig,
});

// Loading state for normalized toggle (needs both indicators and market data)
const indicatorsLoading = computed(
  () => indicatorsPending.value || marketPending.value,
);

const lastUpdated = computed(
  () =>
    getLastUpdated(indicatorsData.value) ?? getLastUpdated(marketData.value),
);

// Helper to get normalization base for an indicator
// Each indicator type uses different contract subsets for fair comparison
const getNormalizationBaseForIndicator = (
  indicator: string,
): "contracts10m" | "direct" | "items100k" | "uniquePairs" => {
  switch (indicator) {
    case "CONTRACT_FRAGMENTATION":
      return "direct";
    case "ANOMALOUS_PRICES":
      return "items100k";
    case "PARTNERSHIP_INTENSITY":
    case "JOINT_BIDDERS":
      return "uniquePairs";
    default:
      // CONTRACT_SUM_INCREASE, SUPER_DUMPING, MINIMAL_DUMPING, ACCELERATED_PAYMENTS
      return "contracts10m";
  }
};

// Create normalization base maps by year for each indicator type
const normalizationBasesByYear = computed(() => {
  const contracts10m = new Map<number, number>();
  const direct = new Map<number, number>();
  const items100k = new Map<number, number>();
  const uniquePairs = new Map<number, number>();

  marketData.value?.years?.forEach((y) => {
    if (y.year) {
      contracts10m.set(y.year, Number(y.contracts10mCount || 0));
      direct.set(y.year, Number(y.directContractsCount || 0));
      items100k.set(y.year, Number(y.items100kCount || 0));
      uniquePairs.set(y.year, Number(y.uniquePairsCount || 0));
    }
  });

  return { contracts10m, direct, items100k, uniquePairs };
});

// Filter indicators based on selected type
const filteredIndicators = computed(() => {
  if (!indicatorsData.value?.indicators) return [];

  if (selectedIndicatorType.value === "all") {
    // Return all indicators in order: main first, then partnership
    const allIndicators = [...MAIN_INDICATORS, ...PARTNERSHIP_INDICATORS];
    return indicatorsData.value.indicators
      .filter((ind) => allIndicators.includes(ind.indicator || ""))
      .sort(
        (a, b) =>
          allIndicators.indexOf(a.indicator || "") -
          allIndicators.indexOf(b.indicator || ""),
      );
  }

  const allowedIndicators =
    selectedIndicatorType.value === "main"
      ? MAIN_INDICATORS
      : PARTNERSHIP_INDICATORS;

  return indicatorsData.value.indicators.filter((ind) =>
    allowedIndicators.includes(ind.indicator || ""),
  );
});

const indicatorTrendsChartOption = computed<EChartsOption>(() => {
  if (!filteredIndicators.value.length) return {};

  const allYears = new Set<number>();
  filteredIndicators.value.forEach((ind) => {
    ind.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });

  // Filter years based on showCurrentYear toggle
  let years = Array.from(allYears).sort((a, b) => a - b);
  if (!props.showCurrentYear) {
    years = years.filter((y) => y !== props.currentYear);
  }

  // Check if we can normalize (market data must be loaded)
  const canNormalize =
    showNormalized.value &&
    normalizationBasesByYear.value.contracts10m.size > 0;

  const series = filteredIndicators.value.map((ind, i) => {
    const yearMap = new Map(ind.years?.map((y) => [y.year, y.count]) || []);
    const baseType = getNormalizationBaseForIndicator(ind.indicator || "");
    const baseMap = normalizationBasesByYear.value[baseType];

    const data = years.map((y) => {
      const count = Number(yearMap.get(y) || 0);
      if (canNormalize) {
        const base = baseMap.get(y);
        // If base is not available or is 0, return null to skip this point
        if (!base || base === 0) return null;
        const normalized = Number(((count / base) * 1000).toFixed(2));
        // For log scale, ensure we don't return 0 (log(0) is undefined)
        if (showLogScale.value && normalized === 0) return null;
        return normalized;
      }
      // For log scale without normalization, skip 0 values
      if (showLogScale.value && count === 0) return null;
      return count;
    });

    return {
      name: ind.label || ind.indicator || `Indicator ${i + 1}`,
      type: "line" as const,
      data,
      smooth: true,
      itemStyle: { color: getIndicatorColor(ind.indicator || "") },
      symbol: "circle",
      symbolSize: 6,
    };
  });

  return {
    tooltip: {
      trigger: "axis",
      formatter: canNormalize
        ? (params) => {
            if (!Array.isArray(params)) return "";
            const items = params as unknown as Array<{
              marker: string;
              seriesName: string;
              value: number;
              axisValue: string;
            }>;
            const year = items[0]?.axisValue || "";
            let html = `<strong>${year}</strong><br/>`;
            items.forEach((item) => {
              html += `${item.marker} ${item.seriesName}: ${item.value} (норм.)<br/>`;
            });
            return html;
          }
        : undefined,
    },
    legend: {
      data: filteredIndicators.value
        .map((ind) => ind.label || ind.indicator || "")
        .filter(Boolean),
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
      type: showLogScale.value ? "log" : "value",
      name: canNormalize ? "Нормализовано" : undefined,
      nameLocation: "middle",
      nameGap: 50,
      // For log scale with normalized data, let ECharts determine min (values can be < 1)
      // For log scale with raw data, use min: 1 to avoid issues with 0 values
      min: showLogScale.value && !canNormalize ? 1 : undefined,
      axisLabel: {
        formatter: (value: number) => {
          if (!canNormalize && value >= 1000)
            return `${(value / 1000).toFixed(0)}K`;
          return String(value);
        },
      },
    },
    series,
  };
});
</script>

<template>
  <section>
    <div class="mb-4 flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <AlertTriangle class="h-5 w-5 text-primary" />
        <h2 class="text-lg font-semibold">Тренды индикаторов</h2>
      </div>
      <LastUpdatedLabel
        :value="lastUpdated"
        refresh-target="REFRESH_TARGET_VISUALIZATION"
      />
    </div>

    <Card>
      <CardHeader
        class="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between"
      >
        <div>
          <CardTitle>Количество индикаторов по годам</CardTitle>
          <CardDescription>
            Динамика выявленных индикаторов риска
          </CardDescription>
        </div>
        <div class="flex flex-wrap items-center gap-3">
          <Tabs v-model="selectedIndicatorType" class="w-auto">
            <TabsList class="h-8">
              <TabsTrigger value="all" class="px-3 text-xs"> Все </TabsTrigger>
              <TabsTrigger value="main" class="px-3 text-xs">
                Количественные
              </TabsTrigger>
              <TabsTrigger value="partnership" class="px-3 text-xs">
                Партнерские
              </TabsTrigger>
            </TabsList>
          </Tabs>
          <Button
            v-if="indicatorTrendsHasSelection"
            variant="outline"
            size="sm"
            @click="resetIndicatorTrendsLegend"
          >
            <RotateCcw class="mr-1 h-3 w-3" />
            Сбросить
          </Button>
          <div class="flex items-center gap-2">
            <Switch id="normalized-indicators" v-model="showNormalized" />
            <Label for="normalized-indicators" class="cursor-pointer text-sm">
              Нормализованные значения
            </Label>
          </div>
          <div class="flex items-center gap-2">
            <Switch id="log-scale-indicators" v-model="showLogScale" />
            <Label for="log-scale-indicators" class="cursor-pointer text-sm">
              Лог. шкала
            </Label>
          </div>
        </div>
      </CardHeader>
      <CardContent>
        <template v-if="indicatorsLoading">
          <Skeleton class="h-[400px] w-full" />
        </template>
        <template v-else>
          <BaseChart
            ref="indicatorTrendsChartRef"
            :option="indicatorTrendsChartOption"
            height="400px"
            @legend-select-changed="handleIndicatorTrendsLegendChange"
          />
        </template>
      </CardContent>
    </Card>
  </section>
</template>
