<script setup lang="ts">
import { computed } from "vue";
import { BadgeCheck, ChevronsUpDown, LogOut, Shield } from "lucide-vue-next";

import { Avatar, AvatarFallback } from "@/shared/ui/avatar";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/shared/ui/dropdown-menu";
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from "@/shared/ui/sidebar";
import { Link } from "@/shared/ui/link";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/router/pages";

const { isMobile } = useSidebar();

const userStore = useUserStore();

const isAdmin = computed(() =>
  userStore.user?.roles.includes("USER_ROLE_ADMIN"),
);
</script>

<template>
  <SidebarMenu v-if="userStore.user">
    <SidebarMenuItem>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <SidebarMenuButton
            size="lg"
            class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
          >
            <Avatar class="h-8 w-8 rounded-lg">
              <AvatarFallback>
                {{
                  userStore.user.roles.includes("USER_ROLE_ADMIN")
                    ? "A"
                    : userStore.user.roles.includes("USER_ROLE_VIEWER")
                      ? "V"
                      : "U"
                }}
              </AvatarFallback>
            </Avatar>
            <div class="grid flex-1 text-left text-sm leading-tight">
              <span class="truncate font-medium">{{
                userStore.user.name
              }}</span>
              <span class="truncate text-xs">{{
                userStore.user.username
              }}</span>
            </div>
            <ChevronsUpDown class="ml-auto size-4" />
          </SidebarMenuButton>
        </DropdownMenuTrigger>
        <DropdownMenuContent
          class="w-[--reka-dropdown-menu-trigger-width] min-w-56 rounded-lg"
          :side="isMobile ? 'bottom' : 'top'"
          align="end"
          :side-offset="4"
        >
          <DropdownMenuLabel class="p-0 font-normal">
            <div class="flex items-center gap-2 px-1 py-1.5 text-left text-sm">
              <Avatar class="h-8 w-8 rounded-lg">
                <AvatarFallback>
                  {{
                    userStore.user.roles.includes("USER_ROLE_ADMIN")
                      ? "A"
                      : userStore.user.roles.includes("USER_ROLE_VIEWER")
                        ? "V"
                        : "U"
                  }}
                </AvatarFallback>
              </Avatar>
              <div class="grid flex-1 text-left text-sm leading-tight">
                <span class="truncate font-semibold">
                  {{ userStore.user.name }}
                </span>
                <span class="truncate text-xs">
                  {{ userStore.user.username }}
                </span>
              </div>
            </div>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuGroup>
            <DropdownMenuItem as-child>
              <Link :to="{ name: RouteName.Account }">
                <BadgeCheck />
                Аккаунт
              </Link>
            </DropdownMenuItem>
            <DropdownMenuItem v-if="isAdmin" as-child>
              <Link :to="{ name: RouteName.Admin }">
                <Shield />
                Админ панель
              </Link>
            </DropdownMenuItem>
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
          <DropdownMenuItem @click="userStore.logout()">
            <LogOut />
            Выход
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </SidebarMenuItem>
  </SidebarMenu>
</template>
