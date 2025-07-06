<script setup lang="ts">
import { ThemeSwitcher } from "@/features/theme-switcher";
import { NEWS_URL, SUPPORT_URL, TELEGRAM_BOT_URL } from "@/shared/config";
import { Link } from "@/shared/ui/link";
import ClientVersion from "./ClientVersion.vue";
</script>

<template>
  <footer
    class="container flex items-center justify-between gap-x-4 gap-y-3 border-t py-6"
  >
    <div class="flex flex-col gap-4">
      <ul class="flex flex-wrap items-center gap-x-5 gap-y-2">
        <li class="text-sm font-stretch-75% underline underline-offset-4">
          <Link :to="NEWS_URL"> Новости </Link>
        </li>
        <li class="text-sm font-stretch-75% underline underline-offset-4">
          <Link :to="SUPPORT_URL"> Поддержка </Link>
        </li>
        <li class="text-sm font-stretch-75% underline underline-offset-4">
          <Link :to="TELEGRAM_BOT_URL"> Telegram Бот </Link>
        </li>
      </ul>
      <div class="flex flex-wrap gap-2">
        <ClientVersion class="text-xs text-muted-foreground" />
      </div>
      <ThemeSwitcher />
    </div>
  </footer>
</template>
