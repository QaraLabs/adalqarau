<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { MapPin, RotateCcw } from "lucide-vue-next";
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/shared/ui/select";
import { api } from "@/shared/api";
import { getIndicatorColor } from "@/shared/lib/chart-colors";
import { getLastUpdated } from "@/shared/lib/last-updated";
import LastUpdatedLabel from "@/shared/ui/last-updated/LastUpdatedLabel.vue";

const props = defineProps<{
  showCurrentYear: boolean;
  currentYear: number;
}>();

// Indicator type filter
type IndicatorType = "main" | "partnership" | "all";
const selectedRegionIndicatorType = ref<IndicatorType>("main");
const selectedTrendsIndicatorType = ref<IndicatorType>("main");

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

const selectedRegionId = ref<string | undefined>(undefined);
// Toggle for normalized view (indicators per 1000 contracts)
const showNormalized = ref(false);
const showTrendsNormalized = ref(false);

// Logarithmic scale toggles
const showLogScale = ref(false);
const showTrendsLogScale = ref(false);

// Chart refs for legend reset
const regionBarChartRef = ref<InstanceType<typeof BaseChart> | null>(null);
const regionalTrendsChartRef = ref<InstanceType<typeof BaseChart> | null>(null);

// Track if any legend items are deselected and which ones are selected
const regionBarHasSelection = ref(false);
const regionalTrendsHasSelection = ref(false);
const selectedRegionIndicators = ref<Record<string, boolean>>({});
const selectedTrendsIndicators = ref<Record<string, boolean>>({});

const handleRegionBarLegendChange = (selected: Record<string, boolean>) => {
  regionBarHasSelection.value = Object.values(selected).some((v) => !v);
  selectedRegionIndicators.value = selected;
};

const handleRegionalTrendsLegendChange = (
  selected: Record<string, boolean>,
) => {
  regionalTrendsHasSelection.value = Object.values(selected).some((v) => !v);
  selectedTrendsIndicators.value = selected;
};

const resetRegionBarLegend = () => {
  regionBarChartRef.value?.resetLegendSelection();
  regionBarHasSelection.value = false;
  selectedRegionIndicators.value = {};
};

const resetRegionalTrendsLegend = () => {
  regionalTrendsChartRef.value?.resetLegendSelection();
  regionalTrendsHasSelection.value = false;
  selectedTrendsIndicators.value = {};
};

// Cache config for visualization queries
const cacheConfig = { staleTime: 30 * 60 * 1000, gcTime: 30 * 60 * 1000 };

const { data: regionsData, isPending: regionsPending } = useQuery({
  queryKey: ["visualization", "indicators-by-region"],
  queryFn: () => api.getIndicatorsByRegion({}),
  ...cacheConfig,
});

const { data: trendsData, isPending: trendsPending } = useQuery({
  queryKey: ["visualization", "regional-trends", selectedRegionId],
  queryFn: () =>
    api.getRegionalTrends({ regionId: Number(selectedRegionId.value) }),
  enabled: computed(() => !!selectedRegionId.value),
  ...cacheConfig,
});

const lastUpdated = computed(
  () => getLastUpdated(regionsData.value) ?? getLastUpdated(trendsData.value),
);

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

// Helper to get indicator label from indicator code
const getIndicatorLabel = (indicator: string) => {
  return (
    regionsData.value?.regions?.[0]?.indicators?.find(
      (i) => i.indicator === indicator,
    )?.label || indicator
  );
};

// Unified chart that supports both normal and normalized views
const regionBarChartOption = computed<EChartsOption>(() => {
  if (!regionsData.value?.regions) return {};

  // Get all unique indicators and filter by selected type
  const allowedIndicators =
    selectedRegionIndicatorType.value === "all"
      ? [...MAIN_INDICATORS, ...PARTNERSHIP_INDICATORS]
      : selectedRegionIndicatorType.value === "main"
        ? MAIN_INDICATORS
        : PARTNERSHIP_INDICATORS;

  const allIndicators = new Set<string>();
  regionsData.value.regions.forEach((r) => {
    r.indicators?.forEach((ind) => {
      if (ind.indicator && allowedIndicators.includes(ind.indicator)) {
        allIndicators.add(ind.indicator);
      }
    });
  });

  const indicators = Array.from(allIndicators);

  // Helper to get the correct normalization base from region data
  const getRegionNormBase = (
    region: NonNullable<NonNullable<typeof regionsData.value>["regions"]>[0],
    baseType: "contracts10m" | "direct" | "items100k" | "uniquePairs",
  ) => {
    switch (baseType) {
      case "contracts10m":
        return Number(region.contracts10mCount || 0);
      case "direct":
        return Number(region.directContractsCount || 0);
      case "items100k":
        return Number(region.items100kCount || 0);
      case "uniquePairs":
        return Number(region.uniquePairsCount || 0);
    }
  };

  // For normalized view, filter regions with zero base counts for any visible indicator
  let filteredRegions = showNormalized.value
    ? regionsData.value.regions.filter((r) => {
        // Keep region if at least one allowed indicator has a valid base
        return indicators.some((indicator) => {
          const baseType = getNormalizationBaseForIndicator(indicator);
          return getRegionNormBase(r, baseType) > 0;
        });
      })
    : [...regionsData.value.regions];

  // Sort regions by total indicator value (descending)
  // Takes into account: normalized view, selected legend items, and indicator type filter
  filteredRegions = filteredRegions.sort((a, b) => {
    const calcTotal = (region: typeof a) => {
      let total = 0;
      region.indicators?.forEach((ind) => {
        // Skip indicators not in allowed list
        if (!allowedIndicators.includes(ind.indicator || "")) return;

        // Check if this indicator is selected (or if no selection tracking yet, include all)
        const label = getIndicatorLabel(ind.indicator || "");
        const isSelected =
          Object.keys(selectedRegionIndicators.value).length === 0 ||
          selectedRegionIndicators.value[label] !== false;

        if (isSelected) {
          const count = Number(ind.count || 0);
          if (showNormalized.value) {
            const baseType = getNormalizationBaseForIndicator(
              ind.indicator || "",
            );
            const base = getRegionNormBase(region, baseType);
            // If base is not available or is 0, skip this indicator in the total
            if (base && base > 0) {
              total += (count / base) * 1000;
            }
          } else {
            total += count;
          }
        }
      });
      return total;
    };
    return calcTotal(b) - calcTotal(a);
  });

  const regions = filteredRegions.map((r) => r.regionName || "");

  const series = indicators.map((indicator) => {
    const baseType = getNormalizationBaseForIndicator(indicator);

    const data = filteredRegions.map((r) => {
      const ind = r.indicators?.find((i) => i.indicator === indicator);
      const count = Number(ind?.count || 0);

      if (showNormalized.value) {
        const base = getRegionNormBase(r, baseType);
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
      name: getIndicatorLabel(indicator),
      type: "bar" as const,
      stack: "total",
      emphasis: { focus: "series" as const },
      data,
      itemStyle: { color: getIndicatorColor(indicator) },
    };
  });

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      formatter: showNormalized.value
        ? (params) => {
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
              html += `${item.marker} ${item.seriesName}: ${item.value} (норм.)<br/>`;
            });
            return html;
          }
        : undefined,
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
      type: showLogScale.value ? "log" : "value",
      name: showNormalized.value ? "Нормализовано" : undefined,
      nameLocation: "middle",
      nameGap: 50,
      // For log scale with normalized data, let ECharts determine min (values can be < 1)
      // For log scale with raw data, use min: 1 to avoid issues with 0 values
      min: showLogScale.value && !showNormalized.value ? 1 : undefined,
      axisLabel: {
        formatter: (value: number) => {
          if (!showNormalized.value && value >= 1000)
            return `${(value / 1000).toFixed(0)}K`;
          return String(value);
        },
      },
    },
    series,
  };
});

// Create normalization base maps by year for regional trends
const trendsNormalizationBases = computed(() => {
  const contracts10m = new Map<number, number>();
  const direct = new Map<number, number>();
  const items100k = new Map<number, number>();
  const uniquePairs = new Map<number, number>();

  trendsData.value?.contracts10mByYears?.forEach(
    (y: { year?: number; count?: string | number }) => {
      if (y.year) contracts10m.set(y.year, Number(y.count || 0));
    },
  );
  trendsData.value?.directContractsByYears?.forEach(
    (y: { year?: number; count?: string | number }) => {
      if (y.year) direct.set(y.year, Number(y.count || 0));
    },
  );
  trendsData.value?.items100kByYears?.forEach(
    (y: { year?: number; count?: string | number }) => {
      if (y.year) items100k.set(y.year, Number(y.count || 0));
    },
  );
  trendsData.value?.uniquePairsByYears?.forEach(
    (y: { year?: number; count?: string | number }) => {
      if (y.year) uniquePairs.set(y.year, Number(y.count || 0));
    },
  );

  return { contracts10m, direct, items100k, uniquePairs };
});

const regionalTrendsChartOption = computed<EChartsOption>(() => {
  if (!trendsData.value?.indicators) return {};

  // Filter indicators by selected type
  const allowedTrendsIndicators =
    selectedTrendsIndicatorType.value === "all"
      ? [...MAIN_INDICATORS, ...PARTNERSHIP_INDICATORS]
      : selectedTrendsIndicatorType.value === "main"
        ? MAIN_INDICATORS
        : PARTNERSHIP_INDICATORS;

  const filteredTrendsIndicators = trendsData.value.indicators.filter((ind) =>
    allowedTrendsIndicators.includes(ind.indicator || ""),
  );

  if (!filteredTrendsIndicators.length) return {};

  const allYears = new Set<number>();
  filteredTrendsIndicators.forEach((ind) => {
    ind.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });

  // Filter years based on showCurrentYear toggle
  let years = Array.from(allYears).sort((a, b) => a - b);
  if (!props.showCurrentYear) {
    years = years.filter((y) => y !== props.currentYear);
  }

  // Check if we can normalize
  const canNormalize =
    showTrendsNormalized.value &&
    trendsNormalizationBases.value.contracts10m.size > 0;

  const series = filteredTrendsIndicators.map((ind) => {
    const yearMap = new Map(ind.years?.map((y) => [y.year, y.count]) || []);
    const baseType = getNormalizationBaseForIndicator(ind.indicator || "");
    const baseMap = trendsNormalizationBases.value[baseType];

    const data = years.map((y) => {
      const count = Number(yearMap.get(y) || 0);
      if (canNormalize) {
        const base = baseMap.get(y);
        // If base is not available or is 0, return null to skip this point
        if (!base || base === 0) return null;
        const normalized = Number(((count / base) * 1000).toFixed(2));
        // For log scale, ensure we don't return 0 (log(0) is undefined)
        if (showTrendsLogScale.value && normalized === 0) return null;
        return normalized;
      }
      // For log scale without normalization, skip 0 values
      if (showTrendsLogScale.value && count === 0) return null;
      return count;
    });

    return {
      name: ind.label || ind.indicator,
      type: "line" as const,
      data,
      smooth: true,
      itemStyle: {
        color: getIndicatorColor(ind.indicator || ""),
      },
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
      type: showTrendsLogScale.value ? "log" : "value",
      name: canNormalize ? "Нормализовано" : undefined,
      nameLocation: "middle",
      nameGap: 50,
      // For log scale with normalized data, let ECharts determine min (values can be < 1)
      // For log scale with raw data, use min: 1 to avoid issues with 0 values
      min: showTrendsLogScale.value && !canNormalize ? 1 : undefined,
    },
    series,
  };
});
</script>

<template>
  <section>
    <div class="mb-4 flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <MapPin class="h-5 w-5 text-primary" />
        <h2 class="text-lg font-semibold">Региональный анализ</h2>
      </div>
      <LastUpdatedLabel
        :value="lastUpdated"
        refresh-target="REFRESH_TARGET_VISUALIZATION"
      />
    </div>

    <div class="grid gap-6">
      <!-- Indicators by Region (with normalized toggle) -->
      <Card>
        <CardHeader
          class="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between"
        >
          <div>
            <CardTitle>Индикаторы по регионам</CardTitle>
            <CardDescription>
              {{
                showNormalized
                  ? "Нормализованное распределение для сравнения регионов"
                  : "Общее количество индикаторов в каждом регионе"
              }}
            </CardDescription>
          </div>
          <div class="flex flex-wrap items-center gap-3">
            <Tabs v-model="selectedRegionIndicatorType" class="w-auto">
              <TabsList class="h-8">
                <TabsTrigger value="all" class="px-3 text-xs">
                  Все
                </TabsTrigger>
                <TabsTrigger value="main" class="px-3 text-xs">
                  Количественные
                </TabsTrigger>
                <TabsTrigger value="partnership" class="px-3 text-xs">
                  Партнерские
                </TabsTrigger>
              </TabsList>
            </Tabs>
            <Button
              v-if="regionBarHasSelection"
              variant="outline"
              size="sm"
              @click="resetRegionBarLegend"
            >
              <RotateCcw class="mr-1 h-3 w-3" />
              Сбросить
            </Button>
            <div class="flex items-center gap-2">
              <Switch id="normalized-regions" v-model="showNormalized" />
              <Label for="normalized-regions" class="cursor-pointer text-sm">
                Нормализованные значения
              </Label>
            </div>
            <div class="flex items-center gap-2">
              <Switch id="log-scale-regions" v-model="showLogScale" />
              <Label for="log-scale-regions" class="cursor-pointer text-sm">
                Лог. шкала
              </Label>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          <template v-if="regionsPending">
            <Skeleton class="h-[450px] w-full" />
          </template>
          <template v-else>
            <BaseChart
              ref="regionBarChartRef"
              :option="regionBarChartOption"
              height="450px"
              @legend-select-changed="handleRegionBarLegendChange"
            />
          </template>
        </CardContent>
      </Card>

      <!-- Regional Trends -->
      <Card>
        <CardHeader
          class="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between"
        >
          <div>
            <CardTitle>Тренды по региону</CardTitle>
            <CardDescription>
              {{
                showTrendsNormalized
                  ? "Нормализованная динамика индикаторов"
                  : "Динамика индикаторов в выбранном регионе"
              }}
            </CardDescription>
          </div>
          <div class="flex flex-wrap items-center gap-3">
            <Tabs v-model="selectedTrendsIndicatorType" class="w-auto">
              <TabsList class="h-8">
                <TabsTrigger value="all" class="px-3 text-xs">
                  Все
                </TabsTrigger>
                <TabsTrigger value="main" class="px-3 text-xs">
                  Количественные
                </TabsTrigger>
                <TabsTrigger value="partnership" class="px-3 text-xs">
                  Партнерские
                </TabsTrigger>
              </TabsList>
            </Tabs>
            <Button
              v-if="regionalTrendsHasSelection"
              variant="outline"
              size="sm"
              @click="resetRegionalTrendsLegend"
            >
              <RotateCcw class="mr-1 h-3 w-3" />
              Сбросить
            </Button>
            <div class="flex items-center gap-2">
              <Switch id="normalized-trends" v-model="showTrendsNormalized" />
              <Label for="normalized-trends" class="cursor-pointer text-sm">
                Нормализованные значения
              </Label>
            </div>
            <div class="flex items-center gap-2">
              <Switch id="log-scale-trends" v-model="showTrendsLogScale" />
              <Label for="log-scale-trends" class="cursor-pointer text-sm">
                Лог. шкала
              </Label>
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
          </div>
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
            <BaseChart
              ref="regionalTrendsChartRef"
              :option="regionalTrendsChartOption"
              height="400px"
              @legend-select-changed="handleRegionalTrendsLegendChange"
            />
          </template>
        </CardContent>
      </Card>
    </div>
  </section>
</template>
