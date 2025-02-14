<script setup lang="ts">
import {
  h,
  type Component,
  type ConcreteComponent,
  type VNode,
  defineAsyncComponent,
} from "vue";
import { useRouteQuery } from "@vueuse/router";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/shared/ui/tabs";
import { Link } from "@/shared/ui/link";
import { RouteName } from "@/shared/lib/routes";
import { PageWrapper } from "@/entities/page";
import type { UnloadIndicator, SortIndicator } from "@/shared/lib/use-api";
import { UNLOAD_INDICATOR_LABEL } from "@/shared/bindings";
import ContractDiffTable from "./ui/tables/ContractDiffTable.vue";
import PairsTable from "./ui/tables/PairsTable.vue";
import ProblematicContractTable from "./ui/tables/ProblematicContractTable.vue";

const INDICATORS: {
  unloadIndicator: UnloadIndicator;
  sortIndicator: SortIndicator;
  render: Component;
}[] = [
  {
    unloadIndicator: "INDICATOR_CONTRACT_DIFFS",
    sortIndicator: "CONTRACT_DIFF",
    render: ContractDiffTable,
  },
  {
    unloadIndicator: "INDICATOR_CUSTOMER_SUPPLIER_PAIRS",
    sortIndicator: "CUSTOMER_SUPPLIER_PAIR",
    render: PairsTable,
  },
  {
    unloadIndicator: "INDICATOR_PROBLEMATIC_CONTRACTS",
    sortIndicator: "PROBLEMATIC_CONTRACT",
    render: ProblematicContractTable,
  },
] as const;

const tab =
  useRouteQuery<(typeof INDICATORS)[number]["unloadIndicator"]>("tab");
</script>

<template>
  <PageWrapper>
    <template #title> Индикаторы </template>
    <template #subtitle>
      <Link
        class="text-muted-foreground"
        :to="{ name: RouteName.Unloads }"
        underline
      >
        Выгрузки →
      </Link>
    </template>

    <Tabs v-model="tab" default-value="INDICATOR_CONTRACT_DIFFS">
      <TabsList class="mb-4 grid w-full grid-cols-3">
        <template
          v-for="indicator in INDICATORS"
          :key="indicator.unloadIndicator"
        >
          <TabsTrigger :value="indicator.unloadIndicator">
            {{ UNLOAD_INDICATOR_LABEL[indicator.unloadIndicator] }}
          </TabsTrigger>
        </template>
      </TabsList>
      <TabsContent
        v-for="indicator in INDICATORS"
        :key="indicator.unloadIndicator"
        :value="indicator.unloadIndicator"
      >
        <component
          :is="indicator.render"
          :sort-indicator="indicator.sortIndicator"
          :unload-indicator="indicator.unloadIndicator"
        />
      </TabsContent>
    </Tabs>
  </PageWrapper>
</template>
