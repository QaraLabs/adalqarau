<script setup lang="ts">
import { useRouteQuery } from "@vueuse/router";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/shared/ui/tabs";
import PageWrapper from "@/entities/page/ui/PageWrapper.vue";
import ContractDiffTable from "./ui/tables/ContractDiffTable.vue";
import PairsTable from "./ui/tables/PairsTable.vue";
import ProblematicContractTable from "./ui/tables/ProblematicContractTable.vue";

defineOptions({
  name: "DashboardPage",
});

const INDICATORS = {
  contractDiff: "1 индикатор",
  pairs: "2 индикатор",
  problematicContracts: "3 индикатор",
} as const;

const tab = useRouteQuery<keyof typeof INDICATORS | undefined>("tab");
</script>

<template>
  <PageWrapper>
    <template #title>Dashboard</template>
    <Tabs v-model="tab" default-value="contractDiff">
      <TabsList class="mb-4 grid w-full grid-cols-3">
        <template v-for="[key, value] in Object.entries(INDICATORS)" :key="key">
          <TabsTrigger :value="key"> {{ value }} </TabsTrigger>
        </template>
      </TabsList>
      <TabsContent :value="'contractDiff'">
        <ContractDiffTable />
      </TabsContent>
      <TabsContent :value="'pairs'">
        <PairsTable />
      </TabsContent>
      <TabsContent :value="'problematicContracts'">
        <ProblematicContractTable />
      </TabsContent>
    </Tabs>
  </PageWrapper>
</template>
