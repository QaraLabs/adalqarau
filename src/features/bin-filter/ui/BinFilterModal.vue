<script setup lang="ts">
import { ref, computed } from "vue";
import { Filter, X, Plus } from "lucide-vue-next";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Badge } from "@/shared/ui/badge";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/shared/ui/dialog";

const props = defineProps<{
  modelValue: string[];
  maxBins?: number;
}>();

const emit = defineEmits<{
  "update:modelValue": [bins: string[]];
}>();

const maxBins = computed(() => props.maxBins ?? 4);

const isOpen = ref(false);
const newBin = ref("");
const localBins = ref<string[]>([]);

const isValidBin = computed(() => newBin.value.trim().length > 0);
const isDuplicate = computed(() => localBins.value.includes(newBin.value));
const canAdd = computed(
  () =>
    isValidBin.value &&
    !isDuplicate.value &&
    localBins.value.length < maxBins.value,
);

const openModal = () => {
  localBins.value = [...props.modelValue];
  isOpen.value = true;
};

const addBin = () => {
  if (canAdd.value) {
    localBins.value.push(newBin.value);
    newBin.value = "";
  }
};

const removeBin = (index: number) => {
  localBins.value.splice(index, 1);
};

const apply = () => {
  emit("update:modelValue", [...localBins.value]);
  isOpen.value = false;
};

const clear = () => {
  localBins.value = [];
  emit("update:modelValue", []);
  isOpen.value = false;
};

const handleKeydown = (event: KeyboardEvent) => {
  if (event.key === "Enter" && canAdd.value) {
    event.preventDefault();
    addBin();
  }
};
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogTrigger as-child>
      <Button variant="outline" size="sm" class="h-9 gap-2" @click="openModal">
        <Filter class="h-4 w-4" />
        БИН
        <Badge v-if="modelValue.length > 0" variant="secondary" class="ml-1">
          {{ modelValue.length }}
        </Badge>
      </Button>
    </DialogTrigger>
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>Фильтр по БИН</DialogTitle>
        <DialogDescription>
          Добавьте до {{ maxBins }} БИН для фильтрации совместных участий
        </DialogDescription>
      </DialogHeader>

      <div class="space-y-4">
        <div class="flex gap-2">
          <Input
            v-model="newBin"
            placeholder="Введите БИН"
            class="flex-1"
            @keydown="handleKeydown"
          />
          <Button size="icon" :disabled="!canAdd" @click="addBin">
            <Plus class="h-4 w-4" />
          </Button>
        </div>

        <p v-if="isDuplicate" class="text-sm text-destructive">
          Этот БИН уже добавлен
        </p>

        <div v-if="localBins.length > 0" class="space-y-2">
          <p class="text-sm font-medium">Выбранные БИН:</p>
          <div class="flex flex-wrap gap-2">
            <Badge
              v-for="(bin, index) in localBins"
              :key="bin"
              variant="secondary"
              class="gap-1 pr-1"
            >
              {{ bin }}
              <button
                class="ml-1 rounded-full p-0.5 hover:bg-muted-foreground/20"
                @click="removeBin(index)"
              >
                <X class="h-3 w-3" />
              </button>
            </Badge>
          </div>
        </div>

        <p v-else class="text-sm text-muted-foreground">
          Добавьте хотя бы один БИН для фильтрации
        </p>
      </div>

      <DialogFooter class="gap-2 sm:gap-0">
        <Button variant="outline" @click="clear"> Очистить </Button>
        <Button @click="apply"> Применить </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
