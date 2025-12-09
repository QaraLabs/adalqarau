<script setup lang="ts">
import { computed } from "vue";
import { Input } from "@/shared/ui/input";
import { ToggleGroup, ToggleGroupItem } from "@/shared/ui/toggle-group";
import type { SortOptions } from "@/shared/api";

const model = defineModel<string>({ required: true });

const variant = defineModel<string>("searchVariant", { required: true });

const SEARCH_VARIANTS: Record<SortOptions, string> = {
  id: "ID",
  customer: "Заказчик",
  supplier: "Исполнитель",
} as const;

const selectedVariant = computed(() => {
  return SEARCH_VARIANTS[variant.value as keyof typeof SEARCH_VARIANTS];
});
</script>

<template>
  <ToggleGroup
    type="single"
    variant="outline"
    :model-value="variant"
    @update:model-value="
      (val) => {
        if (val && typeof val === 'string') {
          variant = val;
        }
      }
    "
  >
    <template v-for="(label, value) in SEARCH_VARIANTS" :key="value">
      <ToggleGroupItem :value="value" class="min-w-28">
        {{ label }}
      </ToggleGroupItem>
    </template>
  </ToggleGroup>
  <Input
    v-model.lazy="model"
    type="text"
    :placeholder="`Поиск по ${selectedVariant}...`"
    class="w-64"
  />
</template>
