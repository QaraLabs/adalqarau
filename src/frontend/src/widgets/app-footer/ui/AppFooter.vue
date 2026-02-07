<script setup lang="ts">
import { Newspaper, HelpCircle, Send, BookOpen } from "lucide-vue-next";
import { ThemeSwitcher } from "@/features/theme-switcher";
import { NEWS_URL, SUPPORT_URL, TELEGRAM_BOT_URL } from "@/shared/config";
import { Link } from "@/shared/ui/link";
import { RouteName } from "@/shared/router/pages";
import ClientVersion from "./ClientVersion.vue";
</script>

<template>
  <footer class="border-t bg-card/30 py-6">
    <div class="container flex flex-wrap items-center justify-between gap-4">
      <!-- Links -->
      <nav class="flex flex-wrap items-center gap-1">
        <Link
          :to="{ name: RouteName.Faq }"
          class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
        >
          <BookOpen class="h-4 w-4" />
          <span>Справка</span>
        </Link>
        <Link
          :to="NEWS_URL"
          class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
        >
          <Newspaper class="h-4 w-4" />
          <span>Новости</span>
        </Link>
        <Link
          :to="SUPPORT_URL"
          class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
        >
          <HelpCircle class="h-4 w-4" />
          <span>Поддержка</span>
        </Link>
        <Link
          :to="TELEGRAM_BOT_URL"
          class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
        >
          <Send class="h-4 w-4" />
          <span>Telegram</span>
        </Link>
      </nav>

      <!-- Right side -->
      <div class="flex items-center gap-4">
        <ClientVersion class="text-xs text-muted-foreground" />
        <div class="h-4 w-px bg-border" />
        <ThemeSwitcher />
      </div>
    </div>
  </footer>
</template>
