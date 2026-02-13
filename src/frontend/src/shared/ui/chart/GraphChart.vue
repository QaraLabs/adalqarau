<script setup lang="ts">
import { computed, ref, type HTMLAttributes } from "vue";
import { use } from "echarts/core";
import { CanvasRenderer } from "echarts/renderers";
import { GraphChart as EGraphChart } from "echarts/charts";
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
} from "echarts/components";
import VChart from "vue-echarts";
import type { EChartsOption } from "echarts";
import { useSettingsStore } from "@/shared/stores/settings";
import { cn } from "@/shared/ui/utils";

use([
  CanvasRenderer,
  EGraphChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
]);

const props = defineProps<{
  option: EChartsOption;
  height?: string;
  loading?: boolean;
  class?: HTMLAttributes["class"];
}>();

const emit = defineEmits<{
  click: [params: Record<string, unknown>];
}>();

const chartRef = ref<InstanceType<typeof VChart> | null>(null);
const settingsStore = useSettingsStore();
const theme = computed(() =>
  settingsStore.theme === "dark" ? "dark" : "light",
);
const chartKey = computed(() => `graph-chart-${theme.value}`);

const handleClick = (params: Record<string, unknown>) => {
  emit("click", params);
};

defineExpose({ chartRef });
</script>

<template>
  <VChart
    :key="chartKey"
    ref="chartRef"
    :option="option"
    :theme="theme"
    :style="{ height: height || '600px', width: '100%' }"
    :loading="loading"
    :class="cn('w-full', props.class)"
    autoresize
    @click="handleClick"
  />
</template>
