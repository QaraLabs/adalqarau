<script setup lang="ts">
import { ref } from "vue";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { createAsyncProcess, vFocus } from "@/shared/lib/helpers";
import { useUserStore } from "@/shared/stores/user";

const userStore = useUserStore();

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

  if (error) {
    const errorData = await response.json();
    throw new Error(errorData.message || "Login failed");
  }

  const { token } = await response.json();

  userStore.login(token, {
    login: form.value.login,
    password: form.value.password,
  });
});
</script>

<template>
  <div class="flex h-full w-full flex-col items-center justify-between">
    <form @submit.prevent="submit">
      <div class="grid gap-5">
        <div class="grid gap-3">
          <div class="grid gap-1.5">
            <Label for="name">Username</Label>
            <Input
              v-focus
              v-model="form.login"
              placeholder="Login"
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
            <Label for="password">Password</Label>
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
</template>
