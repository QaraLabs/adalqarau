<script setup lang="ts">
import { VueQueryDevtools } from "@tanstack/vue-query-devtools";
import { watch } from "vue";
import { storeToRefs } from "pinia";
import { RouterView, useRoute, useRouter } from "vue-router";
import { DevTools } from "@/features/dev-tools";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/router/pages";
import { Toaster } from "@/shared/ui/toast";

const route = useRoute();
const router = useRouter();

const userStore = useUserStore();
const { authorized } = storeToRefs(userStore);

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
  <div class="flex h-[100svh] flex-col">
    <RouterView />
  </div>
  <Toaster />
  <DevTools />
  <VueQueryDevtools />
</template>
