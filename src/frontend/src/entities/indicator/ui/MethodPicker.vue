<script setup lang="ts">
import { useQuery, keepPreviousData } from "@tanstack/vue-query";
import { Check, ChevronsUpDown, Trash } from "lucide-vue-next";
import { computed, ref } from "vue";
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
import { api } from "@/shared/api";

const props = withDefaults(
  defineProps<{
    mode?: "default" | "contract_fragmentation";
  }>(),
  {
    mode: "default",
  },
);

const { data } = useQuery({
  queryKey: ["private", "fakt_trade_methods", props.mode],
  queryFn: () =>
    props.mode === "contract_fragmentation"
      ? api.getContractFragmentationFaktTradeMethods()
      : api.getFaktTradeMethods(),
  placeholderData: keepPreviousData,
});

const options = computed(() => {
  return (data.value?.faktTradeMethods ?? []).map((method) => ({
    value: method,
    label: method,
  }));
});

const open = ref(false);

const method = defineModel<string>({ default: "" });
</script>

<template>
  <div class="flex items-center gap-1">
    <Popover v-model:open="open">
      <PopoverTrigger as-child>
        <Button
          variant="outline"
          role="combobox"
          :aria-expanded="open"
          class="w-full justify-between sm:w-[200px]"
        >
          <p class="truncate">
            {{
              method
                ? (options.find((option) => option.value === method)?.label ??
                  "")
                : "Метод"
            }}
          </p>

          <ChevronsUpDown class="ml-2 h-4 w-4 shrink-0 opacity-50" />
        </Button>
      </PopoverTrigger>
      <PopoverContent class="w-[calc(100vw-2rem)] p-0 sm:w-[420px]">
        <Command v-model="method">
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
                      method === option.value ? 'opacity-100' : 'opacity-0',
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
      v-if="method"
      variant="outline"
      size="icon"
      aria-label="Сбросить метод"
      @click="
        () => {
          method = '';
        }
      "
    >
      <Trash class="h-4 w-4 shrink-0 opacity-50" />
    </Button>
  </div>
</template>
