<script setup lang="ts">
import { Settings } from "lucide-vue-next";
import { useSettingsStore } from "@/shared/stores/settings";
import { useUserStore } from "@/shared/stores/user";
import { Button } from "@/shared/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/shared/ui/dropdown-menu";
import { computed } from "vue";

const settingsStore = useSettingsStore();
const userStore = useUserStore();

const isAdmin = computed(
  () => userStore.user?.roles.includes("USER_ROLE_ADMIN") ?? false,
);

// Show switcher on test environment always, or on prod only for admins
const showSwitcher = computed(
  () => settingsStore.environment === "test" || isAdmin.value,
);
</script>

<template>
  <DropdownMenu v-if="showSwitcher">
    <DropdownMenuTrigger as-child>
      <Button variant="ghost" size="icon">
        <Settings class="h-5 w-5" />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end">
      <DropdownMenuLabel>Окружение</DropdownMenuLabel>
      <DropdownMenuSeparator />
      <DropdownMenuItem
        :class="{ 'bg-accent': settingsStore.environment === 'prod' }"
        @click="
          settingsStore.environment !== 'prod' &&
          settingsStore.toggleEnvironment()
        "
      >
        <span
          class="mr-2 h-2 w-2 rounded-full"
          :class="
            settingsStore.environment === 'prod'
              ? 'bg-green-500'
              : 'bg-transparent'
          "
        />
        Продакшн
      </DropdownMenuItem>
      <DropdownMenuItem
        :class="{ 'bg-accent': settingsStore.environment === 'test' }"
        @click="
          settingsStore.environment !== 'test' &&
          settingsStore.toggleEnvironment()
        "
      >
        <span
          class="mr-2 h-2 w-2 rounded-full"
          :class="
            settingsStore.environment === 'test'
              ? 'bg-yellow-500'
              : 'bg-transparent'
          "
        />
        Тестовый
      </DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
