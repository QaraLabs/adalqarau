<script setup lang="ts">
import type { Component } from "vue";
import { useRouteQuery } from "@vueuse/router";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/shared/ui/tabs";
import { Link } from "@/shared/ui/link";
import { RouteName } from "@/shared/lib/routes";
import { PageWrapper } from "@/entities/page";
import type { UnloadIndicator, Indicator } from "@/shared/api";
import { INDICATOR_LABEL } from "@/shared/bindings";
import ContractDiffTable from "./ui/indicators/ContractDiffTable.vue";
import CustomerSupplierPairTable from "./ui/indicators/CustomerSupplierPairTable.vue";
import ProblematicContractTable from "./ui/indicators/ProblematicContractTable.vue";
import DumpingContractTable from "./ui/indicators/DumpingContractTable.vue";

const INDICATORS: {
  component: Component;
  id: Indicator;
  unloadIndicator?: UnloadIndicator;
}[] = [
  {
    component: ContractDiffTable,
    id: "CONTRACT_DIFF",
    unloadIndicator: "INDICATOR_CONTRACT_DIFFS",
  },
  {
    component: CustomerSupplierPairTable,
    id: "CUSTOMER_SUPPLIER_PAIR",
    unloadIndicator: "INDICATOR_CUSTOMER_SUPPLIER_PAIRS",
  },
  {
    component: ProblematicContractTable,
    id: "PROBLEMATIC_CONTRACT",
    unloadIndicator: "INDICATOR_PROBLEMATIC_CONTRACTS",
  },
  {
    component: DumpingContractTable,
    id: "DUMPING_CONTRACT",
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
          <TabsTrigger :value="indicator.id">
            {{ INDICATOR_LABEL[indicator.id] }}
          </TabsTrigger>
        </template>
      </TabsList>
      <TabsContent
        v-for="indicator in INDICATORS"
        :key="indicator.id"
        :value="indicator.id"
      >
        <component
          :is="indicator.component"
          :indicator="indicator.id"
          :unload-indicator="indicator.unloadIndicator"
        />
      </TabsContent>
    </Tabs>
  </PageWrapper>
</template>
