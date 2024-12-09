<script setup lang="ts">
import { ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Button } from "@/shared/ui/button";

const pairs = ref<CustomerSupplierPair[] | null>(null);
const contractDiffs = ref<ContractDiff[] | null>(null);

const currentPage = ref<number>(1);
const totalPages = ref<number>(1);
const currentSort = ref<string | null>(null);

const route = useRoute();
const router = useRouter();

async function fetchContractDiff() {
  try {
    const response = await fetch(
      "https://daca-api.romanv.dev/v1/contract_diff",
    );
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

function setSort(sortField: string) {
  const sortOrder =
    currentSort.value?.startsWith(sortField) &&
    currentSort.value.includes("ASCENDING")
      ? "DESCENDING"
      : "ASCENDING";
  currentSort.value = `${sortField}_${sortOrder}`;

  router.push({ query: { ...route.query, sortField, sortOrder } });
}

async function fetchPairs(
  page = 1,
  sortField: string = "ID",
  sortOrder: string = "ASCENDING",
) {
  try {
    const response = await fetch(
      `https://daca-api.romanv.dev/v1/customer_supplier_pair?page=${page}&sortField=${sortField}&sortOrder=${sortOrder}`,
    );
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    const data = await response.json();
    pairs.value = data.pairs;
    contractDiffs.value = null;
    totalPages.value = data.page.totalPages;
  } catch (error) {
    console.error("Fetch error:", error);
  }
}

function goToPage(page: number) {
  router.push({ query: { ...route.query, page: String(page) } });
}

watch(
  () => route.query.page,
  (newPage) => {
    const page = parseInt(newPage as string, 10) || 1;
    currentPage.value = page;
    fetchPairs(page);
  },
  { immediate: true },
);

watch(
  () => route.query.sortField,
  (newSortField) => {
    const sortField = typeof newSortField === "string" ? newSortField : "ID";
    const sortOrder =
      typeof route.query.sortOrder === "string"
        ? route.query.sortOrder
        : "ASCENDING";

    currentSort.value = `${sortField}_${sortOrder}`;
    fetchPairs(currentPage.value, sortField, sortOrder);
  },
  { immediate: true },
);
watch(
  () => route.query.sortOrder,
  (newSortOrder) => {
    currentSort.value = `${route.query.sortField || "ID"}_${newSortOrder}`;
    fetchPairs(
      currentPage.value,
      typeof route.query.sortField === "string" ? route.query.sortField : "ID",
      typeof route.query.sortOrder === "string"
        ? route.query.sortOrder
        : "ASCENDING",
    );
  },
  { immediate: true },
);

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

function formatPercentage(value: number) {
  return value === 1 ? "100%" : value.toFixed(2) + "%";
}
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
          <div class="h-full w-[16vw] space-y-2">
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
            <Button
              class="rounded-sm border-2 border-foreground text-lg"
              variant="ghost"
            >
              ←
            </Button>
          </div>

          <table v-if="pairs" class="w-full border-2 border-foreground">
            <thead>
              <tr class="bg-background">
                <th
                  class="w-[6vw] cursor-pointer border border-foreground p-2"
                  @click="setSort('ID')"
                >
                  ID
                </th>
                <th
                  class="w-[15vw] cursor-pointer border border-foreground p-2"
                  @click="setSort('CUSTOMER_BIN')"
                >
                  BIN Заказчика
                </th>
                <th
                  class="w-[17vw] cursor-pointer border border-foreground p-2"
                  @click="setSort('SUPPLIER_BIN')"
                >
                  BIN Исполнителя
                </th>
                <th
                  class="w-[10vw] cursor-pointer border border-foreground p-2"
                  @click="setSort('COUNT')"
                >
                  Количество
                </th>
                <th
                  class="w-[20vw] cursor-pointer border border-foreground p-2"
                  @click="setSort('CUSTOMER_PERCENTAGE')"
                >
                  Заказчик (%)
                </th>
                <th
                  class="w-[20vw] cursor-pointer border border-foreground p-2"
                  @click="setSort('SUPPLIER_PERCENTAGE')"
                >
                  Исполнитель (%)
                </th>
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
                <td class="border p-2">
                  {{ formatPercentage(pair.customerPercentage) }}
                </td>
                <td class="border p-2">
                  {{ formatPercentage(pair.supplierPercentage) }}
                </td>
              </tr>
            </tbody>
          </table>

          <table v-if="contractDiffs" class="w-full border-2 border-foreground">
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
        <div class="ml-[10vw] mt-4 flex items-center justify-center space-x-2">
          <div class="my-4 flex items-center justify-between gap-4">
            <Button
              variant="outline"
              :disabled="currentPage === 1"
              @click="() => goToPage(currentPage - 1)"
            >
              Предыдущая
            </Button>
            <span class="text-lg"
              >Страница {{ currentPage }} (всего : {{ totalPages }})</span
            >
            <Button
              variant="outline"
              :disabled="currentPage === totalPages"
              @click="() => goToPage(currentPage + 1)"
            >
              Следующая
            </Button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
