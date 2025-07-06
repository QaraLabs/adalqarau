<script setup lang="ts">
import { ref } from "vue";
import { useQueryClient, useMutation } from "@tanstack/vue-query";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/shared/ui/dialog";
import { useToast } from "@/shared/ui/toast";
import { client } from "@/shared/api";
import ConnectLayout from "./ConnectLayout.vue";

defineProps<{
  telegramConnected: boolean;
}>();

const TELEGRAM_BOT_URL = "https://t.me/daca_info_bot";

const otp = ref<string>("");
const showOtpModal = ref(false);

const connect = () => {
  setTimeout(() => {
    window.open(`${TELEGRAM_BOT_URL}?start=connect`, "_blank");
  }, 1000);
};

const { toast } = useToast();

const queryClient = useQueryClient();

const { mutate: verifyOtp, isPending: verifying } = useMutation({
  mutationFn: async (code: string) => {
    const { data, error } = await client.POST("/v1/telegram/auth/connect", {
      body: {
        code,
      },
    });

    if (error) {
      throw error;
    }

    return data;
  },
  onSuccess: (data) => {
    showOtpModal.value = false;
    otp.value = "";

    queryClient.setQueryData(
      ["private", "user"],
      (old: Record<string, unknown>) => {
        return {
          ...old,
          telegramConnected: !!data.success,
        };
      },
    );

    toast({
      title: "Telegram подключен",
    });
  },
  onError: (error) => {
    toast({
      title: error.message,
    });
  },
});
</script>

<template>
  <ConnectLayout>
    <template #title> Telegram </template>
    <template #icon>
      <svg
        xmlns="http://www.w3.org/2000/svg"
        xmlns:xlink="http://www.w3.org/1999/xlink"
        aria-hidden="true"
        role="img"
        width="1em"
        height="1em"
        viewBox="0 0 256 256"
        class="iconify iconify--logos size-8"
      >
        <defs>
          <linearGradient id="iconifyVue0" x1="50%" x2="50%" y1="0%" y2="100%">
            <stop offset="0%" stop-color="#2AABEE"></stop>
            <stop offset="100%" stop-color="#229ED9"></stop>
          </linearGradient>
        </defs>
        <path
          fill="url(#iconifyVue0)"
          d="M128 0C94.06 0 61.48 13.494 37.5 37.49A128.04 128.04 0 0 0 0 128c0 33.934 13.5 66.514 37.5 90.51C61.48 242.506 94.06 256 128 256s66.52-13.494 90.5-37.49c24-23.996 37.5-56.576 37.5-90.51s-13.5-66.514-37.5-90.51C194.52 13.494 161.94 0 128 0"
        ></path>
        <path
          fill="#FFF"
          d="M57.94 126.648q55.98-24.384 74.64-32.152c35.56-14.786 42.94-17.354 47.76-17.441c1.06-.017 3.42.245 4.96 1.49c1.28 1.05 1.64 2.47 1.82 3.467c.16.996.38 3.266.2 5.038c-1.92 20.24-10.26 69.356-14.5 92.026c-1.78 9.592-5.32 12.808-8.74 13.122c-7.44.684-13.08-4.912-20.28-9.63c-11.26-7.386-17.62-11.982-28.56-19.188c-12.64-8.328-4.44-12.906 2.76-20.386c1.88-1.958 34.64-31.748 35.26-34.45c.08-.338.16-1.598-.6-2.262c-.74-.666-1.84-.438-2.64-.258c-1.14.256-19.12 12.152-54 35.686c-5.1 3.508-9.72 5.218-13.88 5.128c-4.56-.098-13.36-2.584-19.9-4.708c-8-2.606-14.38-3.984-13.82-8.41c.28-2.304 3.46-4.662 9.52-7.072"
        ></path>
      </svg>
    </template>
    <Dialog v-model:open="showOtpModal">
      <DialogTrigger as-child>
        <Button
          size="sm"
          :variant="telegramConnected ? 'outline' : 'default'"
          @click="connect"
        >
          {{ telegramConnected ? "Поменять" : "Подключить" }}
        </Button>
      </DialogTrigger>
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Введите OTP</DialogTitle>
          <DialogDescription>
            Он был отправлен на ваш Telegram
          </DialogDescription>
        </DialogHeader>

        <form @submit.prevent="verifyOtp(otp)">
          <div class="flex max-w-sm items-center gap-2">
            <Input
              v-model="otp"
              :disabled="verifying"
              placeholder="Telegram OTP"
            />
            <Button type="submit" :disabled="verifying">
              {{ verifying ? "Проверяем..." : "Проверить" }}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  </ConnectLayout>
</template>
