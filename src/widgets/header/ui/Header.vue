<script setup lang="ts">
import { useRoute } from "vue-router";
import { ThemeSwitcher } from "@/features/theme-switcher";
import { Link } from "@/shared/ui/link";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/lib/routes";
import { Avatar, AvatarFallback } from "@/shared/ui/avatar";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/shared/ui/dropdown-menu";
import { Separator } from "@/shared/ui/separator";
import { Icon } from "@/shared/ui/icon";
import { Button } from "@/shared/ui/button";
import { useLogout } from "@/shared/lib/use-logout";

const route = useRoute();

const userStore = useUserStore();

const { logout } = useLogout();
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
      <div class="flex-shrink-1 flex items-center justify-end gap-x-6">
        <DropdownMenu v-if="userStore.user" :modal="false">
          <DropdownMenuTrigger>
            <div class="flex items-center gap-x-2">
              {{ userStore.user.login }}
              <Avatar>
                <AvatarFallback> N/A </AvatarFallback>
              </Avatar>
            </div>
          </DropdownMenuTrigger>
          <DropdownMenuContent side="bottom" align="end" :side-offset="6">
            <DropdownMenuItem @click="logout()"> Logout </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>

        <ThemeSwitcher />
      </div>
    </div>
  </header>
</template>
