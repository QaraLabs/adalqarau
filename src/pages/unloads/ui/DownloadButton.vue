<script setup lang="ts">
import { useMutation } from "@tanstack/vue-query";
import { Button } from "@/shared/ui/button";
import { client } from "@/shared/api";
import { useToast } from "@/shared/ui/toast/use-toast";

const props = defineProps<{
  unloadId: string;
}>();

const { toast } = useToast();

const { mutate: download, isPending: isDownloading } = useMutation({
  mutationFn: async () => {
    const { data, error } = await client.GET("/v1/unload/download/{unloadId}", {
      params: {
        path: { unloadId: props.unloadId },
      },
    });

    if (error) {
      throw error;
    }

    return data;
  },
  onSuccess: (data) => {
    window.open(data.url, "_blank");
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
