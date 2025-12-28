<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { LayoutDashboard, RefreshCw } from "lucide-vue-next";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import { Button } from "@/shared/ui/button";
import { Skeleton } from "@/shared/ui/skeleton";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/shared/ui/select";
import { api } from "@/shared/api";
import { useUserStore } from "@/shared/stores/user";
import IndicatorCard from "./ui/IndicatorCard.vue";
import MyTasksSection from "./ui/MyTasksSection.vue";
import MyActivitySection from "./ui/MyActivitySection.vue";
import RecentDecisionsSection from "./ui/RecentDecisionsSection.vue";
import { ref, watch } from "vue";

const userStore = useUserStore();

const selectedYear = ref<string>("");

const {
  data: summaryData,
  isPending: isSummaryPending,
  refetch,
} = useQuery({
  queryKey: computed(() => ["home", "indicators-summary", selectedYear.value]),
  queryFn: () =>
    api.getIndicatorsSummary(
      selectedYear.value ? { year: parseInt(selectedYear.value) } : {},
    ),
});

const indicators = computed(() =>
  (summaryData.value?.indicators || []).filter(
    (i) => i.indicator !== "ANOMALOUS_PRICES",
  ),
);
const availableYears = computed(() => summaryData.value?.availableYears || []);

// Set initial year when data loads
watch(
  availableYears,
  (years) => {
    if (years.length > 0 && !selectedYear.value) {
      selectedYear.value = String(years[0]);
    }
  },
  { immediate: true },
);

const greeting = computed(() => {
  const hour = new Date().getHours();
  if (hour < 12) return "Доброе утро";
  if (hour < 18) return "Добрый день";
  return "Добрый вечер";
});

const userName = computed(() => {
  const name = userStore.user?.name || "";
  return name.split(" ")[0] || "Пользователь";
});
</script>

<template>
  <Page>
    <PageHeader>
      <div
        class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between"
      >
        <div class="flex items-center gap-3">
          <div
            class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10"
          >
            <LayoutDashboard class="h-5 w-5 text-primary" />
          </div>
          <div>
            <PageTitle class="mb-0">{{ greeting }}, {{ userName }}</PageTitle>
            <p class="text-sm text-muted-foreground">
              Ваш рабочий стол аналитика
            </p>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <!-- Year selector -->
          <Select v-model="selectedYear">
            <SelectTrigger class="w-[120px]">
              <SelectValue placeholder="Год" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem
                v-for="year in availableYears"
                :key="year"
                :value="String(year)"
              >
                {{ year }}
              </SelectItem>
            </SelectContent>
          </Select>

          <!-- Refresh button -->
          <Button variant="outline" size="icon" @click="() => refetch()">
            <RefreshCw class="h-4 w-4" />
          </Button>
        </div>
      </div>
    </PageHeader>

    <PageContent>
      <!-- Indicators grid -->
      <section class="mb-8">
        <h2 class="mb-4 text-lg font-semibold">Индикаторы</h2>

        <!-- Loading state -->
        <template v-if="isSummaryPending">
          <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <div
              v-for="i in 7"
              :key="i"
              class="space-y-3 rounded-lg border p-4"
            >
              <div class="flex items-center justify-between">
                <Skeleton class="h-4 w-32" />
                <Skeleton class="h-5 w-10 rounded-full" />
              </div>
              <div class="grid grid-cols-2 gap-2">
                <Skeleton class="h-8 rounded" />
                <Skeleton class="h-8 rounded" />
                <Skeleton class="h-8 rounded" />
                <Skeleton class="h-8 rounded" />
              </div>
              <Skeleton class="h-3 w-24" />
            </div>
          </div>
        </template>

        <!-- Indicators cards -->
        <template v-else>
          <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <IndicatorCard
              v-for="indicator in indicators"
              :key="indicator.indicator"
              :indicator="indicator"
            />
          </div>
        </template>
      </section>

      <!-- Tasks and Activity sections -->
      <section class="grid gap-6 lg:grid-cols-3">
        <!-- My Tasks - takes more space -->
        <div class="lg:col-span-1">
          <MyTasksSection />
        </div>

        <!-- My Activity -->
        <div class="lg:col-span-1">
          <MyActivitySection />
        </div>

        <!-- Recent Decisions -->
        <div class="lg:col-span-1">
          <RecentDecisionsSection />
        </div>
      </section>
    </PageContent>
  </Page>
</template>
