<script setup lang="ts">
import { ref } from "vue";
import { useMutation } from "@tanstack/vue-query";
import { Footer } from "@/widgets/footer";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { vFocus } from "@/shared/lib/helpers";
import { useApi } from "@/shared/lib/use-api";
import { useUserStore } from "@/shared/stores/user";
import { useToast } from "@/shared/ui/toast/use-toast";

const userStore = useUserStore();

const { toast } = useToast();

const form = ref({
  login: "",
  password: "",
});

const { login } = useApi();

const { mutate: submit, isPending } = useMutation({
  mutationFn: async (data: { login: string; password: string }) =>
    login(data.login, data.password),
  onSuccess: (data) => {
    userStore.login(data.accessToken, data.refreshToken, {
      login: form.value.login,
    });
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
      <form @submit.prevent="submit(form)">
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
                :disabled="isPending"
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
  <Footer />
</template>
