<script setup lang="ts">
import { computed } from "vue";
import { Filter, ExternalLink } from "lucide-vue-next";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/shared/ui/dialog";
import { Button } from "@/shared/ui/button";
import { Badge } from "@/shared/ui/badge";

export interface GraphNodeData {
  id: string;
  name: string;
  nodeType: string;
  value: number;
  regionId?: number;
  customerContracts: number;
  supplierContracts: number;
  uniquePartners: number;
}

const props = defineProps<{
  open: boolean;
  node: GraphNodeData | null;
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
  filterToCompany: [bin: string];
}>();

const nodeTypeBadge = computed(() => {
  if (!props.node) return { label: "", variant: "outline" as const };
  switch (props.node.nodeType) {
    case "customer":
      return { label: "Заказчик", variant: "default" as const };
    case "supplier":
      return { label: "Поставщик", variant: "secondary" as const };
    default:
      return { label: "Заказчик/Поставщик", variant: "outline" as const };
  }
});
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="max-w-md">
      <DialogHeader>
        <DialogTitle class="text-base">
          {{ node?.name || node?.id }}
        </DialogTitle>
      </DialogHeader>

      <div v-if="node" class="space-y-4">
        <!-- BIN and type -->
        <div class="flex items-center gap-2">
          <code class="rounded bg-muted px-2 py-0.5 text-sm">
            {{ node.id }}
          </code>
          <Badge :variant="nodeTypeBadge.variant">
            {{ nodeTypeBadge.label }}
          </Badge>
        </div>

        <!-- Stats -->
        <div class="grid grid-cols-2 gap-3">
          <div class="rounded-lg border p-3">
            <div class="text-2xl font-bold">
              {{ node.customerContracts }}
            </div>
            <div class="text-xs text-muted-foreground">
              Контракты (заказчик)
            </div>
          </div>
          <div class="rounded-lg border p-3">
            <div class="text-2xl font-bold">
              {{ node.supplierContracts }}
            </div>
            <div class="text-xs text-muted-foreground">
              Контракты (поставщик)
            </div>
          </div>
          <div class="rounded-lg border p-3">
            <div class="text-2xl font-bold">
              {{ node.uniquePartners }}
            </div>
            <div class="text-xs text-muted-foreground">
              Уникальных партнёров
            </div>
          </div>
          <div class="rounded-lg border p-3">
            <div class="text-2xl font-bold">
              {{ node.value }}
            </div>
            <div class="text-xs text-muted-foreground">Всего контрактов</div>
          </div>
        </div>

        <!-- Actions -->
        <div class="flex gap-2">
          <Button
            variant="outline"
            size="sm"
            class="flex-1"
            @click="emit('filterToCompany', node.id)"
          >
            <Filter class="mr-1.5 h-3.5 w-3.5" />
            Показать связи
          </Button>
          <Button
            variant="outline"
            size="sm"
            class="flex-1"
            as="a"
            :href="`/indicators/COMPANY_INDICATORS?bin=${node.id}`"
            target="_blank"
          >
            <ExternalLink class="mr-1.5 h-3.5 w-3.5" />
            Профиль компании
          </Button>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>
