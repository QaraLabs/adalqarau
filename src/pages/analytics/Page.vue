<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import { useRouter } from "vue-router";
import {
  AnalyticsChart,
  getChartsBySection,
  SECTION_TITLES,
  type ChartSection,
} from "@/widgets/analytics-chart";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from "@/shared/ui/sheet";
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

// JSON Panel state
const jsonPanelOpen = ref(false);
const currentJsonData = ref<unknown>(null);
const currentJsonTitle = ref("");

const showJson = (data: unknown, title: string) => {
  currentJsonData.value = data;
  currentJsonTitle.value = title;
  jsonPanelOpen.value = true;
};

// Format JSON for display
const formattedJson = computed(() => {
  try {
    return JSON.stringify(currentJsonData.value, null, 2);
  } catch {
    return "Ошибка форматирования JSON";
  }
});
</script>

<template>
  <div v-if="isAdmin" class="flex flex-col gap-8 p-6">
    <!-- Header -->
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Визуализация</h1>
      <p class="text-muted-foreground">
        Аналитические графики рынка государственных закупок
      </p>
    </div>

    <!-- Chart sections -->
    <section v-for="section in sections" :key="section" class="space-y-4">
      <h2 class="text-lg font-medium text-foreground">
        {{ SECTION_TITLES[section] }}
      </h2>
      <div class="grid gap-6 lg:grid-cols-2">
        <AnalyticsChart
          v-for="chart in getChartsBySection(section)"
          :key="chart.key"
          :config="chart"
          @show-json="showJson"
        />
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
