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
  <div class="flex w-full min-w-0 flex-wrap items-center gap-2">
    <div
      class="inline-flex w-full overflow-hidden rounded-md border border-input bg-background/30 sm:w-auto"
    >
      <template v-for="(label, value, index) in SEARCH_VARIANTS" :key="value">
        <button
          type="button"
          :data-state="variant === value ? 'on' : 'off'"
          :class="[
            'inline-flex h-9 flex-1 items-center justify-center px-3 text-sm font-medium transition-colors sm:flex-none',
            'hover:bg-accent hover:text-accent-foreground',
            'data-[state=on]:bg-accent data-[state=on]:text-accent-foreground',
            'outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50',
            index !== Object.keys(SEARCH_VARIANTS).length - 1 &&
              'border-r border-input',
          ]"
          @click="variant = value"
        >
          <span class="truncate">{{ label }}</span>
        </button>
      </template>
    </div>

    <Input
      v-model.lazy="model"
      type="text"
      :placeholder="`Поиск по ${selectedVariant}...`"
      class="h-9 w-full min-w-40 flex-1 sm:w-[280px] lg:w-[340px]"
    />
  </div>
</template>
