<script setup lang="ts">
import { computed, ref } from "vue";
import { BarChart3 } from "lucide-vue-next";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import { Switch } from "@/shared/ui/switch";
import { Label } from "@/shared/ui/label";
import { useUserStore } from "@/shared/stores/user";
import MarketGrowthSection from "./ui/MarketGrowthSection.vue";
import TenderCompetitionSection from "./ui/TenderCompetitionSection.vue";
import IndicatorTrendsSection from "./ui/IndicatorTrendsSection.vue";
import RegionalAnalysisSection from "./ui/RegionalAnalysisSection.vue";
import ProcurementTypesSection from "./ui/ProcurementTypesSection.vue";

const userStore = useUserStore();
const isAdmin = computed(() =>
  userStore.user?.roles.includes("USER_ROLE_ADMIN"),
);

// Current year toggle - by default OFF (hide current year)
const currentYear = new Date().getFullYear();
const showCurrentYear = ref(false);
</script>

<template>
  <Page v-if="isAdmin">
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
          <Switch
            id="show-current-year"
            v-model:checked="showCurrentYear"
          />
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
    </PageContent>
  </Page>

  <!-- Access Denied -->
  <Page v-else>
    <PageContent>
      <div class="flex flex-col items-center justify-center py-16">
        <BarChart3 class="h-16 w-16 text-muted-foreground/50" />
        <h2 class="mt-4 text-xl font-semibold">Доступ ограничен</h2>
        <p class="text-muted-foreground">
          Эта страница доступна только администраторам
        </p>
      </div>
    </PageContent>
  </Page>
</template>
