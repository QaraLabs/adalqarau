<script setup lang="ts">
import { computed } from "vue";
import { Input } from "@/shared/ui/input";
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
  <div class="flex items-center gap-3">
    <div class="flex flex-col">
      <template v-for="(label, value, index) in SEARCH_VARIANTS" :key="value">
        <button
          type="button"
          :data-state="variant === value ? 'on' : 'off'"
          :class="[
            'inline-flex h-9 items-center justify-start border border-input bg-transparent px-4 text-sm font-medium shadow-xs transition-colors',
            'hover:bg-accent hover:text-accent-foreground',
            'data-[state=on]:bg-accent data-[state=on]:text-accent-foreground',
            'focus-visible:ring-ring/50 focus-visible:ring-[3px] outline-none',
            index === 0 && 'rounded-t-md',
            index === Object.keys(SEARCH_VARIANTS).length - 1 && 'rounded-b-md',
            index !== 0 && 'border-t-0',
          ]"
          @click="variant = value"
        >
          {{ label }}
        </button>
      </template>
    </div>
    <Input
      v-model.lazy="model"
      type="text"
      :placeholder="`Поиск по ${selectedVariant}...`"
      class="h-9 w-full min-w-40 md:w-64"
    />
  </div>
</template>
