<script setup lang="ts">
import { watchEffect } from "vue";
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { Button } from "@/shared/ui/button";
import { useApi } from "@/shared/lib/use-api";
import { useToast } from "@/shared/ui/toast/use-toast";

const props = defineProps<{
  unloadId: string;
}>();

const { getUnload } = useApi();

const { toast } = useToast();

const { data, refetch, isFetching, isError } = useQuery({
  queryFn: async () => getUnload(props.unloadId),
  queryKey: ["download", props.unloadId],
  enabled: false,
});

const download = async () => {
  await refetch();

  if (data.value) {
    window.open(data.value.url, "_blank");
  }

  if (isError.value) {
    toast({
      title: "Не удалось скачать выгрузку",
      description: "Пожалуйста, попробуйте позже",
    });
  }
};
</script>

<template>
  <Button variant="link" @click="download" :disabled="isFetching">
    Скачать
  </Button>
</template>
