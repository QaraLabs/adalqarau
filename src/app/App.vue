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

const route = useRoute();
const router = useRouter();

const userStore = useUserStore();
const { authorized, isValidating } = storeToRefs(userStore);

const { data: health } = useQuery({
  queryKey: ["health"],
  queryFn: () => api.health(),
});

watchEffect(() => {
  if (health.value && health.value.status !== "OK") {
    router.replace({ name: RouteName.Maintenance });
  }
});

watch(authorized, async (now, was) => {
  if (was && !now && route.meta.auth === "required") {
    await router.push({
      name: RouteName.Login,
      query: { next: route.fullPath },
    });
  }

  if (!was && now && route.meta.auth === "forbidden") {
    const redirectTo = route.query.next as string;

    if (redirectTo) {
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
