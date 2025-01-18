<script setup lang="ts">
import { useRoute } from "vue-router";
import { ThemeSwitcher } from "@/features/theme-switcher";
import { Link } from "@/shared/ui/link";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/lib/routes";
import { Icon } from "@/shared/ui/icon";
import { Button } from "@/shared/ui/button";

const route = useRoute();

const userStore = useUserStore();
</script>

<template>
  <header
    class="top-0 z-[20] flex h-16 w-full flex-none justify-center bg-background shadow-sm"
    :class="{ sticky: !route.meta.unstickyHeader }"
  >
    <div class="container flex h-full w-full items-center justify-between">
      <div class="inline-flex w-1/2 items-center justify-between">
        <Link :to="{ name: RouteName.Home }"> DACA </Link>
      </div>
      <div class="flex-shrink-1 justify-end gap-2 lg:flex">
        <ThemeSwitcher />
        <Button variant="secondary" size="icon" @click="userStore.logout()">
          <Icon class="h-6 w-6" name="logout" />
        </Button>
      </div>
    </div>
  </header>
</template>
