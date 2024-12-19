<script setup lang="ts">
import { ref } from "vue";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { createAsyncProcess, vFocus } from "@/shared/lib/helpers";
import { useUserStore } from "@/shared/stores/user";
import { useToast } from "@/shared/ui/toast/use-toast";

const userStore = useUserStore();
const { toast } = useToast();

const form = ref({
  login: "",
  password: "",
});

const {
  run: submit,
  loading,
  error,
} = createAsyncProcess(async () => {
  const response = await fetch(`https://daca-api.romanv.dev/v1/auth/login`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      username: form.value.login,
      password: form.value.password,
    }),
  });

  if (!response.ok) {
    if (error) {
      toast({
        title: "Неправильный логин или пароль",
        description: "Пожалуйста проверьте правильность введенных вами данных",
      });
      throw error;
    }
    const errorData = await response.json();
    throw new Error(errorData.message || "Login failed");
  }

  const { accessToken, refreshToken } = await response.json();

  userStore.login(accessToken, refreshToken, {
    login: form.value.login,
  });
});
</script>

<template>
  <div class="flex h-screen w-full items-center justify-center">
    <div class="w-full max-w-sm p-6">
      <form @submit.prevent="submit">
        <div class="grid gap-5">
          <div class="grid gap-3">
            <div class="grid gap-1.5">
              <Label for="name">Логин</Label>
              <Input
                v-focus
                v-model="form.login"
                placeholder="Логин"
                id="name"
                type="text"
                autocomplete="username"
                auto-capitalize="none"
                auto-correct="off"
                :disabled="loading"
                required
              />
            </div>
            <div class="grid gap-1.5">
              <Label for="password">Пароль</Label>
              <Input
                v-model="form.password"
                placeholder="•••••••••"
                id="password"
                type="password"
                auto-capitalize="none"
                auto-correct="off"
                :disabled="loading"
                required
              />
            </div>
          </div>
          <Button variant="outline" :disabled="loading"> Sign In </Button>
        </div>
      </form>
    </div>
  </div>
</template>
