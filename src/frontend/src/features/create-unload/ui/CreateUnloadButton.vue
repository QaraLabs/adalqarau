<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { type UnloadIndicator, type UnloadPriority, api } from "@/shared/api";
import { Button } from "@/shared/ui/button";
import { RouteName } from "@/shared/router/pages";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/shared/ui/dialog";
import { useUserStore } from "@/shared/stores/user";

const props = defineProps<{
  disabled: boolean;
  page: number;
  sort: string;
  search: string;
  searchVariant: string;
  year?: string;
  indicator: UnloadIndicator;
}>();

const emit = defineEmits<{
  reset: [];
}>();

const userStore = useUserStore();
const router = useRouter();
const queryClient = useQueryClient();

const validateParams = (event: MouseEvent | KeyboardEvent) => {
  if (props.sort || props.year) {
    const isConfirmed = window.confirm(
      "Сортировка и год не могут быть применены. Необходимо сбросить их для выгрузки. Продолжить?",
    );

    if (isConfirmed) {
      emit("reset");
    }

    event.stopPropagation();

    return;
  }
};

const isOpen = ref(false);

const {
  mutate: submit,
  isPending,
  isError,
  reset,
} = useMutation({
  mutationFn: async (options: {
    author: string;
    priority: UnloadPriority;
    indicator: UnloadIndicator;
    isFetchAll: boolean;
    searchText: string;
    searchVariant: string;
  }) => {
    return api.createUnload({
      priority: options.priority,
      indicator: options.indicator,
      author: options.author,
      request: {
        isFetchAll: options.isFetchAll,
        searchText: {
          [options.searchVariant]: options.searchText,
        },
      },
    });
  },
  onSuccess: async (data) => {
    isOpen.value = false;
    await queryClient.invalidateQueries({
      queryKey: ["private", "unloads-bundle"],
    });
    router.push({
      name: RouteName.Unloads,
      query: { unloadId: data.unloadId },
    });
  },
});
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogTrigger as-child>
      <Button :disabled @click="validateParams"> Запросить выгрузку </Button>
    </DialogTrigger>
    <DialogContent v-if="userStore.user">
      <DialogHeader>
        <DialogTitle>Выгрузка</DialogTitle>
        <DialogDescription> Подтвердите выгрузку данных </DialogDescription>
      </DialogHeader>
      <template v-if="!isError">
        <template v-if="isPending"> Выгрузка запущена... </template>
        <template v-else>
          <div v-if="search" class="flex gap-x-3">
            Запрос:
            <samp> {{ searchVariant }}:{{ search }} </samp>
          </div>
          <div class="flex gap-x-3">
            Страницы:
            <span>Все страницы</span>
          </div>
          <DialogFooter class="sm:justify-start">
            <Button
              @click="
                submit({
                  priority: 'PRIORITY_LOW',
                  indicator,
                  isFetchAll: true,
                  searchText: search,
                  searchVariant,
                  author: userStore.user.username,
                })
              "
            >
              Подтвердить
            </Button>
          </DialogFooter>
        </template>
      </template>
      <template v-else>
        Произошла ошибка при выгрузке. Попробуйте еще раз.
        <Button @click="reset">Попробовать еще раз</Button>
      </template>
    </DialogContent>
  </Dialog>
</template>
