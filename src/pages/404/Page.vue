<script setup lang="ts">
import { ArrowLeft, Search } from "lucide-vue-next";
import { Button } from "@/shared/ui/button";
import { RouteName } from "@/shared/router/pages";
</script>

<template>
  <div
    class="flex min-h-screen w-full flex-col items-center justify-center bg-gradient-to-b from-background via-background to-secondary/20 px-4"
  >
    <!-- Decorative background elements -->
    <div class="pointer-events-none absolute inset-0 overflow-hidden">
      <div
        class="absolute top-1/4 left-1/4 h-64 w-64 -translate-x-1/2 -translate-y-1/2 rounded-full bg-primary/5 blur-3xl"
      />
      <div
        class="absolute right-1/4 bottom-1/4 h-96 w-96 translate-x-1/2 translate-y-1/2 rounded-full bg-primary/3 blur-3xl"
      />
    </div>

    <div class="relative z-10 flex flex-col items-center">
      <!-- Animated illustration -->
      <div class="relative mb-8">
        <div
          class="absolute -inset-6 rounded-full bg-gradient-to-br from-primary/10 to-transparent blur-2xl"
        />
        <div
          class="relative flex h-32 w-32 items-center justify-center rounded-3xl bg-gradient-to-br from-secondary to-secondary/60 shadow-lg ring-1 ring-border/50"
        >
          <Search
            class="h-14 w-14 text-muted-foreground/60"
            stroke-width="1.5"
          />
        </div>
        <!-- Floating badge -->
        <div
          class="absolute -top-2 -right-2 flex h-10 w-10 items-center justify-center rounded-full bg-destructive/10 text-lg font-bold text-destructive ring-4 ring-background"
        >
          ?
        </div>
      </div>

      <!-- Text content -->
      <div class="flex flex-col items-center text-center">
        <span
          class="mb-2 text-8xl font-black tracking-tighter text-foreground/10 sm:text-9xl"
        >
          404
        </span>
        <h1 class="-mt-4 text-2xl font-semibold sm:text-3xl">
          Страница не найдена
        </h1>
        <p class="mt-3 max-w-md text-muted-foreground">
          К сожалению, запрашиваемая страница не существует или была перемещена.
          Проверьте правильность URL или вернитесь на главную.
        </p>
      </div>

      <!-- Action button -->
      <RouterLink :to="{ name: RouteName.Home }" class="mt-8">
        <Button size="lg" class="gap-2 px-6">
          <ArrowLeft class="h-4 w-4" />
          Вернуться на главную
        </Button>
      </RouterLink>
    </div>
  </div>
</template>
