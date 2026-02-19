<script setup lang="ts">
import { Check, ChevronsUpDown, Trash } from "lucide-vue-next";
import { ref } from "vue";
import { cn } from "@/shared/ui/utils";
import { Button } from "@/shared/ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/shared/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/shared/ui/popover";

const MIN_YEAR = 2016;
const MAX_YEAR = new Date().getFullYear();

const years = Array.from(
  { length: MAX_YEAR - MIN_YEAR + 1 },
  (_, i) => i + MIN_YEAR,
);

const ALL_OPTION = { value: "", label: "Все" };

const options = [
  ALL_OPTION,
  ...years.map((year) => ({
    value: year.toString(),
    label: year.toString(),
  })),
];

const open = ref(false);

const year = defineModel<string>({ default: "" });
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
          <span class="truncate">
            {{
              options.find((option) => option.value === year)?.label ?? "Все"
            }}
          </span>

          <ChevronsUpDown class="ml-2 h-4 w-4 shrink-0 opacity-50" />
        </Button>
      </PopoverTrigger>
      <PopoverContent class="w-[200px] p-0">
        <Command v-model="year">
          <CommandInput placeholder="Поиск..." />
          <CommandEmpty>Ничего не найдено</CommandEmpty>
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
                      year === option.value ? 'opacity-100' : 'opacity-0',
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
      v-if="year"
      variant="outline"
      size="icon"
      aria-label="Сбросить год"
      @click="year = ''"
    >
      <Trash class="h-4 w-4 shrink-0 opacity-50" />
    </Button>
  </div>
</template>
