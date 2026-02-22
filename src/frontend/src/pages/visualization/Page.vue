<script setup lang="ts">
import { defineAsyncComponent, ref } from "vue";
import { BarChart3 } from "lucide-vue-next";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import { Switch } from "@/shared/ui/switch";
import { Label } from "@/shared/ui/label";
const MarketGrowthSection = defineAsyncComponent(
  () => import("./ui/MarketGrowthSection.vue"),
);
const TenderCompetitionSection = defineAsyncComponent(
  () => import("./ui/TenderCompetitionSection.vue"),
);
const IndicatorTrendsSection = defineAsyncComponent(
  () => import("./ui/IndicatorTrendsSection.vue"),
);
const RegionalAnalysisSection = defineAsyncComponent(
  () => import("./ui/RegionalAnalysisSection.vue"),
);
const ProcurementTypesSection = defineAsyncComponent(
  () => import("./ui/ProcurementTypesSection.vue"),
);
const CompanyGraphSection = defineAsyncComponent(
  () => import("./ui/CompanyGraphSection.vue"),
);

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

      <!-- Company Graph Section -->
      <CompanyGraphSection
        :show-current-year="showCurrentYear"
        :current-year="currentYear"
      />
    </PageContent>
  </Page>
</template>
