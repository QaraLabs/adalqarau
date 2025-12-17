<script setup lang="ts">
import { type Component } from "vue";
import { FileX2 } from "lucide-vue-next";

withDefaults(
  defineProps<{
    icon?: Component;
    title?: string;
    description?: string;
  }>(),
  {
    icon: () => FileX2,
    title: "Нет данных",
    description: "Данные не найдены или еще не загружены",
  },
);
</script>

<template>
  <div class="flex min-h-[300px] w-full flex-col items-center justify-center">
    <div class="relative">
      <!-- Decorative circles -->
      <div
        class="absolute -inset-8 rounded-full bg-gradient-to-br from-primary/5 to-primary/10 blur-2xl"
      />
      <div class="absolute -inset-4 rounded-full bg-primary/5" />

      <!-- Icon container -->
      <div
        class="relative flex h-20 w-20 items-center justify-center rounded-2xl bg-gradient-to-br from-secondary to-secondary/80 shadow-sm ring-1 ring-border/50"
      >
        <component :is="icon" class="h-9 w-9 text-muted-foreground/70" />
      </div>
    </div>

    <div class="mt-6 flex flex-col items-center gap-2 text-center">
      <h3 class="text-lg font-semibold text-foreground">
        {{ title }}
      </h3>
      <p class="max-w-sm text-sm text-muted-foreground">
        {{ description }}
      </p>
    </div>

    <div v-if="$slots.action" class="mt-6">
      <slot name="action" />
    </div>
  </div>
</template>
