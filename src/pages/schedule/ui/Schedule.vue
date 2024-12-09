<script setup lang="ts">
import { Button } from "@/shared/ui/button";
import PairsTable from "./tables/PairsTable.vue";
import { usePairs } from "./lib/use-daca";

const { pairs, contractDiffs, fetchPairs, fetchContractDiff } = usePairs();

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
          <div class="h-full space-y-2">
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
                @click="fetchContractDiff"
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
            </div>
          </div>

          <template v-if="pairs">
            <PairsTable :pairs />
          </template>
          <table
            v-if="contractDiffs"
            class="w-[70vw] border-2 border-foreground"
          >
            <thead>
              <tr class="bg-background">
                <th class="border border-foreground p-2">ID</th>
                <th class="border border-foreground p-2">First Contract</th>
                <th class="border border-foreground p-2">Last Contract</th>
                <th class="border border-foreground p-2">Sum Diff %</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="diff in contractDiffs"
                :key="diff.id"
                class="even:bg-background"
              >
                <td class="border p-2">{{ diff.id }}</td>
                <td class="border p-2">
                  <a :href="diff.firstContractUrl" target="_blank">
                    {{ diff.firstId }}
                  </a>
                </td>
                <td class="border p-2">
                  <a :href="diff.lastContractUrl" target="_blank">
                    {{ diff.lastId }}
                  </a>
                </td>
                <td class="border p-2">
                  {{ diff.contractSumDiffPercent.toFixed(2) }}%
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>
