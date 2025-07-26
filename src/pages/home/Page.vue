<script setup lang="ts">
import type { Component } from "vue";
import { useRouteQuery } from "@vueuse/router";
import { objectEntries } from "@/shared/lib/utils";
import { INDICATOR_LABEL } from "@/shared/lib/bindings";
import { PageWrapper } from "@/entities/page";
import type { UnloadIndicator, Indicator } from "@/shared/api";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/shared/ui/tabs";
import ContractDiffTable from "./ui/indicators/ContractDiffTable.vue";
import CustomerSupplierPairTable from "./ui/indicators/CustomerSupplierPairTable.vue";
import ProblematicContractTable from "./ui/indicators/ProblematicContractTable.vue";
import DumpingContractTable from "./ui/indicators/DumpingContractTable.vue";
import MinimalDumpingContractTable from "./ui/indicators/MinimalDumpingContractTable.vue";

type UiIndicator = Exclude<
  Indicator,
  "SORT_INDICATOR_UNSPECIFIED" | "SORT_INDICATOR_ALL"
>;

const INDICATORS: Record<
  UiIndicator,
  {
    component: Component;
    unloadIndicator: UnloadIndicator;
  }
> = {
  SORT_INDICATOR_CONTRACT_DIFF: {
    component: ContractDiffTable,
    unloadIndicator: "INDICATOR_CONTRACT_DIFF",
  },
  SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR: {
    component: CustomerSupplierPairTable,
    unloadIndicator: "INDICATOR_CUSTOMER_SUPPLIER_PAIR",
  },
  SORT_INDICATOR_PROBLEMATIC_CONTRACT: {
    component: ProblematicContractTable,
    unloadIndicator: "INDICATOR_PROBLEMATIC_CONTRACT",
  },
  SORT_INDICATOR_DUMPING_CONTRACT: {
    component: DumpingContractTable,
    unloadIndicator: "INDICATOR_DUMPING_CONTRACT",
  },
  SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT: {
    component: MinimalDumpingContractTable,
    unloadIndicator: "INDICATOR_MINIMAL_DUMPING_CONTRACT",
  },
};

const tab = useRouteQuery<UiIndicator>("tab", "SORT_INDICATOR_CONTRACT_DIFF");
</script>

<template>
  <PageWrapper>
    <template #title> Индикаторы </template>
    <Tabs v-model="tab">
      <TabsList class="flex h-fit w-full flex-wrap [&>*]:flex-grow">
        <template v-for="[id] in objectEntries(INDICATORS)" :key="id">
          <TabsTrigger :value="id">
            {{ INDICATOR_LABEL[id] }}
          </TabsTrigger>
        </template>
      </TabsList>
      <TabsContent
        v-for="[id, indicator] in objectEntries(INDICATORS)"
        :key="id"
        :value="id"
      >
        <component
          :is="indicator.component"
          :indicator="id"
          :unload-indicator="indicator.unloadIndicator"
        />
      </TabsContent>
    </Tabs>
  </PageWrapper>
</template>
