<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from "vue";
import { useRouter } from "vue-router";
import {
  Home,
  SquareTerminal,
  Frame,
  BarChart3,
  HelpCircle,
  User,
  Settings,
} from "lucide-vue-next";
import {
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandShortcut,
} from "@/shared/ui/command";
import { RouteName } from "@/shared/router/pages";
import { useRoles } from "@/shared/lib/use-roles";

const open = ref(false);
const router = useRouter();
const { isAdmin } = useRoles();

const navigationItems = computed(() => {
  const items = [
    {
      label: "Главная",
      route: RouteName.Home,
      icon: Home,
    },
    {
      label: "Индикаторы",
      route: RouteName.Indicators,
      icon: SquareTerminal,
    },
    {
      label: "Выгрузки и отчеты",
      route: RouteName.Unloads,
      icon: Frame,
    },
    {
      label: "Визуализация",
      route: RouteName.Visualization,
      icon: BarChart3,
    },
    {
      label: "Аккаунт",
      route: RouteName.Account,
      icon: User,
    },
    {
      label: "Справка",
      route: RouteName.Faq,
      icon: HelpCircle,
    },
  ];

  if (isAdmin.value) {
    items.push({
      label: "Админ панель",
      route: RouteName.Admin,
      icon: Settings,
    });
  }

  return items;
});

function navigate(routeName: RouteName) {
  open.value = false;
  router.push({ name: routeName });
}

function handleKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key === "k") {
    e.preventDefault();
    open.value = !open.value;
  }
}

onMounted(() => {
  document.addEventListener("keydown", handleKeydown);
});

onUnmounted(() => {
  document.removeEventListener("keydown", handleKeydown);
});

defineExpose({ open });
</script>

<template>
  <CommandDialog
    v-model:open="open"
    title="Навигация"
    description="Поиск по разделам"
  >
    <CommandInput placeholder="Поиск..." />
    <CommandList>
      <CommandEmpty>Ничего не найдено</CommandEmpty>
      <CommandGroup heading="Навигация">
        <CommandItem
          v-for="item in navigationItems"
          :key="item.route"
          :value="item.label"
          @select="navigate(item.route)"
        >
          <component :is="item.icon" />
          <span>{{ item.label }}</span>
        </CommandItem>
      </CommandGroup>
    </CommandList>
    <div
      class="flex items-center justify-end border-t px-3 py-2 text-xs text-muted-foreground"
    >
      <span>Навигация</span>
      <CommandShortcut>
        <kbd class="ml-2">Ctrl+K</kbd>
      </CommandShortcut>
    </div>
  </CommandDialog>
</template>
