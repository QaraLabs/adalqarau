<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ChevronRight, Home } from "lucide-vue-next";
import { RouteName } from "@/shared/router/pages";
import { INDICATOR_LABEL } from "@/shared/lib/bindings";
import type { Indicator } from "@/shared/api";

const route = useRoute();
const router = useRouter();

const currentLabel = computed(() => {
  const currentRoute = route.matched[route.matched.length - 1];
  if (!currentRoute || currentRoute.name === RouteName.Home) return null;

  const breadcrumb = route.meta.breadcrumb as string | undefined;
  if (!breadcrumb) return null;

  if (route.name === RouteName.Indicator && route.params.indicator) {
    const indicator = route.params.indicator as string;
    const indicatorLabel = INDICATOR_LABEL[indicator as Indicator];
    if (indicatorLabel) return indicatorLabel;
  }

  return breadcrumb;
});

function goHome() {
  router.push({ name: RouteName.Home });
}
</script>

<template>
  <nav
    v-if="currentLabel"
    aria-label="breadcrumb"
    class="flex items-center gap-1.5 text-sm text-muted-foreground"
  >
    <button
      class="flex items-center gap-1 transition-colors hover:text-foreground"
      @click="goHome"
    >
      <Home class="size-3.5" />
      <span>Главная</span>
    </button>
    <ChevronRight class="size-3.5" />
    <span class="font-medium text-foreground">{{ currentLabel }}</span>
  </nav>
</template>
