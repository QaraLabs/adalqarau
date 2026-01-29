<script setup lang="ts">
import { computed, type Component } from "vue";
import { useRoute } from "vue-router";
import { INDICATOR_LABEL } from "@/shared/lib/bindings";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import type { Indicator } from "@/shared/api";
import ContractSumIncreaseTable from "./ui/indicators/ContractSumIncreaseTable.vue";
import PartnershipIntensityTable from "./ui/indicators/PartnershipIntensityTable.vue";
import AcceleratedPaymentsTable from "./ui/indicators/AcceleratedPaymentsTable.vue";
import SuperDumpingTable from "./ui/indicators/SuperDumpingTable.vue";
import MinimalDumpingTable from "./ui/indicators/MinimalDumpingTable.vue";
import JointBiddersTable from "./ui/indicators/JointBiddersTable.vue";
import CompanyIndicatorsTable from "./ui/indicators/CompanyIndicatorsTable.vue";
import CompanySearchTable from "./ui/indicators/CompanySearchTable.vue";
import AnomalousPricesTable from "./ui/indicators/AnomalousPricesTable.vue";
import ContractFragmentationTable from "./ui/indicators/ContractFragmentationTable.vue";

export type UiIndicator = Exclude<Indicator, never>;

const INDICATORS = {
  CONTRACT_SUM_INCREASE: {
    component: ContractSumIncreaseTable,
  },
  CONTRACT_FRAGMENTATION: {
    component: ContractFragmentationTable,
  },
  PARTNERSHIP_INTENSITY: {
    component: PartnershipIntensityTable,
  },
  ACCELERATED_PAYMENTS: {
    component: AcceleratedPaymentsTable,
  },
  SUPER_DUMPING: {
    component: SuperDumpingTable,
  },
  MINIMAL_DUMPING: {
    component: MinimalDumpingTable,
  },
  JOINT_BIDDERS: {
    component: JointBiddersTable,
  },
  COMPANY_INDICATORS: {
    component: CompanyIndicatorsTable,
  },
  COMPANY_SEARCH: {
    component: CompanySearchTable,
  },
  ANOMALOUS_PRICES: {
    component: AnomalousPricesTable,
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
