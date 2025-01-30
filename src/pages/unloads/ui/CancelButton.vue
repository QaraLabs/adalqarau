<script setup lang="ts">
import { useMutation } from "@tanstack/vue-query";
import { Button } from "@/shared/ui/button";
import { useApi } from "@/shared/lib/use-api";
import { useToast } from "@/shared/ui/toast/use-toast";

const props = defineProps<{
  unloadId: string;
}>();

const emit = defineEmits<{
  refetch: [];
}>();

const { cancelUnload } = useApi();

const { toast } = useToast();

const { mutate: cancel, isPending: isCancelling } = useMutation({
  mutationFn: async (unloadId: string) => cancelUnload(unloadId),
  mutationKey: [props.unloadId],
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
