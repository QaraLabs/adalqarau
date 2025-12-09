<script setup lang="ts">
import { useRouter } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { watchEffect } from "vue";
import { Settings } from "lucide-vue-next";
import { api } from "@/shared/api";
import { PageWrapper } from "@/entities/page";
import { RouteName } from "@/shared/router/pages";

const router = useRouter();

const { data: health } = useQuery({
  queryKey: ["health"],
  queryFn: () => api.health(),
});

watchEffect(() => {
  if (health.value && health.value.status === "OK") {
    router.replace({ name: RouteName.Home });
  }
});
</script>

<template>
  <PageWrapper>
    <template #title>Технические работы</template>
    <div
      class="flex min-h-[60vh] flex-col items-center justify-center gap-6 py-12"
    >
      <div class="rounded-xl bg-secondary p-6">
        <Settings
          class="h-12 w-12 animate-spin text-muted-foreground"
          style="animation-duration: 3s"
        />
      </div>
      <div class="flex flex-col items-center gap-3 text-center">
        <h2 class="text-2xl font-semibold sm:text-3xl">
          Ведутся технические работы
        </h2>
        <p class="max-w-md text-muted-foreground">
          Приносим извинения за неудобства. Мы работаем над восстановлением
          сервиса и скоро вернемся.
        </p>
      </div>
    </div>
  </PageWrapper>
</template>
