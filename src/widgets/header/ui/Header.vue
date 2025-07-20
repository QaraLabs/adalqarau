<script setup lang="ts">
import { useRoute } from "vue-router";
import { Link } from "@/shared/ui/link";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/router/pages";
import { Avatar, AvatarFallback } from "@/shared/ui/avatar";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/shared/ui/dropdown-menu";

const route = useRoute();

const userStore = useUserStore();
</script>

<template>
  <header
    class="top-0 z-[20] flex w-full flex-none justify-center bg-background pt-3"
    style="box-shadow: 0 -1px 0 0 var(--border) inset"
    :class="{ sticky: !route.meta.unstickyHeader }"
  >
    <div class="flex w-full flex-col gap-1">
      <div class="container flex h-full w-full items-center justify-between">
        <div class="flex w-1/2 items-center gap-6">
          <Link :to="{ name: RouteName.Home }">
            <span class="font-mono text-lg tracking-widest"> AdalQarau </span>
          </Link>
        </div>
        <div class="flex flex-shrink-1 items-center justify-end gap-x-6">
          <DropdownMenu v-if="userStore.user" :modal="false">
            <DropdownMenuTrigger>
              <Avatar class="size-9 border">
                <AvatarFallback>
                  {{
                    userStore.user.roles.includes("USER_ROLE_USER") ? "U" : "A"
                  }}
                </AvatarFallback>
              </Avatar>
            </DropdownMenuTrigger>
            <DropdownMenuContent side="bottom" align="end">
              <DropdownMenuLabel>
                {{ userStore.user.username }}
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem as-child>
                <Link :to="{ name: RouteName.Account }"> Аккаунт </Link>
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem @click="userStore.logout()">
                Выход
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
      <div class="container flex items-center gap-6">
        <nav
          class="flex h-full w-full flex-row flex-nowrap gap-2 overflow-x-auto overflow-y-hidden"
          style="-webkit-overflow-scrolling: touch"
        >
          <div
            class="flex h-10 w-full flex-row gap-x-4 text-sm text-muted-foreground [&>*]:relative [&>*]:flex [&>*]:h-full [&>*]:flex-shrink-0 [&>*]:items-center [&>*]:gap-1 [&>*]:px-2 [&>*]:no-underline [&>*]:before:absolute [&>*]:before:top-[95%] [&>*]:before:left-0 [&>*]:before:z-[0] [&>*]:before:hidden [&>*]:before:h-1 [&>*]:before:w-full [&>*]:before:bg-primary [&>*]:before:content-[''] [&>.router-link-exact-active]:text-foreground [&>.router-link-exact-active]:before:block"
          >
            <Link :to="{ name: RouteName.Home }"> Индикаторы </Link>
            <Link :to="{ name: RouteName.Unloads }"> Выгрузки </Link>
          </div>
        </nav>
      </div>
    </div>
  </header>
</template>
