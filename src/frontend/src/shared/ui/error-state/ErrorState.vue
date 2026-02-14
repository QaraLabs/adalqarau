<script setup lang="ts">
import { type Component } from "vue";
import { AlertTriangle } from "lucide-vue-next";
import { Button } from "@/shared/ui/button";

withDefaults(
  defineProps<{
    icon?: Component;
    title?: string;
    description?: string;
    retryLabel?: string;
  }>(),
  {
    icon: () => AlertTriangle,
    title: "Произошла ошибка",
    description: "Не удалось загрузить данные",
    retryLabel: "Повторить",
  },
);

defineEmits<{
  retry: [];
}>();
</script>

<template>
  <div class="flex min-h-[300px] w-full flex-col items-center justify-center">
    <div class="relative">
      <div
        class="absolute -inset-8 rounded-full bg-gradient-to-br from-destructive/5 to-destructive/10 blur-2xl"
      />
      <div class="absolute -inset-4 rounded-full bg-destructive/5" />

      <div
        class="relative flex h-20 w-20 items-center justify-center rounded-2xl bg-gradient-to-br from-secondary to-secondary/80 shadow-sm ring-1 ring-border/50"
      >
        <component :is="icon" class="h-9 w-9 text-destructive/70" />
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

    <div class="mt-6">
      <Button variant="outline" @click="$emit('retry')">
        {{ retryLabel }}
      </Button>
    </div>
  </div>
</template>
