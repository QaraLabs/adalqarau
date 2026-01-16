<script setup lang="ts">
import { computed, type HTMLAttributes } from "vue";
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
import type { EChartsOption } from "echarts";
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

const settingsStore = useSettingsStore();
const theme = computed(() => (settingsStore.theme === "dark" ? "dark" : "light"));
</script>

<template>
  <VChart
    :option="option"
    :theme="theme"
    :style="{ height: height || '400px', width: '100%' }"
    :loading="loading"
    :class="cn('w-full', props.class)"
    autoresize
  />
</template>
