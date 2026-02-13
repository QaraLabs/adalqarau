<script setup lang="ts">
import { computed, ref, type HTMLAttributes } from "vue";
import { use } from "echarts/core";
import { CanvasRenderer } from "echarts/renderers";
import { BarChart, LineChart, PieChart } from "echarts/charts";
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DataZoomComponent,
} from "echarts/components";
import VChart from "vue-echarts";
import type { EChartsOption, ECharts } from "echarts";
import { useSettingsStore } from "@/shared/stores/settings";
import { cn } from "@/shared/ui/utils";

use([
  CanvasRenderer,
  BarChart,
  LineChart,
  PieChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DataZoomComponent,
]);

const props = defineProps<{
  option: EChartsOption;
  height?: string;
  loading?: boolean;
  class?: HTMLAttributes["class"];
}>();

const emit = defineEmits<{
  legendSelectChanged: [selected: Record<string, boolean>];
}>();

const chartRef = ref<InstanceType<typeof VChart> | null>(null);
const settingsStore = useSettingsStore();
const theme = computed(() =>
  settingsStore.theme === "dark" ? "dark" : "light",
);
const chartKey = computed(() => `base-chart-${theme.value}`);

const handleLegendSelectChanged = (params: {
  selected: Record<string, boolean>;
}) => {
  emit("legendSelectChanged", params.selected);
};

// Reset all legend selections to visible
const resetLegendSelection = () => {
  const chart = chartRef.value as unknown as ECharts | null;
  if (chart) {
    // Get all series names and select them all
    const option = chart.getOption();
    const series = option?.series as Array<{ name?: string }> | undefined;
    if (series) {
      series.forEach((s) => {
        if (s.name) {
          chart.dispatchAction({ type: "legendSelect", name: s.name });
        }
      });
    }
  }
};

defineExpose({ resetLegendSelection });
</script>

<template>
  <VChart
    :key="chartKey"
    ref="chartRef"
    :option="option"
    :theme="theme"
    :style="{ height: height || '400px', width: '100%' }"
    :loading="loading"
    :class="cn('w-full', props.class)"
    autoresize
    @legendselectchanged="handleLegendSelectChanged"
  />
</template>
