<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { type UnloadIndicator, api } from "@/shared/api";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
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
import { Label } from "@/shared/ui/label";
import { RadioGroup, RadioGroupItem } from "@/shared/ui/radio-group";
import { useUserStore } from "@/shared/stores/user";
import { useRoles } from "@/shared/lib/use-roles";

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
const { canExport } = useRoles();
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
const tab = ref<"current-page" | "extended">("current-page");
const pageSize = 20;
const maxPages = 200;
const selectedPages = ref(10);

const clampPages = () => {
  if (selectedPages.value < 1) selectedPages.value = 1;
  if (selectedPages.value > maxPages) selectedPages.value = maxPages;
};

const exportRecordCount = computed(() => selectedPages.value * pageSize);

const {
  mutate: submit,
  isPending,
  isError,
  reset,
} = useMutation({
  mutationFn: async (options: {
    author: string;
    indicator: UnloadIndicator;
    searchText: string;
    searchVariant: string;
    page: number;
    limit: number;
  }) => {
    return api.createUnload({
      priority: "PRIORITY_HIGH",
      indicator: options.indicator,
      author: options.author,
      request: {
        page: options.page,
        limit: options.limit,
        isFetchAll: false,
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
  <Dialog v-if="canExport" v-model:open="isOpen">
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
          <div class="flex flex-col gap-y-3">
            <div class="flex gap-x-3">
              Страницы:
              <RadioGroup
                v-model="tab"
                default-value="current-page"
                class="flex gap-x-4"
              >
                <div class="flex items-center space-x-1.5">
                  <RadioGroupItem id="current-page" value="current-page" />
                  <Label for="current-page">
                    Текущая страница ({{ page }})
                  </Label>
                </div>
                <div class="flex items-center space-x-1.5">
                  <RadioGroupItem id="extended" value="extended" />
                  <Label for="extended">Расширенная</Label>
                </div>
              </RadioGroup>
            </div>
            <div v-if="tab === 'extended'" class="flex items-center gap-x-3">
              <Label for="pages-count"
                >Кол-во страниц (макс. {{ maxPages }}):</Label
              >
              <Input
                id="pages-count"
                v-model.number="selectedPages"
                type="number"
                :min="1"
                :max="maxPages"
                class="w-20"
                @blur="clampPages"
              />
              <span class="text-sm text-muted-foreground">
                ({{ exportRecordCount }} записей)
              </span>
            </div>
          </div>
          <DialogFooter class="sm:justify-start">
            <Button
              @click="
                submit({
                  indicator,
                  searchText: search,
                  searchVariant,
                  page: tab === 'current-page' ? page : 1,
                  limit:
                    tab === 'current-page'
                      ? pageSize
                      : selectedPages * pageSize,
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
