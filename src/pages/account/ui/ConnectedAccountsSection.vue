<script setup lang="ts">
import { useUserStore } from "@/shared/stores/user";
import SectionLayout from "./SectionLayout.vue";
import ConnectTelegram from "./ConnectTelegram.vue";

const userStore = useUserStore();
</script>

<template>
  <SectionLayout v-if="userStore.user" class="md:max-w-sm">
    <template #title> Подключенные аккаунты </template>
    <template #description>
      Подключите аккаунты для получения уведомлений
    </template>
    <ConnectTelegram
      :telegram-connected="userStore.user.telegramConnected ?? false"
    />
  </SectionLayout>
</template>
