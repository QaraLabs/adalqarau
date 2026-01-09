<script setup lang="ts">
import { ref, computed } from "vue";
import {
  TemporalTrendsChart,
  RegionalDistributionChart,
} from "@/widgets/charts";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/shared/ui/select";
import { Label } from "@/shared/ui/label";

const currentYear = new Date().getFullYear();

// Year filter for regional chart
const selectedYear = ref<string>("");

// Year range options for regional filter
const yearOptions = computed(() => {
  const years: { value: string; label: string }[] = [
    { value: "", label: "All years" },
  ];
  for (let y = currentYear; y >= 2016; y--) {
    years.push({ value: String(y), label: String(y) });
  }
  return years;
});

const yearFilter = computed(() => {
  return selectedYear.value ? parseInt(selectedYear.value) : undefined;
});
</script>

<template>
  <div class="flex flex-col gap-6 p-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight">Analytics</h1>
        <p class="text-muted-foreground">
          Visualizations for temporal trends and regional distribution of indicators
        </p>
      </div>
    </div>

    <!-- Temporal Trends Chart (Figure 2) -->
    <TemporalTrendsChart :from-year="2016" :to-year="currentYear" />

    <!-- Regional Distribution Chart (Figure 3) -->
    <div class="space-y-4">
      <div class="flex items-center gap-4">
        <Label>Filter by year:</Label>
        <Select v-model="selectedYear">
          <SelectTrigger class="w-40">
            <SelectValue placeholder="All years" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem
              v-for="option in yearOptions"
              :key="option.value"
              :value="option.value"
            >
              {{ option.label }}
            </SelectItem>
          </SelectContent>
        </Select>
      </div>
      <RegionalDistributionChart :year="yearFilter" />
    </div>
  </div>
</template>
