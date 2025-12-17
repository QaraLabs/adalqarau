<script setup lang="ts">
import { useUserStore } from "@/shared/stores/user";
import ConnectTelegram from "./ConnectTelegram.vue";

const userStore = useUserStore();
</script>

<template>
  <div v-if="userStore.user" class="space-y-3">
    <ConnectTelegram
      :telegram-connected="userStore.user.telegramConnected ?? false"
    />
  </div>
</template>
