<script setup lang="ts">
import { computed } from "vue";
import { LayoutDashboard } from "lucide-vue-next";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import { useUserStore } from "@/shared/stores/user";
import MyTasksSection from "./ui/MyTasksSection.vue";
import MyActivitySection from "./ui/MyActivitySection.vue";
import RecentDecisionsSection from "./ui/RecentDecisionsSection.vue";

const userStore = useUserStore();

const greeting = computed(() => {
  const hour = new Date().getHours();
  if (hour < 12) return "Доброе утро";
  if (hour < 18) return "Добрый день";
  return "Добрый вечер";
});

const userName = computed(() => {
  const name = userStore.user?.name || "";
  return name.split(" ")[0] || "Пользователь";
});
</script>

<template>
  <Page>
    <PageHeader>
      <div class="flex items-center gap-3">
        <div
          class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10"
        >
          <LayoutDashboard class="h-5 w-5 text-primary" />
        </div>
        <div>
          <PageTitle class="mb-0">{{ greeting }}, {{ userName }}</PageTitle>
          <p class="text-sm text-muted-foreground">
            Ваш рабочий стол аналитика
          </p>
        </div>
      </div>
    </PageHeader>

    <PageContent>
      <!-- Tasks and Activity sections -->
      <section class="grid gap-6 lg:grid-cols-3">
        <!-- My Tasks -->
        <div class="lg:col-span-1">
          <MyTasksSection />
        </div>

        <!-- My Activity -->
        <div class="lg:col-span-1">
          <MyActivitySection />
        </div>

        <!-- Recent Decisions -->
        <div class="lg:col-span-1">
          <RecentDecisionsSection />
        </div>
      </section>
    </PageContent>
  </Page>
</template>
