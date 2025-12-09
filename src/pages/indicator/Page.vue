<script setup lang="ts">
import { computed, type Component } from "vue";
import { useRoute } from "vue-router";
import { INDICATOR_LABEL } from "@/shared/lib/bindings";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import type { Indicator } from "@/shared/api";
import ContractDiffTable from "./ui/indicators/ContractDiffTable.vue";
import CustomerSupplierPairTable from "./ui/indicators/CustomerSupplierPairTable.vue";
import ProblematicContractTable from "./ui/indicators/ProblematicContractTable.vue";
import DumpingContractTable from "./ui/indicators/DumpingContractTable.vue";
import MinimalDumpingContractTable from "./ui/indicators/MinimalDumpingContractTable.vue";

type UiIndicator = Exclude<
  Indicator,
  "SORT_INDICATOR_UNSPECIFIED" | "SORT_INDICATOR_ALL"
>;

const INDICATORS = {
  SORT_INDICATOR_CONTRACT_DIFF: {
    component: ContractDiffTable,
  },
  SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR: {
    component: CustomerSupplierPairTable,
  },
  SORT_INDICATOR_PROBLEMATIC_CONTRACT: {
    component: ProblematicContractTable,
  },
  SORT_INDICATOR_DUMPING_CONTRACT: {
    component: DumpingContractTable,
  },
  SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT: {
    component: MinimalDumpingContractTable,
  },
} satisfies Record<
  UiIndicator,
  {
    component: Component;
  }
>;

const route = useRoute();

const selectedIndicator = computed(() => {
  const indicator = route.params.indicator as UiIndicator;

  return {
    title: INDICATOR_LABEL[indicator],
    component: INDICATORS[indicator].component,
  };
});
</script>

<template>
  <Page>
    <PageHeader>
      <PageTitle>
        {{ selectedIndicator.title }}
      </PageTitle>
    </PageHeader>
    <PageContent>
      <component :is="selectedIndicator.component" />
    </PageContent>
  </Page>
</template>
