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
import type { UnloadIndicator, SortIndicator } from "@/shared/api";
import { INDICATOR_LABEL } from "@/shared/bindings";
import ContractDiffTable from "./ui/tables/ContractDiffTable.vue";
import PairsTable from "./ui/tables/PairsTable.vue";
import ProblematicContractTable from "./ui/tables/ProblematicContractTable.vue";
import DumpingContractsTable from "./ui/tables/DumpingContractsTable.vue";

const INDICATORS: {
  render: Component;
  sortIndicator: SortIndicator;
  unloadIndicator?: UnloadIndicator;
}[] = [
  {
    render: ContractDiffTable,
    sortIndicator: "CONTRACT_DIFF",
    unloadIndicator: "INDICATOR_CONTRACT_DIFFS",
  },
  {
    render: PairsTable,
    sortIndicator: "CUSTOMER_SUPPLIER_PAIR",
    unloadIndicator: "INDICATOR_CUSTOMER_SUPPLIER_PAIRS",
  },
  {
    render: ProblematicContractTable,
    sortIndicator: "PROBLEMATIC_CONTRACT",
    unloadIndicator: "INDICATOR_PROBLEMATIC_CONTRACTS",
  },
  {
    render: DumpingContractsTable,
    sortIndicator: "DUMPING_CONTRACT",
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

    <Tabs v-model="tab" default-value="CONTRACT_DIFF">
      <TabsList class="mb-4 grid w-full grid-cols-4">
        <template
          v-for="indicator in INDICATORS"
          :key="indicator.unloadIndicator"
        >
          <TabsTrigger :value="indicator.sortIndicator">
            {{ INDICATOR_LABEL[indicator.sortIndicator] }}
          </TabsTrigger>
        </template>
      </TabsList>
      <TabsContent
        v-for="indicator in INDICATORS"
        :key="indicator.sortIndicator"
        :value="indicator.sortIndicator"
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
