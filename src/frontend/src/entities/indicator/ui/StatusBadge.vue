<script setup lang="ts">
import { computed } from "vue";
import type { IndicatorStatus } from "@/shared/api";
import { Badge } from "@/shared/ui/badge";
import {
  HoverCard,
  HoverCardContent,
  HoverCardTrigger,
} from "@/shared/ui/hover-card";
import { INDICATOR_STATUS_LABEL } from "@/shared/lib/bindings";

const props = defineProps<{
  status: IndicatorStatus;
  reason?: string;
  assignedToName?: string;
}>();

const label = computed(() => INDICATOR_STATUS_LABEL[props.status] ?? "");

const variant = computed(() => {
  switch (props.status) {
    case "INDICATOR_STATUS_IN_PROGRESS":
      return "default";
    case "INDICATOR_STATUS_DONE":
      return "secondary";
    case "INDICATOR_STATUS_CANCELLED":
      return "destructive";
    default:
      return "outline";
  }
});

const assignedLabel = computed(() => {
  switch (props.status) {
    case "INDICATOR_STATUS_IN_PROGRESS":
      return "Взял в работу";
    case "INDICATOR_STATUS_DONE":
      return "Решил";
    case "INDICATOR_STATUS_CANCELLED":
      return "Отклонил";
    default:
      return "";
  }
});

const hasDetails = computed(() => {
  return (
    props.status !== "INDICATOR_STATUS_IN_REVIEW" &&
    props.status !== "INDICATOR_STATUS_UNSPECIFIED" &&
    (props.reason || props.assignedToName)
  );
});
</script>

<template>
  <HoverCard v-if="hasDetails" :open-delay="200" :close-delay="100">
    <HoverCardTrigger as-child>
      <Badge :variant class="cursor-help">
        {{ label }}
      </Badge>
    </HoverCardTrigger>
    <HoverCardContent class="w-64" side="top">
      <div class="flex flex-col gap-2 text-sm">
        <div v-if="assignedToName" class="flex flex-col">
          <span class="text-xs text-muted-foreground">{{ assignedLabel }}</span>
          <span class="font-medium">{{ assignedToName }}</span>
        </div>
        <div v-if="reason" class="flex flex-col">
          <span class="text-xs text-muted-foreground">Причина</span>
          <span>{{ reason }}</span>
        </div>
      </div>
    </HoverCardContent>
  </HoverCard>
  <Badge v-else :variant>
    {{ label }}
  </Badge>
</template>
