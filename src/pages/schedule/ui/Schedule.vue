<script setup lang="ts">
import { Button } from "@/shared/ui/button";
import PairsTable from "./tables/PairsTable.vue";
import ContractDiffTable from "./tables/ContractDiffTable.vue";
import ProblematicContractTable from "./tables/ProblematicContractTable.vue";
import { useDaca } from "./lib/use-daca";

const {
  pairs,
  contractDiffs,
  problematicContracts,
  fetchPairs,
  fetchContractDiff,
  fetchProblematicContracts,
} = useDaca();

fetchContractDiff();

defineOptions({
  name: "DashboardPage",
});
</script>

<template>
  <div class="container">
    <h1 class="my-4 text-5xl">DACA</h1>
    <hr />
    <div class="my-20 block text-4xl lg:hidden">
      Недоступно на мобильном устройстве. <br /><br />
      Попробуйте повернуть устройство или воспользуйтесь компьютером
    </div>
    <div class="hidden flex-col-reverse justify-between lg:flex">
      <div class="mt-10 w-full">
        <div class="flex gap-2">
          <div class="h-full w-[15.75vw] space-y-2">
            <div class="flex justify-between">
              <Button
                class="rounded-sm border-2 border-foreground text-lg"
                variant="ghost"
              >
                ←
              </Button>
              <Button
                class="rounded-sm border-2 border-foreground"
                variant="ghost"
              >
                Скачать
              </Button>
            </div>
            <div class="rounded-sm border-2 border-foreground">
              <Button
                variant="ghost"
                class="w-full"
                :disabled="contractDiffs"
                @click="fetchContractDiff(1)"
              >
                1 индикатор
              </Button>
              <Button
                variant="ghost"
                class="w-full"
                :disabled="pairs"
                @click="fetchPairs(1)"
              >
                2 индикатор
              </Button>
              <Button
                variant="ghost"
                class="w-full"
                :disabled="problematicContracts"
                @click="fetchProblematicContracts(1)"
              >
                3 индикатор
              </Button>
            </div>
          </div>

          <template v-if="pairs">
            <PairsTable />
          </template>
          <template v-if="contractDiffs">
            <ContractDiffTable />
          </template>
          <template v-if="problematicContracts">
            <ProblematicContractTable />
          </template>
        </div>
      </div>
    </div>
  </div>
</template>
