<script setup lang="ts">
import { ref, computed } from "vue";
import * as z from "zod";
import { useForm } from "vee-validate";
import { toTypedSchema } from "@vee-validate/zod";
import { Ellipsis } from "lucide-vue-next";
import type { IndicatorStatus } from "@/shared/api";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuTrigger,
  DropdownMenuItem,
} from "@/shared/ui/dropdown-menu";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/shared/ui/dialog";
import {
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/shared/ui/form";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";

const emit = defineEmits<{
  update: [{ status: IndicatorStatus; reason?: string }];
}>();

const formSchema = toTypedSchema(
  z.object({
    reason: z
      .string()
      .min(2, "Пожалуйста, введите причину")
      .max(50, "Причина должна быть не более 50 символов"),
  }),
);

const form = useForm({
  validationSchema: formSchema,
});

const showDialog = ref(false);

const chosenStatus =
  ref<
    Extract<
      IndicatorStatus,
      | "INDICATOR_STATUS_CANCELLED"
      | "INDICATOR_STATUS_DONE"
      | "INDICATOR_STATUS_IN_PROGRESS"
      | "INDICATOR_STATUS_IN_REVIEW"
    >
  >();

const needsReason = computed(() => {
  return (
    chosenStatus.value === "INDICATOR_STATUS_DONE" ||
    chosenStatus.value === "INDICATOR_STATUS_CANCELLED"
  );
});

const onTakeInProgress = () => {
  emit("update", { status: "INDICATOR_STATUS_IN_PROGRESS", reason: "" });
};

const onReturnToReview = () => {
  emit("update", { status: "INDICATOR_STATUS_IN_REVIEW", reason: "" });
};

const onSubmit = form.handleSubmit((values) => {
  if (chosenStatus.value) {
    emit("update", { status: chosenStatus.value, reason: values.reason });
    showDialog.value = false;
  }
});
</script>

<template>
  <Dialog
    v-model:open="showDialog"
    @update:open="
      ($event) => {
        if (!$event) {
          form.handleReset();
        }
      }
    "
  >
    <DropdownMenu :modal="false">
      <DropdownMenuTrigger>
        <Button variant="secondary" size="icon">
          <Ellipsis />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent side="bottom" align="end">
        <DropdownMenuItem @click="onReturnToReview">
          Вернуть на рассмотрение
        </DropdownMenuItem>
        <DropdownMenuItem @click="onTakeInProgress">
          В работу
        </DropdownMenuItem>
        <DialogTrigger as-child>
          <DropdownMenuItem @click="chosenStatus = 'INDICATOR_STATUS_DONE'">
            Решено
          </DropdownMenuItem>
        </DialogTrigger>
        <DialogTrigger as-child>
          <DropdownMenuItem
            @click="chosenStatus = 'INDICATOR_STATUS_CANCELLED'"
          >
            Отменить
          </DropdownMenuItem>
        </DialogTrigger>
      </DropdownMenuContent>
    </DropdownMenu>

    <DialogContent class="sm:max-w-[425px]">
      <form @submit="onSubmit">
        <DialogHeader>
          <DialogTitle>Укажите причину</DialogTitle>
          <DialogDescription>
            Опишите почему вы решили изменить статус данного индикатора
          </DialogDescription>
        </DialogHeader>

        <div class="my-4">
          <FormField
            v-slot="{ componentField }"
            name="reason"
            :validate-on-blur="false"
            :validate-on-model-update="false"
          >
            <FormItem>
              <FormLabel>Причина</FormLabel>
              <FormControl>
                <!-- <Textarea v-bind="componentField" /> -->
                <Input type="text" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <DialogFooter>
          <Button type="submit"> Сохранить </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
