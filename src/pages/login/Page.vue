<script setup lang="ts">
import { ref } from "vue";
import { useMutation } from "@tanstack/vue-query";
import {
  Settings,
  ShieldCheck,
  BarChart3,
  Users,
  FileSearch,
} from "lucide-vue-next";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { Link } from "@/shared/ui/link";
import { NEWS_URL, SUPPORT_URL, TELEGRAM_BOT_URL } from "@/shared/config";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/shared/ui/dropdown-menu";
import { vFocus } from "@/shared/lib/v-focus";
import { api } from "@/shared/api";
import { useUserStore } from "@/shared/stores/user";
import { useSettingsStore } from "@/shared/stores/settings";
import { useToast } from "@/shared/ui/toast/use-toast";

const userStore = useUserStore();
const settingsStore = useSettingsStore();

const { toast } = useToast();

const form = ref({
  username: "",
  password: "",
});

const { mutate: submit, isPending } = useMutation({
  mutationFn: (form: { username: string; password: string }) =>
    api.authLogin(form),
  onSuccess: (data) => {
    userStore.login(data.accessToken, data.refreshToken, data.user);
  },
  onError: () => {
    toast({
      title: "Неправильный логин или пароль",
      description: "Пожалуйста проверьте правильность введенных вами данных",
    });
  },
});

const features = [
  {
    icon: ShieldCheck,
    title: "Выявление аномалий",
    description: "Автоматический анализ подозрительных закупок и контрактов",
  },
  {
    icon: BarChart3,
    title: "Аналитика данных",
    description: "Детальная статистика и отчеты по тендерным процедурам",
  },
  {
    icon: Users,
    title: "Мониторинг участников",
    description: "Отслеживание связей между заказчиками и поставщиками",
  },
  {
    icon: FileSearch,
    title: "Индикаторы риска",
    description: "Система оценки рисков на основе множества факторов",
  },
];

// Show environment switcher only on test environment (not on prod login page)
const isTestEnvironment = settingsStore.environment === "test";
</script>

<template>
  <div class="flex h-screen w-full overflow-hidden">
    <!-- Environment Switcher - Top Right (only on test environment) -->
    <div v-if="isTestEnvironment" class="fixed top-4 right-4 z-50">
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon">
            <Settings class="h-5 w-5" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuLabel>Окружение</DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem
            :class="{ 'bg-accent': !isTestEnvironment }"
            @click="isTestEnvironment && settingsStore.toggleEnvironment()"
          >
            <span
              class="mr-2 h-2 w-2 rounded-full"
              :class="!isTestEnvironment ? 'bg-green-500' : 'bg-transparent'"
            />
            Продакшн
          </DropdownMenuItem>
          <DropdownMenuItem
            :class="{ 'bg-accent': isTestEnvironment }"
            @click="!isTestEnvironment && settingsStore.toggleEnvironment()"
          >
            <span
              class="mr-2 h-2 w-2 rounded-full"
              :class="isTestEnvironment ? 'bg-yellow-500' : 'bg-transparent'"
            />
            Тестовый
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>

    <!-- Left Side - Intro/Welcome (2/3) -->
    <div
      class="hidden w-2/3 flex-col justify-center bg-gradient-to-br from-primary/5 via-primary/10 to-primary/5 p-12 lg:flex"
    >
      <div class="mx-auto max-w-xl">
        <h1 class="mb-4 text-6xl font-bold tracking-tight">AdalQarau</h1>
        <p class="mb-12 text-2xl text-muted-foreground">
          Умная система по анализу тендерных закупок
        </p>

        <div class="grid gap-6">
          <div
            v-for="feature in features"
            :key="feature.title"
            class="flex items-start gap-4"
          >
            <div
              class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary/10"
            >
              <component :is="feature.icon" class="h-5 w-5 text-primary" />
            </div>
            <div>
              <h3 class="font-semibold">{{ feature.title }}</h3>
              <p class="text-sm text-muted-foreground">
                {{ feature.description }}
              </p>
            </div>
          </div>
        </div>

        <p class="mt-12 text-sm text-muted-foreground">
          Данная система защищена авторскими правами
        </p>
      </div>
    </div>

    <!-- Right Side - Login Form (1/3) -->
    <div
      class="flex w-full flex-col items-center justify-between p-8 lg:w-1/3 lg:border-l"
    >
      <div class="flex-1" />

      <div class="w-full max-w-sm">
        <!-- Mobile header -->
        <div class="mb-8 text-center lg:hidden">
          <h1 class="text-4xl font-bold">AdalQarau</h1>
          <p class="mt-2 text-muted-foreground">
            Умная система по анализу тендерных закупок
          </p>
        </div>

        <!-- Desktop header -->
        <div class="mb-8 hidden lg:block">
          <h2 class="text-2xl font-semibold">Вход в систему</h2>
          <p class="mt-1 text-sm text-muted-foreground">
            Введите данные для авторизации
          </p>
        </div>

        <form @submit.prevent="submit(form)">
          <div class="grid gap-5">
            <div class="grid gap-3">
              <div class="grid gap-1.5">
                <Label for="name">Логин</Label>
                <Input
                  id="name"
                  v-model="form.username"
                  v-focus
                  placeholder="Введите логин"
                  type="text"
                  autocomplete="username"
                  auto-capitalize="none"
                  auto-correct="off"
                  :disabled="isPending"
                  required
                />
              </div>
              <div class="grid gap-1.5">
                <Label for="password">Пароль</Label>
                <Input
                  id="password"
                  v-model="form.password"
                  placeholder="•••••••••"
                  type="password"
                  auto-capitalize="none"
                  auto-correct="off"
                  :disabled="isPending"
                  required
                />
              </div>
            </div>
            <Button :disabled="isPending" class="w-full">
              {{ isPending ? "Вход..." : "Войти" }}
            </Button>
          </div>
        </form>

        <p class="mt-8 text-center text-xs text-muted-foreground">
          При возникновении проблем обратитесь к администратору системы
        </p>
      </div>

      <div class="flex-1" />

      <!-- Footer -->
      <div class="w-full max-w-sm border-t pt-6">
        <ul class="flex flex-wrap justify-center gap-x-5 gap-y-2">
          <li class="text-sm underline underline-offset-4">
            <Link :to="NEWS_URL">Новости</Link>
          </li>
          <li class="text-sm underline underline-offset-4">
            <Link :to="SUPPORT_URL">Поддержка</Link>
          </li>
          <li class="text-sm underline underline-offset-4">
            <Link :to="TELEGRAM_BOT_URL">Telegram Бот</Link>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>
