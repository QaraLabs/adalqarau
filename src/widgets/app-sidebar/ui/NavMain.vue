<script setup lang="ts">
import { computed } from "vue";
import {
  Frame,
  PieChart,
  SquareTerminal,
  ChevronRight,
  HelpCircle,
  BarChart3,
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
import { INDICATOR_LABEL } from "@/shared/lib/bindings";
import { objectEntries } from "@/shared/lib/utils";
import { useUserStore } from "@/shared/stores/user";

const userStore = useUserStore();
const isAdmin = computed(() =>
  userStore.user?.roles.includes("USER_ROLE_ADMIN"),
);

const indicators = objectEntries(INDICATOR_LABEL)
  .filter(([key]) => key !== "COMPANY_INDICATORS")
  .map(([key, value]) => ({
    title: value,
    to: { name: RouteName.Indicator, params: { indicator: key } },
  }));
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
              <span class="sr-only">Toggle</span>
            </SidebarMenuAction>
          </CollapsibleTrigger>
          <CollapsibleContent>
            <SidebarMenuSub>
              <SidebarMenuSubItem
                v-for="indicator in indicators"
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
        <SidebarMenuButton
          as-child
          :tooltip="INDICATOR_LABEL.COMPANY_INDICATORS"
        >
          <Link
            :to="{
              name: RouteName.Indicator,
              params: { indicator: 'COMPANY_INDICATORS' },
            }"
          >
            <PieChart />
            <span>{{ INDICATOR_LABEL.COMPANY_INDICATORS }}</span>
          </Link>
        </SidebarMenuButton>
      </SidebarMenuItem>

      <SidebarSeparator />

      <!-- Unloads -->
      <SidebarMenuItem>
        <SidebarMenuButton as-child tooltip="Выгрузки">
          <Link :to="{ name: RouteName.Unloads }">
            <Frame />
            <span>Выгрузки</span>
          </Link>
        </SidebarMenuButton>
      </SidebarMenuItem>

      <!-- Visualization (Admin only) -->
      <SidebarMenuItem v-if="isAdmin">
        <SidebarMenuButton as-child tooltip="Визуализация">
          <Link :to="{ name: RouteName.Visualization }">
            <BarChart3 />
            <span>Визуализация</span>
          </Link>
        </SidebarMenuButton>
      </SidebarMenuItem>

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
