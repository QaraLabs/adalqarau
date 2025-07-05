<script setup lang="ts">
import { ref } from "vue";
import { useMutation } from "@tanstack/vue-query";
import { Footer } from "@/widgets/footer";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { vFocus } from "@/shared/lib/v-focus";
import { client } from "@/shared/api";
import { useUserStore } from "@/shared/stores/user";
import { useToast } from "@/shared/ui/toast/use-toast";

const userStore = useUserStore();

const { toast } = useToast();

const form = ref({
  username: "",
  password: "",
});

const { mutate: submit, isPending } = useMutation({
  mutationFn: async (form: { username: string; password: string }) => {
    const { data, error } = await client.POST("/v1/auth/login", {
      body: form,
    });

    if (error) {
      throw error;
    }

    return data;
  },

  onSuccess: (data) => {
    userStore.login(data.accessToken, data.refreshToken, {
      name: data.name,
      username: data.username,
      roles: data.roles,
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
  <Footer />
</template>
