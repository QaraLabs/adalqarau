<script setup lang="ts">
import { computed, ref } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { TrendingUp, RotateCcw } from "lucide-vue-next";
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
import { SEMANTIC_COLORS } from "@/shared/lib/chart-colors";
import { getLastUpdated } from "@/shared/lib/last-updated";
import LastUpdatedLabel from "@/shared/ui/last-updated/LastUpdatedLabel.vue";

const props = defineProps<{
  showCurrentYear: boolean;
  currentYear: number;
}>();

const { data, isPending } = useQuery({
  queryKey: ["visualization", "market-stats"],
  queryFn: () => api.getMarketStats({}),
  staleTime: 30 * 60 * 1000, // 30 minutes
  gcTime: 30 * 60 * 1000, // 30 minutes
});

// Chart refs for legend reset
const yearlyChartRef = ref<InstanceType<typeof BaseChart> | null>(null);
const cumulativeChartRef = ref<InstanceType<typeof BaseChart> | null>(null);

// Track if any legend items are deselected
const yearlyHasSelection = ref(false);
const cumulativeHasSelection = ref(false);

const handleYearlyLegendChange = (selected: Record<string, boolean>) => {
  yearlyHasSelection.value = Object.values(selected).some((v) => !v);
};

const handleCumulativeLegendChange = (selected: Record<string, boolean>) => {
  cumulativeHasSelection.value = Object.values(selected).some((v) => !v);
};

const resetYearlyLegend = () => {
  yearlyChartRef.value?.resetLegendSelection();
  yearlyHasSelection.value = false;
};

const resetCumulativeLegend = () => {
  cumulativeChartRef.value?.resetLegendSelection();
  cumulativeHasSelection.value = false;
};

// Filter years based on showCurrentYear toggle
const filteredYears = computed(() => {
  if (!data.value?.years) return [];
  if (props.showCurrentYear) return data.value.years;
  return data.value.years.filter((y) => y.year !== props.currentYear);
});

const yearlyChartOption = computed<EChartsOption>(() => {
  if (!filteredYears.value.length) return {};

  const years = filteredYears.value
    .map((y) => y.year)
    .filter((y): y is number => y !== undefined);
  const contracts = filteredYears.value.map((y) =>
    Number(y.contractCount || 0),
  );
  const suppliers = filteredYears.value.map((y) =>
    Number(y.uniqueSuppliers || 0),
  );
  const customers = filteredYears.value.map((y) =>
    Number(y.uniqueCustomers || 0),
  );

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
    },
    legend: {
      data: ["Договоры", "Поставщики", "Заказчики"],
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
        name: "Договоры",
        type: "bar",
        data: contracts,
        itemStyle: { color: SEMANTIC_COLORS.contracts },
      },
      {
        name: "Поставщики",
        type: "bar",
        data: suppliers,
        itemStyle: { color: SEMANTIC_COLORS.suppliers },
      },
      {
        name: "Заказчики",
        type: "bar",
        data: customers,
        itemStyle: { color: SEMANTIC_COLORS.customers },
      },
    ],
  };
});

const cumulativeChartOption = computed<EChartsOption>(() => {
  if (!filteredYears.value.length) return {};

  const years = filteredYears.value
    .map((y) => y.year)
    .filter((y): y is number => y !== undefined);

  // Calculate cumulative values
  let cumContracts = 0;
  let cumSuppliers = 0;
  let cumCustomers = 0;

  const contractsCum = filteredYears.value.map((y) => {
    cumContracts += Number(y.contractCount || 0);
    return cumContracts;
  });
  const suppliersCum = filteredYears.value.map((y) => {
    cumSuppliers += Number(y.uniqueSuppliers || 0);
    return cumSuppliers;
  });
  const customersCum = filteredYears.value.map((y) => {
    cumCustomers += Number(y.uniqueCustomers || 0);
    return cumCustomers;
  });

  return {
    tooltip: {
      trigger: "axis",
    },
    legend: {
      data: [
        "Договоры (накопл.)",
        "Поставщики (накопл.)",
        "Заказчики (накопл.)",
      ],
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
        name: "Договоры (накопл.)",
        type: "line",
        data: contractsCum,
        smooth: true,
        itemStyle: { color: SEMANTIC_COLORS.contracts },
        areaStyle: { opacity: 0.1 },
      },
      {
        name: "Поставщики (накопл.)",
        type: "line",
        data: suppliersCum,
        smooth: true,
        itemStyle: { color: SEMANTIC_COLORS.suppliers },
        areaStyle: { opacity: 0.1 },
      },
      {
        name: "Заказчики (накопл.)",
        type: "line",
        data: customersCum,
        smooth: true,
        itemStyle: { color: SEMANTIC_COLORS.customers },
        areaStyle: { opacity: 0.1 },
      },
    ],
  };
});

const formatNumber = (n: number | string | undefined) => {
  const num = Number(n || 0);
  return num.toLocaleString("ru-RU");
};
</script>

<template>
  <section>
    <div class="mb-4 flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <TrendingUp class="h-5 w-5 text-primary" />
        <h2 class="text-lg font-semibold">Рост рынка</h2>
      </div>
      <LastUpdatedLabel
        :value="getLastUpdated(data)"
        refresh-target="REFRESH_TARGET_VISUALIZATION"
      />
    </div>

    <!-- Stats Cards -->
    <div class="mb-6 grid gap-4 md:grid-cols-3">
      <Card>
        <CardContent class="pt-6">
          <div class="text-2xl font-bold text-blue-500">
            <template v-if="isPending">
              <Skeleton class="h-8 w-24" />
            </template>
            <template v-else>
              {{ formatNumber(data?.totalContracts) }}
            </template>
          </div>
          <p class="text-sm text-muted-foreground">Всего договоров</p>
        </CardContent>
      </Card>
      <Card>
        <CardContent class="pt-6">
          <div class="text-2xl font-bold text-green-500">
            <template v-if="isPending">
              <Skeleton class="h-8 w-24" />
            </template>
            <template v-else>
              {{ formatNumber(data?.totalSuppliers) }}
            </template>
          </div>
          <p class="text-sm text-muted-foreground">Всего поставщиков</p>
        </CardContent>
      </Card>
      <Card>
        <CardContent class="pt-6">
          <div class="text-2xl font-bold text-amber-500">
            <template v-if="isPending">
              <Skeleton class="h-8 w-24" />
            </template>
            <template v-else>
              {{ formatNumber(data?.totalCustomers) }}
            </template>
          </div>
          <p class="text-sm text-muted-foreground">Всего заказчиков</p>
        </CardContent>
      </Card>
    </div>

    <!-- Charts -->
    <div class="grid gap-6 lg:grid-cols-2">
      <Card>
        <CardHeader class="flex-row items-center justify-between space-y-0">
          <div>
            <CardTitle
              >Новые договоры, поставщики, заказчики по годам</CardTitle
            >
            <CardDescription>
              Количество новых записей за каждый год
            </CardDescription>
          </div>
          <Button
            v-if="yearlyHasSelection"
            variant="outline"
            size="sm"
            @click="resetYearlyLegend"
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
              ref="yearlyChartRef"
              :option="yearlyChartOption"
              height="400px"
              @legend-select-changed="handleYearlyLegendChange"
            />
          </template>
        </CardContent>
      </Card>

      <Card>
        <CardHeader class="flex-row items-center justify-between space-y-0">
          <div>
            <CardTitle>Накопительный рост</CardTitle>
            <CardDescription>
              Общее количество с начала периода
            </CardDescription>
          </div>
          <Button
            v-if="cumulativeHasSelection"
            variant="outline"
            size="sm"
            @click="resetCumulativeLegend"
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
              ref="cumulativeChartRef"
              :option="cumulativeChartOption"
              height="400px"
              @legend-select-changed="handleCumulativeLegendChange"
            />
          </template>
        </CardContent>
      </Card>
    </div>
  </section>
</template>
