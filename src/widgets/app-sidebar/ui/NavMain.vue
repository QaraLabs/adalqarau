<script setup lang="ts">
import {
  BookOpen,
  Bot,
  Command,
  Frame,
  LifeBuoy,
  Map,
  PieChart,
  Send,
  Settings2,
  SquareTerminal,
} from "lucide-vue-next";
import { ChevronRight } from "lucide-vue-next";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/shared/ui/collapsible";
import {
  SidebarGroup,
  SidebarGroupLabel,
  SidebarMenu,
  SidebarMenuAction,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
} from "@/shared/ui/sidebar";
import { Link } from "@/shared/ui/link";
import { RouteName } from "@/shared/router/pages";
import { INDICATOR_LABEL } from "@/shared/lib/bindings";
import { objectEntries } from "@/shared/lib/utils";

const indicators = objectEntries(INDICATOR_LABEL)
  .filter(([key]) => key !== "COMPANY_INDICATORS")
  .map(([key, value]) => ({
    title: value,
    to: { name: RouteName.Indicator, params: { indicator: key } },
    icon: SquareTerminal,
  }));

const items = [
  {
    title: "Индикаторы",
    to: { name: RouteName.Home },
    icon: SquareTerminal,
    isActive: true,
    items: [...indicators],
  },
  {
    title: INDICATOR_LABEL.COMPANY_INDICATORS,
    icon: PieChart,
    to: {
      name: RouteName.Indicator,
      params: { indicator: "COMPANY_INDICATORS" },
    },
  },
  {
    title: "Выгрузки",
    icon: Frame,
    to: { name: RouteName.Unloads },
  },
];
</script>

<template>
  <SidebarGroup>
    <SidebarGroupLabel>Platform</SidebarGroupLabel>
    <SidebarMenu>
      <Collapsible
        v-for="item in items"
        :key="item.title"
        as-child
        :default-open="item.isActive"
      >
        <SidebarMenuItem>
          <SidebarMenuButton as-child :tooltip="item.title">
            <Link :to="item.to ?? { name: item.to }">
              <component :is="item.icon" />
              <span>{{ item.title }}</span>
            </Link>
          </SidebarMenuButton>
          <template v-if="item.items?.length">
            <CollapsibleTrigger as-child>
              <SidebarMenuAction class="data-[state=open]:rotate-90">
                <ChevronRight />
                <span class="sr-only">Toggle</span>
              </SidebarMenuAction>
            </CollapsibleTrigger>
            <CollapsibleContent>
              <SidebarMenuSub>
                <SidebarMenuSubItem
                  v-for="subItem in item.items"
                  :key="subItem.title"
                >
                  <SidebarMenuSubButton as-child>
                    <Link :to="subItem.to">
                      <span>{{ subItem.title }}</span>
                    </Link>
                  </SidebarMenuSubButton>
                </SidebarMenuSubItem>
              </SidebarMenuSub>
            </CollapsibleContent>
          </template>
        </SidebarMenuItem>
      </Collapsible>
    </SidebarMenu>
  </SidebarGroup>
</template>
