<script setup lang="ts">
import { ref } from "vue";
import { useMutation } from "@tanstack/vue-query";
import { AppFooter } from "@/widgets/app-footer";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { vFocus } from "@/shared/lib/v-focus";
import { api } from "@/shared/api";
import { useUserStore } from "@/shared/stores/user";
import { useToast } from "@/shared/ui/toast/use-toast";

const userStore = useUserStore();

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
</script>

<template>
  <div class="flex h-screen w-full items-center justify-center">
    <div class="w-full max-w-sm p-6">
      <div class="mb-8 text-center">
        <h1 class="text-2xl font-bold">AdalQarau</h1>
        <p class="text-sm text-muted-foreground">
          Умная система по анализу тендерных закупок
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
                placeholder="Логин"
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
          <Button variant="outline" :disabled="isPending"> Sign In </Button>
        </div>
      </form>
    </div>
  </div>
  <AppFooter />
</template>
