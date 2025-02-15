<script setup lang="ts">
import { watch, watchEffect, onMounted } from "vue";
import { storeToRefs } from "pinia";
import { RouterView, useRoute, useRouter } from "vue-router";
import { useUserStore } from "@/shared/stores/user";
import { useAppStore } from "@/shared/stores/app";
import { RouteName } from "@/shared/lib/routes";
import { useAnalytics } from "@/shared/lib/use-analytics";
import Toaster from "@/shared/ui/toast/Toaster.vue";

const appStore = useAppStore();
const { theme } = storeToRefs(appStore);

watchEffect(() => {
  document.documentElement.setAttribute("data-theme", theme.value);
});

const route = useRoute();
const router = useRouter();

const { posthog } = useAnalytics();

const userStore = useUserStore();
const { authorized } = storeToRefs(userStore);

onMounted(() => {
  if (userStore.authorized && userStore.user) {
    posthog.identify(userStore.user.login, {
      name: userStore.user.login,
    });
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
  <div class="flex h-[100svh] flex-col">
    <RouterView />
  </div>
  <Toaster />
</template>
