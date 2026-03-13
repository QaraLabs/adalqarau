<script setup lang="ts">
import { useMutation } from "@tanstack/vue-query";
import { Button } from "@/shared/ui/button";
import { api } from "@/shared/api";
import { useToast } from "@/shared/ui/toast/use-toast";

const props = defineProps<{
  unloadId: string;
}>();

const { toast } = useToast();

const { mutate: download, isPending: isDownloading } = useMutation({
  mutationFn: () => api.downloadUnload({ unload_id: props.unloadId }),
  onSuccess: (data) => {
    const newWindow = window.open(data.url, "_blank", "noopener,noreferrer");
    if (newWindow) {
      newWindow.opener = null;
    }
  },
  onError: () => {
    toast({
      title: "Не удалось скачать выгрузку",
      description: "Пожалуйста, попробуйте позже",
    });
  },
});
</script>

<template>
  <Button variant="link" :disabled="isDownloading" @click="download()">
    Скачать
  </Button>
</template>
