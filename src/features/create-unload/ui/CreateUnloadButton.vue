<script setup lang="ts">
import { ref } from "vue";
import { useMutation } from "@tanstack/vue-query";
import {
  type UnloadIndicator,
  type UnloadPriority,
  client,
} from "@/shared/api";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import { Link } from "@/shared/ui/link";
import { RadioGroup, RadioGroupItem } from "@/shared/ui/radio-group";
import { RouteName } from "@/shared/lib/routes";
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

const tab = ref<"all-pages" | "single-page">("all-pages");

const limit = 20;

const unloadId = ref("");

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
    page?: number;
    limit?: number;
  }) => {
    const { data, error } = await client.POST("/v1/unload", {
      body: {
        priority: options.priority,
        indicator: options.indicator,
        author: options.author,
        request: {
          page: options.page,
          limit: options.limit,
          isFetchAll: options.isFetchAll,
          searchText: {
            [options.searchVariant]: options.searchText,
          },
        },
      },
    });

    if (error) {
      throw error;
    }

    return data;
  },
  onSuccess: (data) => {
    unloadId.value = data.unloadId;
  },
});
</script>

<template>
  <Dialog
    :disabled="true"
    @update:open="
      (status) => {
        if (!status && unloadId !== '') {
          unloadId = '';
        }
      }
    "
  >
    <DialogTrigger as-child>
      <Button :disabled @click="validateParams"> Запросить выгрузку </Button>
    </DialogTrigger>
    <DialogContent v-if="userStore.user">
      <DialogHeader>
        <DialogTitle>Выгрузка</DialogTitle>
        <DialogDescription>
          Подтвердите выгрузку данных из DACA.
        </DialogDescription>
      </DialogHeader>
      <template v-if="unloadId">
        Выгрузка успешно запущена. ID запроса: {{ unloadId }}
        <br />
        <Link :to="{ name: RouteName.Unloads, query: { unloadId } }" underline>
          Посмотреть статус на странице выгрузок
        </Link>
      </template>
      <template v-else>
        <template v-if="!isError">
          <template v-if="isPending"> Выгрузка запущена... </template>
          <template v-else>
            <div v-if="search" class="flex gap-x-3">
              Запрос:
              <samp> {{ searchVariant }}:{{ search }} </samp>
            </div>
            <div class="flex gap-x-3">
              Страницы:
              <RadioGroup
                v-model="tab"
                default-value="all-pages"
                class="flex gap-x-4"
              >
                <div class="flex items-center space-x-1.5">
                  <RadioGroupItem id="all-pages" value="all-pages" />
                  <Label for="all-pages">Все страницы</Label>
                </div>
                <div class="flex items-center space-x-1.5">
                  <RadioGroupItem id="single-page" value="single-page" />
                  <Label for="single-page">
                    Страница {{ page }}, лимит {{ limit }}
                  </Label>
                </div>
              </RadioGroup>
            </div>
            <DialogFooter class="sm:justify-start">
              <Button
                @click="
                  submit({
                    priority:
                      tab === 'all-pages' ? 'PRIORITY_LOW' : 'PRIORITY_HIGH',
                    indicator,
                    isFetchAll: tab === 'all-pages',
                    searchText: search,
                    searchVariant,
                    ...(tab === 'all-pages'
                      ? {}
                      : {
                          page,
                          limit,
                        }),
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
      </template>
    </DialogContent>
  </Dialog>
</template>
