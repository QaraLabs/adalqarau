<script setup lang="ts">
import { CircleHelp } from "lucide-vue-next";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/shared/ui/tooltip";

defineProps<{
  text: string;
}>();
</script>

<template>
  <TooltipProvider>
    <Tooltip>
      <TooltipTrigger as-child>
        <button
          type="button"
          class="inline-flex items-center text-muted-foreground/50 transition-colors hover:text-muted-foreground"
        >
          <CircleHelp class="size-3.5" />
        </button>
      </TooltipTrigger>
      <TooltipContent class="max-w-xs">
        <p>{{ text }}</p>
      </TooltipContent>
    </Tooltip>
  </TooltipProvider>
</template>
