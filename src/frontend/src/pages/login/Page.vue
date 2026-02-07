<script setup lang="ts">
import { ref } from "vue";
import { useMutation } from "@tanstack/vue-query";
import {
  ShieldCheck,
  BarChart3,
  Users,
  FileSearch,
  Sun,
  Moon,
  Monitor,
} from "lucide-vue-next";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { Link } from "@/shared/ui/link";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/shared/ui/dropdown-menu";
import {
  NEWS_URL,
  SUPPORT_URL,
  TELEGRAM_BOT_URL,
  IS_PROD,
} from "@/shared/config";
import { vFocus } from "@/shared/lib/v-focus";
import { api } from "@/shared/api";
import { useUserStore } from "@/shared/stores/user";
import { useSettingsStore, type ThemeMode } from "@/shared/stores/settings";
import { useToast } from "@/shared/ui/toast/use-toast";
import { AqLogo } from "@/shared/ui/logo";

const userStore = useUserStore();
const settingsStore = useSettingsStore();

const { toast } = useToast();

const themeOptions: { value: ThemeMode; label: string; icon: typeof Sun }[] = [
  { value: "auto", label: "Системная", icon: Monitor },
  { value: "light", label: "Светлая", icon: Sun },
  { value: "dark", label: "Тёмная", icon: Moon },
];

const currentThemeIcon = () => {
  const mode = settingsStore.themeMode;
  return themeOptions.find((o) => o.value === mode)?.icon ?? Monitor;
};

const form = ref({
  username: "",
  password: "",
  rememberMe: false,
});

const { mutate: submit, isPending } = useMutation({
  mutationFn: (form: {
    username: string;
    password: string;
    rememberMe: boolean;
  }) => api.authLogin(form),
  onSuccess: (data) => {
    if (!data || !data.accessToken || !data.refreshToken || !data.user) {
      toast({
        title: "Ошибка авторизации",
        description: "Получены неполные данные от сервера. Попробуйте снова.",
        variant: "destructive",
      });
      return;
    }
    userStore.login(data.accessToken, data.refreshToken, data.user);
  },
  onError: (error) => {
    const errorMessage =
      error instanceof Error ? error.message : "Неизвестная ошибка";
    toast({
      title: "Ошибка входа",
      description: errorMessage || "Проверьте правильность введенных данных",
      variant: "destructive",
    });
  },
});

const features = [
  {
    icon: ShieldCheck,
    title: "Выявление аномалий",
    description: "Автоматический анализ подозрительных закупок и договоров",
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
</script>

<template>
  <div class="flex h-screen w-full overflow-hidden">
    <!-- Left Side - Intro/Welcome (2/3) -->
    <div
      class="hidden w-2/3 flex-col justify-center bg-gradient-to-br from-primary/5 via-primary/10 to-primary/5 p-12 lg:flex"
    >
      <div class="mx-auto max-w-xl">
        <div class="mb-4 flex items-center gap-6">
          <AqLogo :size="96" />
          <h1 class="text-6xl font-bold tracking-tight">AdalQarau</h1>
        </div>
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
      class="relative flex w-full flex-col items-center justify-between p-8 lg:w-1/3 lg:border-l"
    >
      <!-- Theme Switcher (only on production, dev uses DevTools) -->
      <DropdownMenu v-if="IS_PROD">
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon" class="absolute top-4 right-4">
            <component :is="currentThemeIcon()" class="h-5 w-5" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem
            v-for="option in themeOptions"
            :key="option.value"
            class="gap-2"
            @click="settingsStore.setTheme(option.value)"
          >
            <component :is="option.icon" class="h-4 w-4" />
            {{ option.label }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <div class="flex-1" />

      <div class="w-full max-w-sm">
        <!-- Mobile header -->
        <div class="mb-8 flex flex-col items-center lg:hidden">
          <AqLogo :size="48" class="mb-2" />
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
              <div class="flex items-center gap-2">
                <input
                  id="remember-me"
                  v-model="form.rememberMe"
                  type="checkbox"
                  class="h-4 w-4 rounded border-gray-300 text-primary focus:ring-2 focus:ring-primary focus:ring-offset-0"
                  :disabled="isPending"
                />
                <Label
                  for="remember-me"
                  class="text-sm leading-none font-normal peer-disabled:cursor-not-allowed peer-disabled:opacity-70"
                >
                  Запомнить меня (1 неделя)
                </Label>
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
