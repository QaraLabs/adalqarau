<script setup lang="ts">
import { ref, computed } from "vue";
import { useMutation } from "@tanstack/vue-query";
import { User, Bell, Key, RefreshCw } from "lucide-vue-next";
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
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Label } from "@/shared/ui/label";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/shared/ui/dialog";
import { useToast } from "@/shared/ui/toast/use-toast";
import { useUserStore } from "@/shared/stores/user";
import { api } from "@/shared/api";
import ConnectedAccountsSection from "./ui/ConnectedAccountsSection.vue";

const userStore = useUserStore();
const { toast } = useToast();

const ROLE_LABELS: Record<string, string> = {
  USER_ROLE_ADMIN: "Администратор",
  USER_ROLE_USER: "Пользователь",
  USER_ROLE_VIEWER: "Просмотр",
  USER_ROLE_UNSPECIFIED: "Не указан",
};

const REGION_LABELS: Record<string, string> = {
  REGION_UNSPECIFIED: "Не определён",
  REGION_ASTANA: "г. Астана",
  REGION_ALMATY: "г. Алматы",
  REGION_SHYMKENT: "г. Шымкент",
  REGION_ABAI: "Область Абай",
  REGION_AKMOLA: "Акмолинская область",
  REGION_AKTOBE: "Актюбинская область",
  REGION_ALMATY_REGION: "Алматинская область",
  REGION_ATYRAU: "Атырауская область",
  REGION_EAST_KAZAKHSTAN: "ВКО",
  REGION_ZHAMBYL: "Жамбылская область",
  REGION_JETISU: "Жетісу",
  REGION_WEST_KAZAKHSTAN: "ЗКО",
  REGION_KARAGANDA: "Карагандинская область",
  REGION_KOSTANAY: "Костанайская область",
  REGION_KYZYLORDA: "Кызылординская область",
  REGION_MANGYSTAU: "Мангистауская область",
  REGION_PAVLODAR: "Павлодарская область",
  REGION_NORTH_KAZAKHSTAN: "СКО",
  REGION_TURKESTAN: "Туркестанская область",
  REGION_ULYTAU: "Ұлытау",
};

const userRoleLabel = computed(() => {
  const roles = userStore.user?.roles || [];
  if (roles.includes("USER_ROLE_ADMIN")) return ROLE_LABELS.USER_ROLE_ADMIN;
  if (roles.includes("USER_ROLE_USER")) return ROLE_LABELS.USER_ROLE_USER;
  if (roles.includes("USER_ROLE_VIEWER")) return ROLE_LABELS.USER_ROLE_VIEWER;
  return ROLE_LABELS.USER_ROLE_UNSPECIFIED;
});

const userRegions = computed(() => {
  const regions = userStore.user?.regions || [];
  return regions.map((r) => REGION_LABELS[r] || r).join(", ");
});

// Change password dialog
const changePasswordDialog = ref(false);
const currentPassword = ref("");
const newPassword = ref("");

const generatePassword = () => {
  const chars =
    "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*";
  let password = "";
  for (let i = 0; i < 16; i++) {
    password += chars.charAt(Math.floor(Math.random() * chars.length));
  }
  newPassword.value = password;
};

const { mutate: changePassword, isPending: isChangingPassword } = useMutation({
  mutationFn: () =>
    api.adminChangePassword(userStore.user?.username || "", newPassword.value),
  onSuccess: () => {
    toast({
      title: "Пароль изменен",
      description: "Ваш пароль успешно изменен",
    });
    changePasswordDialog.value = false;
    currentPassword.value = "";
    newPassword.value = "";
  },
  onError: (error) => {
    toast({
      title: "Ошибка изменения пароля",
      description: error.message,
      variant: "destructive",
    });
  },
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
          <div class="grid gap-6 md:grid-cols-2">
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
                  <p class="text-xs text-muted-foreground">Имя</p>
                  <p class="font-medium">{{ userStore.user.name }}</p>
                </div>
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
                <div class="rounded-lg bg-secondary/50 p-3">
                  <p class="text-xs text-muted-foreground">Доступные регионы</p>
                  <p class="text-sm">{{ userRegions }}</p>
                </div>
                <Button
                  variant="outline"
                  class="w-full"
                  @click="changePasswordDialog = true"
                >
                  <Key class="mr-2 h-4 w-4" />
                  Изменить пароль
                </Button>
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

          <!-- Change Password Dialog -->
          <Dialog v-model:open="changePasswordDialog">
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Изменить пароль</DialogTitle>
                <DialogDescription>
                  Введите новый пароль для вашего аккаунта
                </DialogDescription>
              </DialogHeader>
              <div class="grid gap-4 py-4">
                <div class="grid gap-2">
                  <Label for="new-password">Новый пароль</Label>
                  <div class="flex gap-2">
                    <Input
                      id="new-password"
                      v-model="newPassword"
                      type="text"
                      placeholder="Минимум 12 символов"
                      :disabled="isChangingPassword"
                    />
                    <Button
                      type="button"
                      variant="outline"
                      size="icon"
                      :disabled="isChangingPassword"
                      @click="generatePassword"
                    >
                      <RefreshCw class="h-4 w-4" />
                    </Button>
                  </div>
                </div>
              </div>
              <DialogFooter>
                <Button
                  variant="outline"
                  :disabled="isChangingPassword"
                  @click="changePasswordDialog = false"
                >
                  Отмена
                </Button>
                <Button
                  :disabled="isChangingPassword || newPassword.length < 12"
                  @click="changePassword()"
                >
                  {{ isChangingPassword ? "Сохранение..." : "Сохранить" }}
                </Button>
              </DialogFooter>
            </DialogContent>
          </Dialog>

          <RouterView />
        </template>
      </template>
    </PageContent>
  </Page>
</template>
