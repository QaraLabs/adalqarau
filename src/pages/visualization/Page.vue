<script setup lang="ts">
import { ref } from "vue";
import { BarChart3, TriangleAlert } from "lucide-vue-next";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import { Switch } from "@/shared/ui/switch";
import { Label } from "@/shared/ui/label";
import MarketGrowthSection from "./ui/MarketGrowthSection.vue";
import TenderCompetitionSection from "./ui/TenderCompetitionSection.vue";
import IndicatorTrendsSection from "./ui/IndicatorTrendsSection.vue";
import RegionalAnalysisSection from "./ui/RegionalAnalysisSection.vue";
import ProcurementTypesSection from "./ui/ProcurementTypesSection.vue";

// Current year toggle - by default OFF (hide current year)
const currentYear = new Date().getFullYear();
const showCurrentYear = ref(false);
</script>

<template>
  <Page>
    <PageHeader>
      <div class="flex w-full items-center justify-between">
        <div class="flex items-center gap-3">
          <div
            class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10"
          >
            <BarChart3 class="h-5 w-5 text-primary" />
          </div>
          <div>
            <PageTitle class="mb-0">Визуализация</PageTitle>
            <p class="text-sm text-muted-foreground">
              Аналитика и графики по данным системы
            </p>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <Switch id="show-current-year" v-model="showCurrentYear" />
          <Label for="show-current-year" class="cursor-pointer">
            Показать {{ currentYear }} год
          </Label>
        </div>
      </div>
    </PageHeader>

    <!-- Data collection warning banner -->
    <div
      class="mx-6 mt-6 flex items-start gap-3 rounded-lg border border-amber-500/50 bg-amber-500/10 p-4"
    >
      <TriangleAlert class="h-5 w-5 shrink-0 text-amber-500" />
      <div class="text-sm">
        <p class="font-medium text-amber-600 dark:text-amber-400">
          Данные находятся в процессе сбора
        </p>
        <p class="mt-1 text-amber-600/80 dark:text-amber-400/80">
          Визуализация может отличаться от реальных показателей. Полный сбор
          данных планируется завершить к 1 февраля 2025 года.
        </p>
      </div>
    </div>

    <PageContent class="space-y-8">
      <!-- Market Growth Section -->
      <MarketGrowthSection
        :show-current-year="showCurrentYear"
        :current-year="currentYear"
      />

      <!-- Tender Competition Section -->
      <TenderCompetitionSection
        :show-current-year="showCurrentYear"
        :current-year="currentYear"
      />

      <!-- Indicator Trends Section -->
      <IndicatorTrendsSection
        :show-current-year="showCurrentYear"
        :current-year="currentYear"
      />

      <!-- Regional Analysis Section -->
      <RegionalAnalysisSection
        :show-current-year="showCurrentYear"
        :current-year="currentYear"
      />

      <!-- Procurement Types Section -->
      <ProcurementTypesSection
        :show-current-year="showCurrentYear"
        :current-year="currentYear"
      />
    </PageContent>
  </Page>
</template>
