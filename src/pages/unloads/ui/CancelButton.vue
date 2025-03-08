<script setup lang="ts">
import { useMutation } from "@tanstack/vue-query";
import { Button } from "@/shared/ui/button";
import { client } from "@/shared/api";
import { useToast } from "@/shared/ui/toast/use-toast";

const props = defineProps<{
  unloadId: string;
}>();

const emit = defineEmits<{
  refetch: [];
}>();

const { toast } = useToast();

const { mutate: cancel, isPending: isCancelling } = useMutation({
  mutationFn: async (unloadId: string) => {
    const { data, error } = await client.POST("/v1/unload/{unloadId}/cancel", {
      params: {
        path: { unloadId },
      },
      body: { unloadId },
    });

    if (error) {
      throw error;
    }

    return data;
  },
  onSuccess: () => {
    emit("refetch");
  },
  onError: () => {
    toast({
      title: "Не удалось отменить выгрузку",
      description: "Пожалуйста, попробуйте позже",
    });
  },
});
</script>

<template>
  <Button
    variant="link"
    @click="cancel(props.unloadId)"
    :disabled="isCancelling"
  >
    Отменить
  </Button>
</template>
