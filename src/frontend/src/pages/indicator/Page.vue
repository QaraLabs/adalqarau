<script setup lang="ts">
import { computed, defineAsyncComponent, type Component } from "vue";
import { useRoute } from "vue-router";
import { INDICATOR_LABEL } from "@/shared/lib/bindings";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import type { Indicator } from "@/shared/api";
const ContractSumIncreaseTable = defineAsyncComponent(
  () => import("./ui/indicators/ContractSumIncreaseTable.vue"),
);
const PartnershipIntensityTable = defineAsyncComponent(
  () => import("./ui/indicators/PartnershipIntensityTable.vue"),
);
const AcceleratedPaymentsTable = defineAsyncComponent(
  () => import("./ui/indicators/AcceleratedPaymentsTable.vue"),
);
const SuperDumpingTable = defineAsyncComponent(
  () => import("./ui/indicators/SuperDumpingTable.vue"),
);
const MinimalDumpingTable = defineAsyncComponent(
  () => import("./ui/indicators/MinimalDumpingTable.vue"),
);
const JointBiddersTable = defineAsyncComponent(
  () => import("./ui/indicators/JointBiddersTable.vue"),
);
const CompanyIndicatorsTable = defineAsyncComponent(
  () => import("./ui/indicators/CompanyIndicatorsTable.vue"),
);
const CompanySearchTable = defineAsyncComponent(
  () => import("./ui/indicators/CompanySearchTable.vue"),
);
const AnomalousPricesTable = defineAsyncComponent(
  () => import("./ui/indicators/AnomalousPricesTable.vue"),
);
const ContractFragmentationTable = defineAsyncComponent(
  () => import("./ui/indicators/ContractFragmentationTable.vue"),
);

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
