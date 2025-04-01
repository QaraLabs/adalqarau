<script setup lang="ts">
import { FileClock } from "lucide-vue-next";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/shared/ui/dialog";
import { Button } from "@/shared/ui/button";
import { Link } from "@/shared/ui/link";
import { createContractURL } from "@/shared/lib/use-goszakup";
import ContractDiffContent from "./ContractDiffContent.vue";

const props = defineProps<{
  id: string;
}>();
</script>

<template>
  <!-- <div class="flex items-center gap-2"> -->
  <Dialog>
    <DialogTrigger as-child>
      <!-- <button class="text-muted-foreground">
          <FileClock class="h-5 w-5" />
        </button> -->
      <!-- <slot></slot> -->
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
          <ContractDiffContent :id />
        </div>
      </div>
    </DialogContent>
  </Dialog>
  <!-- </div> -->
</template>
