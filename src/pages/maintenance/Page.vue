<script setup lang="ts">
import { useRouter } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { watchEffect } from "vue";
import { Wrench, RefreshCw } from "lucide-vue-next";
import { Button } from "@/shared/ui/button";
import { api } from "@/shared/api";
import { RouteName } from "@/shared/router/pages";

const router = useRouter();

const {
  data: health,
  refetch,
  isFetching,
} = useQuery({
  queryKey: ["health"],
  queryFn: () => api.health(),
  refetchInterval: 10000,
});

watchEffect(() => {
  // Redirect back home if status is not DOWN
  if (health.value && health.value.status !== "DOWN") {
    router.replace({ name: RouteName.Home });
  }
});
</script>

<template>
  <div
    class="flex min-h-screen w-full flex-col items-center justify-center bg-gradient-to-b from-background via-background to-secondary/20 px-4"
  >
    <!-- Decorative background elements -->
    <div class="pointer-events-none absolute inset-0 overflow-hidden">
      <div
        class="absolute top-1/3 left-1/3 h-72 w-72 -translate-x-1/2 -translate-y-1/2 rounded-full bg-primary/5 blur-3xl"
      />
      <div
        class="absolute right-1/3 bottom-1/3 h-80 w-80 translate-x-1/2 translate-y-1/2 rounded-full bg-primary/3 blur-3xl"
      />
    </div>

    <div class="relative z-10 flex flex-col items-center">
      <!-- Animated illustration -->
      <div class="relative mb-8">
        <div
          class="absolute -inset-8 rounded-full bg-gradient-to-br from-primary/10 to-transparent blur-2xl"
        />

        <!-- Animated rings -->
        <div
          class="absolute -inset-4 animate-ping rounded-full bg-primary/5"
          style="animation-duration: 3s"
        />
        <div
          class="absolute -inset-2 animate-pulse rounded-full bg-primary/10"
          style="animation-duration: 2s"
        />

        <div
          class="relative flex h-28 w-28 items-center justify-center rounded-3xl bg-gradient-to-br from-secondary to-secondary/60 shadow-lg ring-1 ring-border/50"
        >
          <Wrench
            class="h-12 w-12 animate-[wiggle_1s_ease-in-out_infinite] text-muted-foreground/70"
          />
        </div>
      </div>

      <!-- Text content -->
      <div class="flex flex-col items-center gap-4 text-center">
        <h1 class="text-2xl font-semibold sm:text-3xl">
          Ведутся технические работы
        </h1>
        <p class="max-w-md text-muted-foreground">
          Приносим извинения за временные неудобства. Наша команда работает над
          восстановлением сервиса. Страница автоматически обновится, когда
          система станет доступна.
        </p>

        <!-- Status indicator -->
        <div
          class="mt-2 flex items-center gap-2 rounded-full bg-secondary px-4 py-2 text-sm"
        >
          <span class="relative flex h-2 w-2">
            <span
              class="absolute inline-flex h-full w-full animate-ping rounded-full bg-amber-400 opacity-75"
            />
            <span
              class="relative inline-flex h-2 w-2 rounded-full bg-amber-500"
            />
          </span>
          <span class="text-muted-foreground">Проверка статуса...</span>
        </div>
      </div>

      <!-- Retry button -->
      <Button
        variant="outline"
        size="lg"
        class="mt-8 gap-2"
        :disabled="isFetching"
        @click="() => refetch()"
      >
        <RefreshCw class="h-4 w-4" :class="{ 'animate-spin': isFetching }" />
        Проверить сейчас
      </Button>
    </div>
  </div>
</template>

<style>
@keyframes wiggle {
  0%,
  100% {
    transform: rotate(-3deg);
  }
  50% {
    transform: rotate(3deg);
  }
}
</style>
