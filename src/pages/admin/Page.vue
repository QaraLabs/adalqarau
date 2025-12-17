<script setup lang="ts">
import { ref, computed } from "vue";
import { useMutation } from "@tanstack/vue-query";
import { RefreshCw } from "lucide-vue-next";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/shared/ui/card";
import { Toggle } from "@/shared/ui/toggle";
import { useToast } from "@/shared/ui/toast/use-toast";
import { useUserStore } from "@/shared/stores/user";
import { useRouter } from "vue-router";
import { RouteName } from "@/shared/router/pages";
import { api } from "@/shared/api";

const router = useRouter();
const userStore = useUserStore();
const { toast } = useToast();

const isAdmin = computed(() =>
  userStore.user?.roles.includes("USER_ROLE_ADMIN"),
);

if (!isAdmin.value) {
  router.replace({ name: RouteName.Home });
}

const REGIONS = [
  { value: "REGION_ASTANA", label: "г. Астана" },
  { value: "REGION_ALMATY", label: "г. Алматы" },
  { value: "REGION_SHYMKENT", label: "г. Шымкент" },
  { value: "REGION_ABAI", label: "Область Абай" },
  { value: "REGION_AKMOLA", label: "Акмолинская область" },
  { value: "REGION_AKTOBE", label: "Актюбинская область" },
  { value: "REGION_ALMATY_REGION", label: "Алматинская область" },
  { value: "REGION_ATYRAU", label: "Атырауская область" },
  { value: "REGION_EAST_KAZAKHSTAN", label: "ВКО" },
  { value: "REGION_ZHAMBYL", label: "Жамбылская область" },
  { value: "REGION_JETISU", label: "Жетісу" },
  { value: "REGION_WEST_KAZAKHSTAN", label: "ЗКО" },
  { value: "REGION_KARAGANDA", label: "Карагандинская область" },
  { value: "REGION_KOSTANAY", label: "Костанайская область" },
  { value: "REGION_KYZYLORDA", label: "Кызылординская область" },
  { value: "REGION_MANGYSTAU", label: "Мангистауская область" },
  { value: "REGION_PAVLODAR", label: "Павлодарская область" },
  { value: "REGION_NORTH_KAZAKHSTAN", label: "СКО" },
  { value: "REGION_TURKESTAN", label: "Туркестанская область" },
  { value: "REGION_ULYTAU", label: "Ұлытау" },
] as const;

type Region = (typeof REGIONS)[number]["value"];

const form = ref({
  name: "",
  username: "",
  password: "",
});

const selectedRegions = ref<Region[]>([]);

const generatePassword = () => {
  const chars =
    "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*";
  let password = "";
  for (let i = 0; i < 16; i++) {
    password += chars.charAt(Math.floor(Math.random() * chars.length));
  }
  form.value.password = password;
};

const toggleRegion = (region: Region) => {
  const index = selectedRegions.value.indexOf(region);
  if (index === -1) {
    selectedRegions.value.push(region);
  } else {
    selectedRegions.value.splice(index, 1);
  }
};

const selectAllRegions = () => {
  selectedRegions.value = REGIONS.map((r) => r.value);
};

const clearRegions = () => {
  selectedRegions.value = [];
};

const { mutate: register, isPending } = useMutation({
  mutationFn: () =>
    api.authRegister({
      name: form.value.name,
      username: form.value.username,
      password: form.value.password,
      regions: selectedRegions.value,
      roles: ["USER_ROLE_USER"],
    }),
  onSuccess: () => {
    toast({
      title: "Пользователь создан",
      description: `Пользователь ${form.value.username} успешно зарегистрирован`,
    });
    form.value = { name: "", username: "", password: "" };
    selectedRegions.value = [];
  },
  onError: (error) => {
    toast({
      title: "Ошибка регистрации",
      description: error.message,
      variant: "destructive",
    });
  },
});

const canSubmit = computed(() => {
  return (
    form.value.name.trim() &&
    form.value.username.trim() &&
    form.value.password.length >= 8 &&
    selectedRegions.value.length > 0
  );
});
</script>

<template>
  <Page v-if="isAdmin">
    <PageHeader>
      <PageTitle>Админ панель</PageTitle>
    </PageHeader>
    <PageContent>
      <Card class="max-w-2xl">
        <CardHeader>
          <CardTitle>Регистрация пользователя</CardTitle>
          <CardDescription>
            Создайте нового пользователя системы
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form class="space-y-6" @submit.prevent="register()">
            <div class="grid gap-4">
              <div class="grid gap-2">
                <Label for="name">Имя</Label>
                <Input
                  id="name"
                  v-model="form.name"
                  placeholder="Полное имя пользователя"
                  :disabled="isPending"
                  required
                />
              </div>

              <div class="grid gap-2">
                <Label for="username">Логин</Label>
                <Input
                  id="username"
                  v-model="form.username"
                  placeholder="Логин для входа"
                  :disabled="isPending"
                  required
                />
              </div>

              <div class="grid gap-2">
                <Label for="password">Пароль</Label>
                <div class="flex gap-2">
                  <Input
                    id="password"
                    v-model="form.password"
                    type="text"
                    placeholder="Минимум 8 символов"
                    :disabled="isPending"
                    required
                  />
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    :disabled="isPending"
                    @click="generatePassword"
                  >
                    <RefreshCw class="h-4 w-4" />
                  </Button>
                </div>
              </div>

              <div class="grid gap-2">
                <div class="flex items-center justify-between">
                  <Label>Регионы</Label>
                  <div class="flex gap-2">
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      :disabled="isPending"
                      @click="selectAllRegions"
                    >
                      Выбрать все
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      :disabled="isPending"
                      @click="clearRegions"
                    >
                      Очистить
                    </Button>
                  </div>
                </div>
                <div class="flex flex-wrap gap-2">
                  <Toggle
                    v-for="region in REGIONS"
                    :key="region.value"
                    :pressed="selectedRegions.includes(region.value)"
                    :disabled="isPending"
                    size="sm"
                    @click="toggleRegion(region.value)"
                  >
                    {{ region.label }}
                  </Toggle>
                </div>
              </div>
            </div>

            <Button
              type="submit"
              :disabled="isPending || !canSubmit"
              class="w-full"
            >
              {{ isPending ? "Создание..." : "Создать пользователя" }}
            </Button>
          </form>
        </CardContent>
      </Card>
    </PageContent>
  </Page>
</template>
