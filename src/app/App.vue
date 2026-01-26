<script setup lang="ts">
import { watchEffect } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { VueQueryDevtools } from "@tanstack/vue-query-devtools";
import { watch } from "vue";
import { storeToRefs } from "pinia";
import { RouterView, useRoute, useRouter } from "vue-router";
import { DevTools } from "@/features/dev-tools";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/router/pages";
import { Toaster } from "@/shared/ui/toast";
import { api } from "@/shared/api";
import LoginPageSkeleton from "@/pages/login/PageSkeleton.vue";

/**
 * Validates that a redirect path is safe (internal only).
 * Prevents open redirect vulnerabilities.
 */
function isSafeRedirect(path: string): boolean {
  if (!path || typeof path !== "string") return false;
  if (!path.startsWith("/")) return false;
  if (path.startsWith("//")) return false;
  if (path.includes("://")) return false;
  return true;
}

const route = useRoute();
const router = useRouter();

const userStore = useUserStore();
const { authorized, isValidating } = storeToRefs(userStore);

const { data: health, isFetched } = useQuery({
  queryKey: ["health"],
  queryFn: () => api.health(),
});

watchEffect(() => {
  // Only show maintenance if status is explicitly DOWN
  // Allow UP, OK, Unavailable (degraded but functional), DEGRADED
  if (health.value && health.value.status === "DOWN") {
    router.replace({ name: RouteName.Maintenance });
  }
  if (isFetched.value && !health.value?.status) {
    router.replace({ name: RouteName.Maintenance });
  }
});

watch(authorized, async (now, was) => {
  if (was && !now && route.meta.auth === "required") {
    const nextPath = isSafeRedirect(route.fullPath)
      ? route.fullPath
      : undefined;
    await router.push({
      name: RouteName.Login,
      query: nextPath ? { next: nextPath } : undefined,
    });
  }

  if (!was && now && route.meta.auth === "forbidden") {
    const redirectTo = route.query.next as string;

    if (redirectTo && isSafeRedirect(redirectTo)) {
      await router.push(redirectTo);
      return;
    }

    await router.push({ name: RouteName.Home });
  }
});
</script>

<template>
  <LoginPageSkeleton v-if="isValidating" />
  <RouterView v-else />
  <Toaster />
  <DevTools />
  <VueQueryDevtools />
</template>
