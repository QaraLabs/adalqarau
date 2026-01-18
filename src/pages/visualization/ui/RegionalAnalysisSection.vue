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

const props = defineProps<{
  showCurrentYear: boolean;
  currentYear: number;
}>();

const selectedRegionId = ref<string | undefined>(undefined);
// Toggle for normalized view (indicators per 1000 contracts)
const showNormalized = ref(false);
const showTrendsNormalized = ref(false);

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
const cacheConfig = { staleTime: 5 * 60 * 1000, gcTime: 30 * 60 * 1000 };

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

  // Get all unique indicators
  const allIndicators = new Set<string>();
  regionsData.value.regions.forEach((r) => {
    r.indicators?.forEach((ind) => {
      if (ind.indicator) allIndicators.add(ind.indicator);
    });
  });

  const indicators = Array.from(allIndicators);

  // For normalized view, filter regions with zero contracts
  let filteredRegions = showNormalized.value
    ? regionsData.value.regions.filter((r) => Number(r.totalContracts || 0) > 0)
    : [...regionsData.value.regions];

  // Sort regions by total indicator value (descending)
  // Takes into account: normalized view and selected legend items
  filteredRegions = filteredRegions.sort((a, b) => {
    const calcTotal = (region: typeof a) => {
      let total = 0;
      region.indicators?.forEach((ind) => {
        // Check if this indicator is selected (or if no selection tracking yet, include all)
        const label = getIndicatorLabel(ind.indicator || "");
        const isSelected =
          Object.keys(selectedRegionIndicators.value).length === 0 ||
          selectedRegionIndicators.value[label] !== false;

        if (isSelected) {
          const count = Number(ind.count || 0);
          if (showNormalized.value) {
            const contracts = Number(region.totalContracts || 1);
            total += (count / contracts) * 1000;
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
    const data = filteredRegions.map((r) => {
      const ind = r.indicators?.find((i) => i.indicator === indicator);
      const count = Number(ind?.count || 0);

      if (showNormalized.value) {
        const total = Number(r.totalContracts || 1);
        return Number(((count / total) * 1000).toFixed(2));
      }
      return count;
    });

    return {
      name: getIndicatorLabel(indicator),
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
              html += `${item.marker} ${item.seriesName}: ${item.value} на 1000 договоров<br/>`;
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
      type: "value",
      name: showNormalized.value ? "На 1000 договоров" : undefined,
      nameLocation: "middle",
      nameGap: 50,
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

// Create contracts by year map for regional trends normalization
const trendsContractsByYear = computed(() => {
  const map = new Map<number, number>();
  trendsData.value?.contractsByYears?.forEach(
    (y: { year?: number; count?: string }) => {
      if (y.year) map.set(y.year, Number(y.count || 0));
    },
  );
  return map;
});

const regionalTrendsChartOption = computed<EChartsOption>(() => {
  if (!trendsData.value?.indicators) return {};

  const allYears = new Set<number>();
  trendsData.value.indicators.forEach((ind) => {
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
    showTrendsNormalized.value && trendsContractsByYear.value.size > 0;

  const series = trendsData.value.indicators.map((ind) => {
    const yearMap = new Map(ind.years?.map((y) => [y.year, y.count]) || []);
    const data = years.map((y) => {
      const count = Number(yearMap.get(y) || 0);
      if (canNormalize) {
        const contracts = trendsContractsByYear.value.get(y) || 1;
        return Number(((count / contracts) * 1000).toFixed(2));
      }
      return count;
    });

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
              html += `${item.marker} ${item.seriesName}: ${item.value} на 1000 договоров<br/>`;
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
      type: "value",
      name: canNormalize ? "На 1000 договоров" : undefined,
      nameLocation: "middle",
      nameGap: 50,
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
      <!-- Indicators by Region (with normalized toggle) -->
      <Card>
        <CardHeader class="flex-row items-center justify-between space-y-0">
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
          <div class="flex items-center gap-3">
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
                На 1000 договоров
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
        <CardHeader class="flex-row items-center justify-between space-y-0">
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
          <div class="flex items-center gap-3">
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
                На 1000 договоров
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
