<script setup lang="ts">
import { computed } from "vue";
import { RotateCcw } from "lucide-vue-next";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/shared/ui/select";
import { Label } from "@/shared/ui/label";
import { Button } from "@/shared/ui/button";

const props = defineProps<{
  graphType: string;
  selectedYear: string;
  minEdgeWeight: number;
  minPercentage: number;
  participantCount: number;
  currentYear: number;
}>();

const emit = defineEmits([
  "update:graphType",
  "update:selectedYear",
  "update:minEdgeWeight",
  "update:minPercentage",
  "update:participantCount",
  "reset",
]);

const yearOptions = computed(() => {
  const years: { value: string; label: string }[] = [];
  for (let y = props.currentYear; y >= 2016; y--) {
    years.push({ value: String(y), label: String(y) });
  }
  years.push({ value: "all", label: "Все годы" });
  return years;
});

const isAllYears = computed(() => props.selectedYear === "all");
const isJointBidders = computed(() => props.graphType === "joint_bidders");
</script>

<template>
  <div class="flex flex-wrap items-end gap-4">
    <!-- Graph type -->
    <div class="space-y-1.5">
      <Label class="text-xs">Тип графа</Label>
      <Select
        :model-value="graphType"
        @update:model-value="emit('update:graphType', $event)"
      >
        <SelectTrigger class="w-[200px]">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="partnership">Партнёрство</SelectItem>
          <SelectItem value="joint_bidders">Совместные участники</SelectItem>
        </SelectContent>
      </Select>
    </div>

    <!-- Year filter -->
    <div class="space-y-1.5">
      <Label class="text-xs">Год</Label>
      <Select
        :model-value="selectedYear"
        @update:model-value="emit('update:selectedYear', $event)"
      >
        <SelectTrigger class="w-[140px]">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem
            v-for="opt in yearOptions"
            :key="opt.value"
            :value="opt.value"
          >
            {{ opt.label }}
          </SelectItem>
        </SelectContent>
      </Select>
    </div>

    <!-- Min contracts -->
    <div class="w-[200px] space-y-1.5">
      <Label class="text-xs"> Мин. контрактов: {{ minEdgeWeight }} </Label>
      <input
        type="range"
        class="h-2 w-full cursor-pointer appearance-none rounded-lg bg-muted accent-primary"
        :value="minEdgeWeight"
        :min="isAllYears ? 20 : 1"
        :max="100"
        :step="1"
        @input="
          emit(
            'update:minEdgeWeight',
            Number(($event.target as HTMLInputElement).value),
          )
        "
      />
    </div>

    <!-- Min percentage (joint bidders only) -->
    <div v-if="isJointBidders" class="w-[200px] space-y-1.5">
      <Label class="text-xs"> Мин. процент: {{ minPercentage }}% </Label>
      <input
        type="range"
        class="h-2 w-full cursor-pointer appearance-none rounded-lg bg-muted accent-primary"
        :value="minPercentage"
        :min="0"
        :max="100"
        :step="5"
        @input="
          emit(
            'update:minPercentage',
            Number(($event.target as HTMLInputElement).value),
          )
        "
      />
    </div>

    <!-- Participant count (joint bidders only) -->
    <div v-if="isJointBidders" class="space-y-1.5">
      <Label class="text-xs">Участников</Label>
      <Select
        :model-value="String(participantCount)"
        @update:model-value="emit('update:participantCount', Number($event))"
      >
        <SelectTrigger class="w-[100px]">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="2">2</SelectItem>
          <SelectItem value="3">3</SelectItem>
        </SelectContent>
      </Select>
    </div>

    <!-- Reset -->
    <Button variant="ghost" size="sm" @click="emit('reset')">
      <RotateCcw class="mr-1 h-3.5 w-3.5" />
      Сбросить
    </Button>
  </div>
</template>
