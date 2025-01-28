<script setup lang="ts">
import { h } from "vue";
import { useRouteQuery } from "@vueuse/router";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/shared/ui/tabs";
import PageWrapper from "@/entities/page/ui/PageWrapper.vue";
import ContractDiffTable from "./ui/tables/ContractDiffTable.vue";
import PairsTable from "./ui/tables/PairsTable.vue";
import ProblematicContractTable from "./ui/tables/ProblematicContractTable.vue";

defineOptions({
  name: "DashboardPage",
});

const INDICATORS = [
  {
    value: "contractDiff",
    label: "Необоснованное увеличение стоимости",
    render: () => h(ContractDiffTable),
  },
  {
    value: "pairs",
    label: "Устоявшиеся пары поставщиков",
    render: () => h(PairsTable),
  },
  {
    value: "problematicContracts",
    label: "Быстрая оплата договора",
    render: () => h(ProblematicContractTable),
  },
] as const;

const tab = useRouteQuery<(typeof INDICATORS)[number]["value"]>("tab");
</script>

<template>
  <PageWrapper>
    <template #title>Индикаторы</template>
    <Tabs v-model="tab" default-value="contractDiff">
      <TabsList class="mb-4 grid w-full grid-cols-3">
        <template v-for="indicator in INDICATORS" :key="indicator.value">
          <TabsTrigger :value="indicator.value">
            {{ indicator.label }}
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
