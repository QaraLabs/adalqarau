<script setup lang="ts">
import { useRoute } from "vue-router";
import { ThemeSwitcher } from "@/features/theme-switcher";
import { Link } from "@/shared/ui/link";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/shared/ui/dropdown-menu";
import { Avatar, AvatarFallback } from "@/shared/ui/avatar";
import { Picture } from "@/shared/ui/picture";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/lib/routes";
import MagicSearch from "./MagicSearch.vue";

const route = useRoute();

const userStore = useUserStore();

function getInitials(name: string) {
  return name
    .split(" ")
    .map((n) => n[0])
    .join("");
}
</script>

<template>
  <header
    class="top-0 z-[20] flex h-16 w-full flex-none justify-center bg-background shadow-sm"
    :class="{ sticky: !route.meta.unstickyHeader }"
  >
    <div class="container flex h-full w-full items-center justify-between">
      <div class="inline-flex w-1/2 items-center justify-between">
        <Link :to="{ name: RouteName.Home }"> DACA </Link>
      </div>
      <div class="flex-shrink-1 justify-end lg:flex">
        <ThemeSwitcher />
      </div>
    </div>
  </header>
</template>
