<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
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
import { Popover, PopoverContent, PopoverTrigger } from "@/shared/ui/popover";
import { Checkbox } from "@/shared/ui/checkbox";
import { Badge } from "@/shared/ui/badge";
import { api } from "@/shared/api";
import { generateDistinctColors } from "@/shared/lib/chart-colors";
import { getLastUpdated } from "@/shared/lib/last-updated";
import LastUpdatedLabel from "@/shared/ui/last-updated/LastUpdatedLabel.vue";

const props = defineProps<{
  showCurrentYear: boolean;
  currentYear: number;
}>();

const { data, isPending } = useQuery({
  queryKey: ["visualization", "procurement-by-trade-method"],
  queryFn: () => api.getProcurementByTradeMethod({}),
  staleTime: 30 * 60 * 1000, // 30 minutes
  gcTime: 30 * 60 * 1000, // 30 minutes
});

// Selected trade methods for filtering - using reactive object for proper Vue reactivity
const selectedMethods = reactive<Record<string, boolean>>({});

// Track if initial selection has been done
const initializedSelection = ref(false);

// Initialize selected methods when data loads
watch(
  () => data.value?.tradeMethods,
  (methods) => {
    if (methods && !initializedSelection.value) {
      initializedSelection.value = true;
      // Select top 10 by total count by default
      const sorted = [...methods].sort((a, b) => {
        const totalA =
          a.years?.reduce((sum, y) => sum + Number(y.count || 0), 0) || 0;
        const totalB =
          b.years?.reduce((sum, y) => sum + Number(y.count || 0), 0) || 0;
        return totalB - totalA;
      });
      sorted.slice(0, 10).forEach((m) => {
        if (m.tradeMethod) selectedMethods[m.tradeMethod] = true;
      });
    }
  },
  { immediate: true },
);

// All available trade methods
const allTradeMethods = computed((): string[] =>
  (data.value?.tradeMethods || [])
    .map((m) => m.tradeMethod)
    .filter((m): m is string => !!m)
    .sort(),
);

const toggleMethod = (method: string) => {
  selectedMethods[method] = !selectedMethods[method];
};

const selectAllMethods = () => {
  allTradeMethods.value.forEach((m) => {
    selectedMethods[m] = true;
  });
};

const clearAllMethods = () => {
  Object.keys(selectedMethods).forEach((m) => {
    selectedMethods[m] = false;
  });
};

// Helper to count selected methods
const selectedCount = computed(
  () => Object.values(selectedMethods).filter(Boolean).length,
);

// Computed properties for selection state
const isAllSelected = computed(
  () =>
    allTradeMethods.value.length > 0 &&
    selectedCount.value === allTradeMethods.value.length,
);

const isNoneSelected = computed(() => selectedCount.value === 0);

// Badge display text
const badgeText = computed(() => {
  if (isAllSelected.value) return "Все";
  if (isNoneSelected.value) return "0";
  return `${selectedCount.value}/${allTradeMethods.value.length}`;
});

// Filter data by selected methods
const filteredTradeMethods = computed(() =>
  (data.value?.tradeMethods || []).filter(
    (m) => m.tradeMethod && selectedMethods[m.tradeMethod],
  ),
);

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

// Build color map for consistent colors across filtered views
const methodColorMap = computed(() => {
  const methods = allTradeMethods.value;
  const colors = generateDistinctColors(methods.length);
  const map = new Map<string, string>();
  methods.forEach((method, i) => {
    map.set(method, colors[i] || "#888888");
  });
  return map;
});

const stackedBarChartOption = computed<EChartsOption>(() => {
  if (!filteredTradeMethods.value.length) return {};

  // Get all years
  const allYears = new Set<number>();
  filteredTradeMethods.value.forEach((tm) => {
    tm.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });

  // Filter years based on showCurrentYear toggle
  let years = Array.from(allYears).sort((a, b) => a - b);
  if (!props.showCurrentYear) {
    years = years.filter((y) => y !== props.currentYear);
  }

  const series = filteredTradeMethods.value.map((tm, i) => {
    const yearMap = new Map(tm.years?.map((y) => [y.year, y.count]) || []);
    const seriesData = years.map((y) => Number(yearMap.get(y) || 0));
    const methodName = tm.tradeMethod || `Способ ${i + 1}`;

    return {
      name: methodName,
      type: "bar" as const,
      stack: "total",
      emphasis: { focus: "series" as const },
      data: seriesData,
      itemStyle: { color: methodColorMap.value.get(methodName) || "#888888" },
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
  if (!filteredTradeMethods.value.length) return {};

  // Get all years
  const allYears = new Set<number>();
  filteredTradeMethods.value.forEach((tm) => {
    tm.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });

  // Filter years based on showCurrentYear toggle
  let years = Array.from(allYears).sort((a, b) => a - b);
  if (!props.showCurrentYear) {
    years = years.filter((y) => y !== props.currentYear);
  }

  // Calculate totals per year for percentage (only from filtered methods)
  const yearTotals = new Map<number, number>();
  years.forEach((year) => {
    let total = 0;
    filteredTradeMethods.value.forEach((tm) => {
      const yData = tm.years?.find((y) => y.year === year);
      total += Number(yData?.count || 0);
    });
    yearTotals.set(year, total);
  });

  const series = filteredTradeMethods.value.map((tm, i) => {
    const yearMap = new Map(tm.years?.map((y) => [y.year, y.count]) || []);
    const seriesData = years.map((y) => {
      const count = Number(yearMap.get(y) || 0);
      const total = yearTotals.get(y) || 1;
      return Number(((count / total) * 100).toFixed(2));
    });
    const methodName = tm.tradeMethod || `Способ ${i + 1}`;

    return {
      name: methodName,
      type: "line" as const,
      stack: "Total",
      areaStyle: {},
      emphasis: { focus: "series" as const },
      data: seriesData,
      itemStyle: { color: methodColorMap.value.get(methodName) || "#888888" },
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
    <div class="mb-4 flex items-center justify-between">
      <div class="flex items-center gap-2">
        <FileText class="h-5 w-5 text-primary" />
        <h2 class="text-lg font-semibold">Способы закупки</h2>
      </div>

      <!-- Trade method filter -->
      <div class="flex items-center gap-2">
        <LastUpdatedLabel
          :value="getLastUpdated(data)"
          refresh-target="REFRESH_TARGET_VISUALIZATION"
        />
        <Popover>
          <PopoverTrigger as-child>
            <Button variant="outline" size="sm" class="h-8">
              Способы закупки
              <Badge
                :variant="isAllSelected ? 'default' : 'secondary'"
                class="ml-2"
              >
                {{ badgeText }}
              </Badge>
            </Button>
          </PopoverTrigger>
          <PopoverContent class="w-80 p-0" align="end">
            <div class="flex items-center justify-between border-b p-3">
              <span class="text-sm font-medium">Выберите способы</span>
              <div class="flex gap-1">
                <Button
                  variant="ghost"
                  size="sm"
                  class="h-7 px-2 text-xs"
                  @click="selectAllMethods"
                >
                  Все
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  class="h-7 px-2 text-xs"
                  @click="clearAllMethods"
                >
                  Очистить
                </Button>
              </div>
            </div>
            <div
              v-if="initializedSelection"
              class="max-h-[300px] overflow-y-auto p-2"
            >
              <label
                v-for="method in allTradeMethods"
                :key="method"
                class="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 hover:bg-muted"
              >
                <Checkbox
                  :model-value="!!selectedMethods[method]"
                  @update:model-value="toggleMethod(method)"
                />
                <div
                  class="h-3 w-3 shrink-0 rounded-sm"
                  :style="{ backgroundColor: methodColorMap.get(method) }"
                />
                <span class="truncate text-sm">{{ method }}</span>
              </label>
            </div>
            <div v-else class="p-4 text-center text-sm text-muted-foreground">
              Загрузка...
            </div>
          </PopoverContent>
        </Popover>
      </div>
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
