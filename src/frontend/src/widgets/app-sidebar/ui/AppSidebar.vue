<script setup lang="ts">
import type { SidebarProps } from "@/shared/ui/sidebar";

import { AqLogo } from "@/shared/ui/logo";

import NavMain from "./NavMain.vue";
import NavUser from "./NavUser.vue";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from "@/shared/ui/sidebar";
import { Link } from "@/shared/ui/link";
import { RouteName } from "@/shared/router/pages";

const props = withDefaults(defineProps<SidebarProps>(), {
  variant: "inset",
});
</script>

<template>
  <Sidebar v-bind="props">
    <SidebarHeader>
      <SidebarMenu>
        <SidebarMenuItem>
          <SidebarMenuButton size="lg" as-child>
            <Link :to="{ name: RouteName.Home }">
              <AqLogo class="!size-10 shrink-0" />
              <div class="grid flex-1 text-left leading-tight">
                <span class="truncate text-lg font-semibold">AdalQarau</span>
              </div>
            </Link>
          </SidebarMenuButton>
        </SidebarMenuItem>
      </SidebarMenu>
    </SidebarHeader>
    <SidebarContent>
      <NavMain />
    </SidebarContent>
    <SidebarFooter>
      <NavUser />
    </SidebarFooter>
  </Sidebar>
</template>
