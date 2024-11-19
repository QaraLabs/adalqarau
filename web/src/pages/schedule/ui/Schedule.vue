<script setup lang="ts">
import { ref } from "vue";
import { Button } from "@/shared/ui/button";

const pairs = ref<CustomerSupplierPair[] | null>(null);
const contractDiffs = ref<ContractDiff[] | null>(null);

async function fetchContractDiff() {
  try {
    const response = await fetch("https://daca-api.romanv.dev/v1/contract_diff");
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    const data = await response.json();
    contractDiffs.value = data.contractDiffs;
    pairs.value = null;
  } catch (error) {
    console.error("Fetch error:", error);
  }
}

async function fetchPairs() {
  try {
    const response = await fetch(
      "https://daca-api.romanv.dev/v1/customer_supplier_pair",
    );
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    const data = await response.json();
    pairs.value = data.pairs;
    contractDiffs.value = null;
  } catch (error) {
    console.error("Fetch error:", error);
  }
}

type CustomerSupplierPair = {
  id: string;
  customerBin: string;
  supplierBin: string;
  count: number;
  customerPercentage: number;
  supplierPercentage: number;
};

type ContractDiff = {
  id: string;
  lastId: string;
  firstId: string;
  contractSumDiffPercent: number;
  contractSumWndsDiffPercent: number;
  faktSumDiffPercent: number;
  faktSumWndsDiffPercent: number;
  calculatedAt: string;
  lastContractUrl: string;
  firstContractUrl: string;
  customerBin: string;
  supplierBin: string;
};

fetchContractDiff();

defineOptions({
  name: "DashboardPage",
});
</script>

<template>
  <div class="container">
    <h1 class="my-4 text-5xl">Dashboard</h1>
    <hr />
    <div class="my-20 block text-5xl md:hidden">
      Ток с компьютера, мобилки нет
    </div>
    <div class="hidden flex-col-reverse justify-between md:flex">
      <div class="w-full">
        <h1 class="my-4 text-3xl">
          Table of люди которым надо устроить проверку
        </h1>
        <div class="flex">
          <div
            class="h-full w-64 border-b-2 border-l-2 border-t-2 border-black"
          >
            <Button variant="outline" class="w-full" @click="fetchContractDiff">
              1 indicator
            </Button>
            <Button variant="outline" class="w-full" @click="fetchPairs">
              2 indicator
            </Button>
          </div>

          <table v-if="pairs" class="w-full border-2 border-black">
            <thead>
              <tr class="bg-background">
                <th class="border border-black p-2">ID</th>
                <th class="border border-black p-2">Customer BIN</th>
                <th class="border border-black p-2">Supplier BIN</th>
                <th class="border border-black p-2">Count</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="pair in pairs"
                :key="pair.id"
                class="even:bg-background"
              >
                <td class="border p-2">{{ pair.id }}</td>
                <td class="border p-2">{{ pair.customerBin }}</td>
                <td class="border p-2">{{ pair.supplierBin }}</td>
                <td class="border p-2">{{ pair.count }}</td>
              </tr>
            </tbody>
          </table>

          <table v-if="contractDiffs" class="w-full border-2 border-black">
            <thead>
              <tr class="bg-background">
                <th class="border border-black p-2">ID</th>
                <th class="border border-black p-2">First Contract</th>
                <th class="border border-black p-2">Last Contract</th>
                <th class="border border-black p-2">Sum Diff %</th>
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
