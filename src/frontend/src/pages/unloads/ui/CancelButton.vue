<script setup lang="ts">
import { useMutation } from "@tanstack/vue-query";
import { Button } from "@/shared/ui/button";
import { api } from "@/shared/api";
import { useToast } from "@/shared/ui/toast/use-toast";

const props = defineProps<{
  unloadId: string;
}>();

const emit = defineEmits<{
  refetch: [];
}>();

const { toast } = useToast();

const { mutate: cancel, isPending: isCancelling } = useMutation({
  mutationFn: (unloadId: string) => api.cancelUnload({ unload_id: unloadId }),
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
    :disabled="isCancelling"
    @click="cancel(props.unloadId)"
  >
    Отменить
  </Button>
</template>
