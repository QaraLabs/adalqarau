<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import VChart from "vue-echarts";
import { use } from "echarts/core";
import { CanvasRenderer } from "echarts/renderers";
import { LineChart, BarChart, PieChart } from "echarts/charts";
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
} from "echarts/components";
import { Card, CardContent, CardHeader, CardTitle } from "@/shared/ui/card";
import { Button } from "@/shared/ui/button";
import { Skeleton } from "@/shared/ui/skeleton";
import { Switch } from "@/shared/ui/switch";
import { Label } from "@/shared/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/shared/ui/select";
import { Code, X } from "lucide-vue-next";
import { type ChartConfig, DEFAULT_FROM_YEAR } from "../config";

// Register ECharts components
use([
  CanvasRenderer,
  LineChart,
  BarChart,
  PieChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
]);

const props = defineProps<{
  config: ChartConfig;
  effectiveToYear: number;
}>();

const emit = defineEmits<{
  (e: "show-json", data: unknown, title: string): void;
}>();

// Year filter state
const currentYear = new Date().getFullYear();
// Show up to previous year (e.g., if 2026, show up to 2025)
const maxDisplayYear = currentYear - 1;
const selectedFromYear = ref(DEFAULT_FROM_YEAR);
const selectedToYear = ref(maxDisplayYear);
const showAllYears = ref(true);
// For single year filter mode: whether to show all time data
const showAllTime = ref(false); // Default to showing specific year, not all time
const selectedSingleYear = ref(maxDisplayYear); // Default to previous year
// Participant count for cobidders (2=pairs, 3=triples, 4=quadruples)
const selectedParticipantCount = ref(2);

// Watch for effectiveToYear changes from parent
watch(
  () => props.effectiveToYear,
  (newVal) => {
    // Cap at maxDisplayYear
    selectedToYear.value = Math.min(newVal, maxDisplayYear);
  },
  { immediate: true },
);

// Generate available years for selector (2016 to previous year)
const availableYears = computed(() => {
  const years: number[] = [];
  for (let y = DEFAULT_FROM_YEAR; y <= maxDisplayYear; y++) {
    years.push(y);
  }
  return years;
});

// Display value for toYear selector (uses maxDisplayYear when "Все" is on)
const displayToYear = computed(() =>
  showAllYears.value ? maxDisplayYear : selectedToYear.value,
);

// Effective year parameters for query
const yearParams = computed(() => {
  // For single year filter (regional charts): use 0 for all time, or selected year
  if (props.config.singleYearFilter) {
    return {
      fromYear: DEFAULT_FROM_YEAR,
      toYear: showAllTime.value ? 0 : selectedSingleYear.value,
      participantCount: props.config.supportsParticipantCount
        ? selectedParticipantCount.value
        : undefined,
    };
  }
  // For range year filter (trend charts): use from-to range
  return {
    fromYear: showAllYears.value ? DEFAULT_FROM_YEAR : selectedFromYear.value,
    toYear: displayToYear.value,
    participantCount: props.config.supportsParticipantCount
      ? selectedParticipantCount.value
      : undefined,
  };
});

// Analytics data doesn't change frequently - use long cache times
const ANALYTICS_STALE_TIME = 30 * 60 * 1000; // 30 minutes
const ANALYTICS_GC_TIME = 60 * 60 * 1000; // 1 hour

const { data, isPending, isError } = useQuery({
  queryKey: computed(() => [
    "analytics",
    props.config.key,
    yearParams.value.fromYear,
    yearParams.value.toYear,
    yearParams.value.participantCount,
  ]),
  queryFn: () => props.config.queryFn(yearParams.value),
  staleTime: ANALYTICS_STALE_TIME,
  gcTime: ANALYTICS_GC_TIME,
});

// Click isolation - track which series is isolated
const isolatedSeriesName = ref<string | null>(null);

const baseChartOption = computed(() => {
  if (!data.value) return {};
  return props.config.transformer(data.value);
});

// Apply isolation filter to chart options
const chartOption = computed(() => {
  const options = baseChartOption.value;
  if (!isolatedSeriesName.value || !options.series) return options;

  // Filter series to only show isolated one
  const filteredSeries = (options.series as Array<{ name?: string }>).filter(
    (s) => s.name === isolatedSeriesName.value,
  );

  return {
    ...options,
    series: filteredSeries,
  };
});

// Handle chart click to isolate series
function handleChartClick(params: { seriesName?: string }) {
  if (params.seriesName && params.seriesName !== isolatedSeriesName.value) {
    isolatedSeriesName.value = params.seriesName;
  }
}

function resetIsolation() {
  isolatedSeriesName.value = null;
}
</script>

<template>
  <Card>
    <CardHeader class="space-y-2 pb-2">
      <div class="flex flex-row items-center justify-between">
        <div>
          <CardTitle class="text-base font-medium">
            {{ config.title }}
          </CardTitle>
          <p class="text-sm text-muted-foreground">
            {{ config.description }}
          </p>
        </div>
        <div class="flex items-center gap-1">
          <Button
            v-if="isolatedSeriesName"
            variant="outline"
            size="sm"
            class="h-8 gap-1 text-xs"
            @click="resetIsolation"
          >
            <X class="h-3 w-3" />
            {{ isolatedSeriesName }}
          </Button>
          <Button
            variant="ghost"
            size="icon"
            :disabled="isPending || isError"
            @click="emit('show-json', data, config.title)"
          >
            <Code class="h-4 w-4" />
          </Button>
        </div>
      </div>
      <!-- Year filter controls - Single year mode (for regional charts) -->
      <div
        v-if="config.supportsYearFilter && config.singleYearFilter"
        class="flex items-center gap-2 pt-1"
      >
        <div class="flex items-center gap-1">
          <Switch
            :id="`all-time-${config.key}`"
            v-model:checked="showAllTime"
            class="scale-75"
          />
          <Label :for="`all-time-${config.key}`" class="text-xs">Все</Label>
        </div>
        <Select
          v-model="selectedSingleYear"
          :disabled="showAllTime"
        >
          <SelectTrigger class="h-7 w-20 text-xs">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem
              v-for="y in availableYears"
              :key="y"
              :value="y"
            >
              {{ y }}
            </SelectItem>
          </SelectContent>
        </Select>
        <!-- Participant count selector for cobidders -->
        <template v-if="config.supportsParticipantCount">
          <span class="text-xs text-muted-foreground">|</span>
          <Select v-model="selectedParticipantCount">
            <SelectTrigger class="h-7 w-24 text-xs">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem :value="2">2 пары</SelectItem>
              <SelectItem :value="3">3 пары</SelectItem>
              <SelectItem :value="4">4 пары</SelectItem>
            </SelectContent>
          </Select>
        </template>
      </div>
      <!-- Year filter controls - Range mode (for trend charts) -->
      <div
        v-else-if="config.supportsYearFilter"
        class="flex items-center gap-2 pt-1"
      >
        <Select
          v-model="selectedFromYear"
          :disabled="showAllYears"
        >
          <SelectTrigger class="h-7 w-20 text-xs">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem
              v-for="y in availableYears"
              :key="y"
              :value="y"
            >
              {{ y }}
            </SelectItem>
          </SelectContent>
        </Select>
        <span class="text-xs text-muted-foreground">—</span>
        <Select
          :key="`to-year-${displayToYear}`"
          :model-value="displayToYear"
          :disabled="showAllYears"
          @update:model-value="(v) => (selectedToYear = v as number)"
        >
          <SelectTrigger class="h-7 w-20 text-xs">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem
              v-for="y in availableYears"
              :key="y"
              :value="y"
            >
              {{ y }}
            </SelectItem>
          </SelectContent>
        </Select>
        <div class="ml-2 flex items-center gap-1">
          <Switch
            :id="`show-all-${config.key}`"
            v-model:checked="showAllYears"
            class="scale-75"
          />
          <Label :for="`show-all-${config.key}`" class="text-xs">Все</Label>
        </div>
        <!-- Participant count selector for cobidders -->
        <template v-if="config.supportsParticipantCount">
          <span class="text-xs text-muted-foreground">|</span>
          <Select v-model="selectedParticipantCount">
            <SelectTrigger class="h-7 w-24 text-xs">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem :value="2">2 пары</SelectItem>
              <SelectItem :value="3">3 пары</SelectItem>
              <SelectItem :value="4">4 пары</SelectItem>
            </SelectContent>
          </Select>
        </template>
      </div>
    </CardHeader>
    <CardContent>
      <Skeleton v-if="isPending" class="h-80 w-full" />
      <div
        v-else-if="isError"
        class="flex h-80 items-center justify-center text-muted-foreground"
      >
        Ошибка загрузки данных
      </div>
      <VChart
        v-else
        :option="chartOption"
        style="height: 320px; width: 100%"
        autoresize
        @click="handleChartClick"
      />
    </CardContent>
  </Card>
</template>
