<script setup lang="ts">
import { computed } from "vue";
import { Percent } from "lucide-vue-next";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/shared/ui/dialog";
import { Button } from "@/shared/ui/button";
import { formatPercent } from "@/shared/lib/formatters";

interface Participant {
  bin: string;
  name: string;
}

const props = defineProps<{
  jointTenderCount: number;
  participant1: Participant;
  participant2: Participant;
  participant1Percentage: number;
  participant2Percentage: number;
  participant3?: Participant;
  participant4?: Participant;
  participant3Percentage?: number;
  participant4Percentage?: number;
}>();

const participants = computed(() => {
  const list: { bin: string; name: string; percentage: number | null }[] = [
    {
      ...props.participant1,
      percentage: props.participant1Percentage,
    },
    {
      ...props.participant2,
      percentage: props.participant2Percentage,
    },
  ];
  if (props.participant3) {
    list.push({
      ...props.participant3,
      percentage: props.participant3Percentage ?? null,
    });
  }
  if (props.participant4) {
    list.push({
      ...props.participant4,
      percentage: props.participant4Percentage ?? null,
    });
  }
  return list;
});
</script>

<template>
  <Dialog>
    <DialogTrigger as-child>
      <Button variant="secondary" size="icon">
        <Percent class="h-4 w-4" />
      </Button>
    </DialogTrigger>
    <DialogContent class="sm:max-w-[480px]">
      <DialogHeader>
        <DialogTitle>Процент совместного участия</DialogTitle>
        <DialogDescription>
          Совместных конкурсов: {{ jointTenderCount }}
        </DialogDescription>
      </DialogHeader>
      <div class="grid gap-3 py-4">
        <div
          v-for="(p, idx) in participants"
          :key="p.bin"
          class="flex items-center justify-between rounded-lg border p-3"
        >
          <div class="flex flex-col">
            <span class="text-sm font-medium">{{ p.name }}</span>
            <span class="text-xs text-muted-foreground">{{ p.bin }}</span>
          </div>
          <div class="text-right">
            <template v-if="p.percentage != null">
              <span class="text-lg font-semibold">
                {{ formatPercent(p.percentage) }}
              </span>
              <span class="block text-xs text-muted-foreground">
                от всех конкурсов
              </span>
            </template>
            <template v-else>
              <span class="text-sm text-muted-foreground"
                >Участник {{ idx + 1 }}</span
              >
            </template>
          </div>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>
