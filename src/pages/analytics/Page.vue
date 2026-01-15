<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import { useRouter } from "vue-router";
import {
  AnalyticsChart,
  getChartsBySection,
  SECTION_TITLES,
  ANALYTICS_CHARTS,
  type ChartSection,
  type ChartConfig,
} from "@/widgets/analytics-chart";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from "@/shared/ui/sheet";
import { Switch } from "@/shared/ui/switch";
import { Label } from "@/shared/ui/label";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/router/pages";

const router = useRouter();
const userStore = useUserStore();

// Admin check
const isAdmin = computed(() =>
  userStore.user?.roles.includes("USER_ROLE_ADMIN"),
);

onMounted(() => {
  if (!isAdmin.value) {
    router.replace({ name: RouteName.Home });
  }
});

// Chart sections
const sections: ChartSection[] = ["indicators", "market", "risks"];

// Early year logic - hide current year data by default in months 1-3
const currentYear = new Date().getFullYear();
const currentMonth = new Date().getMonth() + 1; // 1-12
const isEarlyYear = currentMonth >= 1 && currentMonth <= 3;
const showCurrentYearData = ref(false);

// Effective toYear for charts - hide current year if early year and toggle is off
const effectiveToYear = computed(() => {
  if (isEarlyYear && !showCurrentYearData.value) {
    return currentYear - 1;
  }
  return currentYear;
});

// JSON Panel state
const jsonPanelOpen = ref(false);
const currentJsonData = ref<unknown>(null);
const currentJsonTitle = ref("");

const showJson = (data: unknown, title: string) => {
  currentJsonData.value = data;
  currentJsonTitle.value = title;
  jsonPanelOpen.value = true;
};

// Filter out zero/null/undefined values recursively from JSON
function filterZeroValues(obj: unknown): unknown {
  if (obj === null || obj === undefined || obj === 0) {
    return undefined;
  }
  if (Array.isArray(obj)) {
    const filtered = obj
      .map((item) => filterZeroValues(item))
      .filter((item) => item !== undefined);
    return filtered.length > 0 ? filtered : undefined;
  }
  if (typeof obj === "object") {
    const filtered: Record<string, unknown> = {};
    for (const [key, value] of Object.entries(obj)) {
      const filteredValue = filterZeroValues(value);
      if (filteredValue !== undefined) {
        filtered[key] = filteredValue;
      }
    }
    return Object.keys(filtered).length > 0 ? filtered : undefined;
  }
  return obj;
}

// Format JSON for display (with zero filtering)
const formattedJson = computed(() => {
  try {
    const filtered = filterZeroValues(currentJsonData.value);
    return JSON.stringify(filtered, null, 2);
  } catch {
    return "Ошибка форматирования JSON";
  }
});

// Get primary charts for a section (excluding normalized variants that are shown alongside their pairs)
function getPrimaryChartsForSection(section: ChartSection): ChartConfig[] {
  return getChartsBySection(section).filter((chart) => !chart.isNormalized);
}

// Get the paired normalized chart for a given chart
function getPairedChart(chart: ChartConfig): ChartConfig | undefined {
  if (!chart.pairedWith) return undefined;
  return ANALYTICS_CHARTS.find((c) => c.key === chart.pairedWith);
}
</script>

<template>
  <div v-if="isAdmin" class="flex flex-col gap-8 p-6">
    <!-- Header -->
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight">Визуализация</h1>
        <p class="text-muted-foreground">
          Аналитические графики рынка государственных закупок
        </p>
      </div>
      <!-- Early year toggle - only shown in Jan-Mar -->
      <div v-if="isEarlyYear" class="flex items-center gap-2">
        <Switch
          id="show-current-year"
          v-model:checked="showCurrentYearData"
        />
        <Label for="show-current-year" class="text-sm">
          Показать {{ currentYear }} год
        </Label>
      </div>
    </div>

    <!-- Chart sections -->
    <section v-for="section in sections" :key="section" class="space-y-4">
      <h2 class="text-lg font-medium text-foreground">
        {{ SECTION_TITLES[section] }}
      </h2>
      <div class="grid gap-6 lg:grid-cols-2">
        <template
          v-for="chart in getPrimaryChartsForSection(section)"
          :key="chart.key"
        >
          <!-- Paired charts: show side by side with full row width -->
          <template v-if="getPairedChart(chart)">
            <AnalyticsChart
              :config="chart"
              :effective-to-year="effectiveToYear"
              @show-json="showJson"
            />
            <AnalyticsChart
              :config="getPairedChart(chart)!"
              :effective-to-year="effectiveToYear"
              @show-json="showJson"
            />
          </template>
          <!-- Single chart: just render normally -->
          <AnalyticsChart
            v-else
            :config="chart"
            :effective-to-year="effectiveToYear"
            @show-json="showJson"
          />
        </template>
      </div>
    </section>

    <!-- JSON Panel -->
    <Sheet v-model:open="jsonPanelOpen">
      <SheetContent side="right" class="w-[600px] sm:max-w-[600px]">
        <SheetHeader>
          <SheetTitle>{{ currentJsonTitle }}</SheetTitle>
          <SheetDescription> JSON ответ API </SheetDescription>
        </SheetHeader>
        <div class="mt-4 h-[calc(100vh-120px)] overflow-auto">
          <pre class="rounded-lg bg-muted p-4 font-mono text-xs">{{
            formattedJson
          }}</pre>
        </div>
      </SheetContent>
    </Sheet>
  </div>
</template>
