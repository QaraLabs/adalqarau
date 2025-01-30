<script setup lang="ts">
import { h, type VNode } from "vue";
import { useRouteQuery } from "@vueuse/router";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/shared/ui/tabs";
import { Link } from "@/shared/ui/link";
import { RouteName } from "@/shared/lib/routes";
import { PageWrapper } from "@/entities/page";
import type { UnloadIndicator } from "@/shared/lib/use-api";
import { UNLOAD_INDICATOR_LABEL } from "@/shared/bindings";
import ContractDiffTable from "./ui/tables/ContractDiffTable.vue";
import PairsTable from "./ui/tables/PairsTable.vue";
import ProblematicContractTable from "./ui/tables/ProblematicContractTable.vue";

defineOptions({
  name: "DashboardPage",
});

const INDICATORS: {
  value: UnloadIndicator;
  render: () => VNode;
}[] = [
  {
    value: "INDICATOR_CONTRACT_DIFFS",
    render: () => h(ContractDiffTable),
  },
  {
    value: "INDICATOR_CUSTOMER_SUPPLIER_PAIRS",
    render: () => h(PairsTable),
  },
  {
    value: "INDICATOR_PROBLEMATIC_CONTRACTS",
    render: () => h(ProblematicContractTable),
  },
] as const;

const tab = useRouteQuery<(typeof INDICATORS)[number]["value"]>("tab");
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
        <template v-for="indicator in INDICATORS" :key="indicator.value">
          <TabsTrigger :value="indicator.value">
            {{ UNLOAD_INDICATOR_LABEL[indicator.value] }}
          </TabsTrigger>
        </template>
      </TabsList>
      <TabsContent
        v-for="indicator in INDICATORS"
        :key="indicator.value"
        :value="indicator.value"
      >
        <component :is="indicator.render" />
      </TabsContent>
    </Tabs>
  </PageWrapper>
</template>
