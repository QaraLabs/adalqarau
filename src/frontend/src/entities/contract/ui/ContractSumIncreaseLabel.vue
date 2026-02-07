<script setup lang="ts">
import { FileClock } from "lucide-vue-next";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/shared/ui/dialog";
import { Button } from "@/shared/ui/button";
import ContractSumIncreaseContent from "./ContractSumIncreaseContent.vue";

defineProps<{
  id: string;
}>();
</script>

<template>
  <Dialog>
    <DialogTrigger as-child>
      <Button variant="secondary" size="icon">
        <FileClock class="h-5 w-5" />
      </Button>
    </DialogTrigger>
    <DialogContent
      class="max-h-[90dvh] grid-rows-[auto_minmax(0,1fr)_auto] p-0 sm:max-w-[520px]"
    >
      <DialogHeader class="p-6 pb-0">
        <DialogTitle>Договор #{{ id }}</DialogTitle>
        <DialogDescription> История изменений договора </DialogDescription>
      </DialogHeader>
      <div class="grid gap-4 overflow-y-auto px-6 py-4">
        <div class="h-full">
          <ContractSumIncreaseContent :id />
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>
