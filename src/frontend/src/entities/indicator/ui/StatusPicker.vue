<script setup lang="ts">
import { Check, ChevronsUpDown, Trash } from "lucide-vue-next";
import { ref } from "vue";
import { cn } from "@/shared/ui/utils";
import { Button } from "@/shared/ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandItem,
  CommandList,
} from "@/shared/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/shared/ui/popover";
import { INDICATOR_STATUS_LABEL } from "@/shared/lib/bindings";
import type { IndicatorStatus } from "@/shared/api";

const options: { value: IndicatorStatus; label: string }[] = [
  {
    value: "INDICATOR_STATUS_UNSPECIFIED",
    label: INDICATOR_STATUS_LABEL.INDICATOR_STATUS_UNSPECIFIED,
  },
  {
    value: "INDICATOR_STATUS_IN_REVIEW",
    label: INDICATOR_STATUS_LABEL.INDICATOR_STATUS_IN_REVIEW,
  },
  {
    value: "INDICATOR_STATUS_IN_PROGRESS",
    label: INDICATOR_STATUS_LABEL.INDICATOR_STATUS_IN_PROGRESS,
  },
  {
    value: "INDICATOR_STATUS_DONE",
    label: INDICATOR_STATUS_LABEL.INDICATOR_STATUS_DONE,
  },
  {
    value: "INDICATOR_STATUS_CANCELLED",
    label: INDICATOR_STATUS_LABEL.INDICATOR_STATUS_CANCELLED,
  },
];

const open = ref(false);

const status = defineModel<IndicatorStatus>({
  default: "INDICATOR_STATUS_IN_REVIEW",
});

const selectedLabel = () => {
  const found = options.find((option) => option.value === status.value);
  return found?.label ?? "Статус";
};
</script>

<template>
  <div class="flex items-center gap-1">
    <Popover v-model:open="open">
      <PopoverTrigger as-child>
        <Button
          variant="outline"
          role="combobox"
          :aria-expanded="open"
          class="w-full justify-between sm:w-[260px]"
        >
          <span class="truncate">{{ selectedLabel() }}</span>
          <ChevronsUpDown class="ml-2 h-4 w-4 shrink-0 opacity-50" />
        </Button>
      </PopoverTrigger>
      <PopoverContent class="w-[200px] p-0">
        <Command v-model="status">
          <CommandEmpty>Статус не найден</CommandEmpty>
          <CommandList>
            <CommandGroup>
              <CommandItem
                v-for="option in options"
                :key="option.value"
                :value="option.value"
                @select="open = false"
              >
                <Check
                  :class="
                    cn(
                      'mr-2 h-4 w-4',
                      status === option.value ? 'opacity-100' : 'opacity-0',
                    )
                  "
                />
                {{ option.label }}
              </CommandItem>
            </CommandGroup>
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
    <Button
      v-if="status && status !== 'INDICATOR_STATUS_IN_REVIEW'"
      variant="outline"
      size="icon"
      aria-label="Сбросить статус"
      @click="
        () => {
          status = 'INDICATOR_STATUS_IN_REVIEW';
        }
      "
    >
      <Trash class="h-4 w-4 shrink-0 opacity-50" />
    </Button>
  </div>
</template>
