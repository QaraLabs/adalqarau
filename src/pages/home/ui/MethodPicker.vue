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
import { client } from "@/shared/api";

const { data, isFetching, isPending } = useQuery({
  queryKey: ["private", "methods"],
  queryFn: async () => {
    const { data, error } = await client.GET(
      "/v1/contract_diff/fakt_trade_methods",
    );

    if (error) {
      throw error;
    }

    return data;
  },
  placeholderData: keepPreviousData,
});

const options = computed(() => {
  return (data.value?.faktTradeMethods ?? []).map((method) => ({
    value: method,
    label: method,
  }));
});

const open = ref(false);

const method = defineModel({ default: "" });

const truncateString = (str: string, limit: number) => {
  if (str.length <= limit) {
    return str;
  }

  return str.slice(0, limit) + "...";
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
          class="w-[320px] justify-between"
        >
          {{
            method
              ? truncateString(
                  options.find((option) => option.value === method)?.label ??
                    "",
                  10,
                )
              : "Метод"
          }}

          <ChevronsUpDown class="ml-2 h-4 w-4 shrink-0 opacity-50" />
        </Button>
      </PopoverTrigger>
      <PopoverContent class="w-[420px] p-0">
        <Command v-model="method">
          <CommandInput placeholder="Поиск..." />
          <CommandEmpty>No option found.</CommandEmpty>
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
      class="flex w-[50px] items-center gap-1"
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
