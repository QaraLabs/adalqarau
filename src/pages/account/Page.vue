<script setup lang="ts">
import { computed } from "vue";
import { User, Shield, Bell } from "lucide-vue-next";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/shared/ui/card";
import { Skeleton } from "@/shared/ui/skeleton";
import { Badge } from "@/shared/ui/badge";
import { useUserStore } from "@/shared/stores/user";
import ConnectedAccountsSection from "./ui/ConnectedAccountsSection.vue";

const userStore = useUserStore();

const ROLE_LABELS: Record<string, string> = {
  USER_ROLE_ADMIN: "Администратор",
  USER_ROLE_USER: "Пользователь",
  USER_ROLE_VIEWER: "Просмотр",
  USER_ROLE_UNSPECIFIED: "Не указан",
};

const userRoleLabel = computed(() => {
  const roles = userStore.user?.roles || [];
  if (roles.includes("USER_ROLE_ADMIN")) return ROLE_LABELS.USER_ROLE_ADMIN;
  if (roles.includes("USER_ROLE_USER")) return ROLE_LABELS.USER_ROLE_USER;
  if (roles.includes("USER_ROLE_VIEWER")) return ROLE_LABELS.USER_ROLE_VIEWER;
  return ROLE_LABELS.USER_ROLE_UNSPECIFIED;
});
</script>

<template>
  <Page>
    <PageHeader>
      <PageTitle>Аккаунт</PageTitle>
    </PageHeader>
    <PageContent>
      <!-- Error state -->
      <template v-if="userStore.error">
        <div
          class="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-destructive"
        >
          {{ userStore.error }}
        </div>
      </template>

      <template v-else>
        <!-- Loading state -->
        <template v-if="userStore.isPending">
          <div class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
            <Card v-for="i in 3" :key="i" class="animate-pulse">
              <CardHeader>
                <Skeleton class="h-5 w-32" />
                <Skeleton class="h-4 w-48" />
              </CardHeader>
              <CardContent>
                <div class="space-y-3">
                  <Skeleton class="h-12 w-full rounded-lg" />
                  <Skeleton class="h-12 w-full rounded-lg" />
                </div>
              </CardContent>
            </Card>
          </div>
        </template>

        <!-- Content -->
        <template v-else-if="userStore.user">
          <div class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
            <!-- Profile Card -->
            <Card>
              <CardHeader>
                <div class="flex items-center gap-3">
                  <div
                    class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10"
                  >
                    <User class="h-5 w-5 text-primary" />
                  </div>
                  <div>
                    <CardTitle class="text-lg">Профиль</CardTitle>
                    <CardDescription>Основная информация</CardDescription>
                  </div>
                </div>
              </CardHeader>
              <CardContent class="space-y-4">
                <div class="rounded-lg bg-secondary/50 p-3">
                  <p class="text-xs text-muted-foreground">Логин</p>
                  <p class="font-medium">{{ userStore.user.username }}</p>
                </div>
                <div class="rounded-lg bg-secondary/50 p-3">
                  <p class="text-xs text-muted-foreground">Роль</p>
                  <Badge variant="outline" class="mt-1">
                    {{ userRoleLabel }}
                  </Badge>
                </div>
              </CardContent>
            </Card>

            <!-- Security Card -->
            <Card>
              <CardHeader>
                <div class="flex items-center gap-3">
                  <div
                    class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10"
                  >
                    <Shield class="h-5 w-5 text-primary" />
                  </div>
                  <div>
                    <CardTitle class="text-lg">Безопасность</CardTitle>
                    <CardDescription>Настройки доступа</CardDescription>
                  </div>
                </div>
              </CardHeader>
              <CardContent class="space-y-4">
                <div class="rounded-lg bg-secondary/50 p-3">
                  <p class="text-xs text-muted-foreground">Доступные регионы</p>
                  <p class="font-medium">
                    {{ userStore.user.regions?.length || 0 }} регионов
                  </p>
                </div>
                <div class="rounded-lg bg-secondary/50 p-3">
                  <p class="text-xs text-muted-foreground">Статус аккаунта</p>
                  <div class="mt-1 flex items-center gap-2">
                    <span class="relative flex h-2 w-2">
                      <span
                        class="absolute inline-flex h-full w-full animate-ping rounded-full bg-green-400 opacity-75"
                      />
                      <span
                        class="relative inline-flex h-2 w-2 rounded-full bg-green-500"
                      />
                    </span>
                    <span class="text-sm text-green-600 dark:text-green-400"
                      >Активен</span
                    >
                  </div>
                </div>
              </CardContent>
            </Card>

            <!-- Notifications Card -->
            <Card>
              <CardHeader>
                <div class="flex items-center gap-3">
                  <div
                    class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10"
                  >
                    <Bell class="h-5 w-5 text-primary" />
                  </div>
                  <div>
                    <CardTitle class="text-lg">Уведомления</CardTitle>
                    <CardDescription>Подключенные каналы</CardDescription>
                  </div>
                </div>
              </CardHeader>
              <CardContent>
                <ConnectedAccountsSection />
              </CardContent>
            </Card>
          </div>

          <RouterView />
        </template>
      </template>
    </PageContent>
  </Page>
</template>
