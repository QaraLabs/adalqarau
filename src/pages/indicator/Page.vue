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
import FrequentCobiddersTable from "./ui/indicators/FrequentCobiddersTable.vue";
import AnomalousPricesTable from "./ui/indicators/AnomalousPricesTable.vue";
import CompanyIndicatorsTable from "./ui/indicators/CompanyIndicatorsTable.vue";

export type UiIndicator = Exclude<Indicator, never>;

const INDICATORS = {
  CONTRACT_DIFF: {
    component: ContractDiffTable,
  },
  CUSTOMER_SUPPLIER_PAIR: {
    component: CustomerSupplierPairTable,
  },
  PROBLEMATIC_CONTRACT: {
    component: ProblematicContractTable,
  },
  DUMPING_CONTRACT: {
    component: DumpingContractTable,
  },
  MINIMAL_DUMPING_CONTRACT: {
    component: MinimalDumpingContractTable,
  },
  FREQUENT_COBIDDERS: {
    component: FrequentCobiddersTable,
  },
  ANOMALOUS_PRICES: {
    component: AnomalousPricesTable,
  },
  COMPANY_INDICATORS: {
    component: CompanyIndicatorsTable,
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
