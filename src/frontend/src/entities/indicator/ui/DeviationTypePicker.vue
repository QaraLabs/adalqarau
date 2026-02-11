<script setup lang="ts">
import { Check, ChevronsUpDown, Trash } from "lucide-vue-next";
import { computed, ref } from "vue";
import { cn } from "@/shared/ui/utils";
import { Button } from "@/shared/ui/button";
import {
  Command,
  CommandGroup,
  CommandItem,
  CommandList,
} from "@/shared/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/shared/ui/popover";

const options = [
  { value: 0, label: "Все" },
  { value: 1, label: "Завышения" },
  { value: 2, label: "Занижения" },
];

const open = ref(false);

const deviationType = defineModel<number>({ default: 0 });

const selectedLabel = computed(() => {
  return (
    options.find((option) => option.value === deviationType.value)?.label ??
    "Все"
  );
});
</script>

<template>
  <div class="flex items-center gap-1">
    <Popover v-model:open="open">
      <PopoverTrigger as-child>
        <Button
          variant="outline"
          role="combobox"
          :aria-expanded="open"
          class="w-full justify-between sm:w-[180px]"
        >
          <p class="truncate">{{ selectedLabel }}</p>
          <ChevronsUpDown class="ml-2 h-4 w-4 shrink-0 opacity-50" />
        </Button>
      </PopoverTrigger>
      <PopoverContent class="w-[180px] p-0">
        <Command>
          <CommandList>
            <CommandGroup>
              <CommandItem
                v-for="option in options"
                :key="option.value"
                :value="option.value"
                @select="
                  () => {
                    deviationType = option.value;
                    open = false;
                  }
                "
              >
                <Check
                  :class="
                    cn(
                      'mr-2 h-4 w-4',
                      deviationType === option.value
                        ? 'opacity-100'
                        : 'opacity-0',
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
      v-if="deviationType !== 0"
      variant="outline"
      size="icon"
      aria-label="Сбросить тип отклонения"
      @click="deviationType = 0"
    >
      <Trash class="h-4 w-4 shrink-0 opacity-50" />
    </Button>
  </div>
</template>
