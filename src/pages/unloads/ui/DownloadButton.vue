<script setup lang="ts">
import { useMutation } from "@tanstack/vue-query";
import { Button } from "@/shared/ui/button";
import { useApi } from "@/shared/lib/use-api";
import { useToast } from "@/shared/ui/toast/use-toast";

const props = defineProps<{
  unloadId: string;
}>();

const { getUnload } = useApi();

const { toast } = useToast();

const { mutate: download, isPending: isDownloading } = useMutation({
  mutationFn: async (unloadId: string) => getUnload(unloadId),
  mutationKey: [props.unloadId],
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
  <Button variant="link" @click="download(unloadId)" :disabled="isDownloading">
    Скачать
  </Button>
</template>
