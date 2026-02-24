<script setup lang="ts">
import {
  Frame,
  SquareTerminal,
  ChevronRight,
  HelpCircle,
  BarChart3,
  Search,
  ShieldAlert,
} from "lucide-vue-next";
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
  SidebarSeparator,
} from "@/shared/ui/sidebar";
import { Link } from "@/shared/ui/link";
import { RouteName } from "@/shared/router/pages";
import { INDICATOR_LABEL, INDICATOR_GROUPS } from "@/shared/lib/bindings";

const contractBasedIndicators = INDICATOR_GROUPS.CONTRACT_BASED.map((key) => ({
  title: INDICATOR_LABEL[key],
  to: { name: RouteName.Indicator, params: { indicator: key } },
}));

const relationshipBasedIndicators = INDICATOR_GROUPS.RELATIONSHIP_BASED.map(
  (key) => ({
    title: INDICATOR_LABEL[key],
    to: { name: RouteName.Indicator, params: { indicator: key } },
  }),
);
</script>

<template>
  <SidebarGroup>
    <SidebarGroupLabel>Меню</SidebarGroupLabel>
    <SidebarMenu>
      <!-- Indicators with collapsible sub-menu -->
      <Collapsible as-child default-open>
        <SidebarMenuItem>
          <SidebarMenuButton as-child tooltip="Индикаторы">
            <Link :to="{ name: RouteName.Home }">
              <SquareTerminal />
              <span>Индикаторы</span>
            </Link>
          </SidebarMenuButton>
          <CollapsibleTrigger as-child>
            <SidebarMenuAction class="data-[state=open]:rotate-90">
              <ChevronRight />
              <span class="sr-only">Развернуть</span>
            </SidebarMenuAction>
          </CollapsibleTrigger>
          <CollapsibleContent>
            <SidebarMenuSub>
              <SidebarMenuSubItem
                v-for="indicator in contractBasedIndicators"
                :key="indicator.title"
              >
                <SidebarMenuSubButton as-child>
                  <Link :to="indicator.to">
                    <span>{{ indicator.title }}</span>
                  </Link>
                </SidebarMenuSubButton>
              </SidebarMenuSubItem>
              <SidebarSeparator class="mx-2 my-1" />
              <SidebarMenuSubItem
                v-for="indicator in relationshipBasedIndicators"
                :key="indicator.title"
              >
                <SidebarMenuSubButton as-child>
                  <Link :to="indicator.to">
                    <span>{{ indicator.title }}</span>
                  </Link>
                </SidebarMenuSubButton>
              </SidebarMenuSubItem>
            </SidebarMenuSub>
          </CollapsibleContent>
        </SidebarMenuItem>
      </Collapsible>

      <SidebarSeparator />

      <!-- Company Search -->
      <SidebarMenuItem>
        <SidebarMenuButton as-child :tooltip="INDICATOR_LABEL.COMPANY_SEARCH">
          <Link
            :to="{
              name: RouteName.Indicator,
              params: { indicator: 'COMPANY_SEARCH' },
            }"
          >
            <Search />
            <span>{{ INDICATOR_LABEL.COMPANY_SEARCH }}</span>
          </Link>
        </SidebarMenuButton>
      </SidebarMenuItem>

      <SidebarSeparator />

      <!-- Unloads & Reports -->
      <SidebarMenuItem>
        <SidebarMenuButton as-child tooltip="Выгрузки и отчеты">
          <Link :to="{ name: RouteName.Unloads }">
            <Frame />
            <span>Выгрузки и отчеты</span>
          </Link>
        </SidebarMenuButton>
      </SidebarMenuItem>

      <SidebarSeparator />

      <!-- Visualization -->
      <SidebarMenuItem>
        <SidebarMenuButton as-child tooltip="Визуализация">
          <Link :to="{ name: RouteName.Visualization }">
            <BarChart3 />
            <span>Визуализация</span>
          </Link>
        </SidebarMenuButton>
      </SidebarMenuItem>

      <SidebarSeparator />

      <!-- Suspicious Contracts -->
      <SidebarMenuItem>
        <SidebarMenuButton as-child tooltip="Подозрительные договоры">
          <Link :to="{ name: RouteName.SuspiciousContracts }">
            <ShieldAlert />
            <span>Подозрительные договоры</span>
          </Link>
        </SidebarMenuButton>
      </SidebarMenuItem>

      <SidebarSeparator />

      <!-- FAQ -->
      <SidebarMenuItem>
        <SidebarMenuButton as-child tooltip="Справка">
          <Link :to="{ name: RouteName.Faq }">
            <HelpCircle />
            <span>Справка</span>
          </Link>
        </SidebarMenuButton>
      </SidebarMenuItem>
    </SidebarMenu>
  </SidebarGroup>
</template>
