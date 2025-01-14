<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Link } from "@/shared/ui/link";
import { Button } from "@/shared/ui/button";
import {
  handleCompanyLink,
  handleContractLink,
  formatDate,
} from "@/shared/lib/helpers";
import { useDaca } from "../lib/use-daca";

const { contractDiffs, fetchContractDiff, totalPages } = useDaca();

const currentPage = ref<number>(1);
const currentSort = ref<string | null>(null);
const searchText = ref<string>("");


const route = useRoute();
const router = useRouter();

function setSort(sortField: string) {
  const sortOrder =
    currentSort.value?.startsWith(sortField) &&
    currentSort.value.includes("ASCENDING")
      ? "DESCENDING"
      : "ASCENDING";
  currentSort.value = `${sortField}_${sortOrder}`;

  router.push({ query: { ...route.query, sortField, sortOrder } });
}

function goToPage(page: number) {
  router.push({ query: { ...route.query, page: String(page) } });
}

function formatPercentage(value: number) {
  return value === 1 ? "100%" : value.toFixed(2) + "%";
}

watch(
  () => route.query.page,
  (newPage) => {
    const page = parseInt(newPage as string, 10) || 1;
    currentPage.value = page;
    fetchContractDiff(page);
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
    fetchContractDiff(currentPage.value, sortField, sortOrder);
  },
  { immediate: true },
);

watch(
  () => route.query.sortOrder,
  (newSortOrder) => {
    currentSort.value = `${route.query.sortField || "ID"}_${newSortOrder}`;
    fetchContractDiff(
      currentPage.value,
      typeof route.query.sortField === "string" ? route.query.sortField : "ID",
      typeof route.query.sortOrder === "string"
        ? route.query.sortOrder
        : "ASCENDING",
    );
  },
  { immediate: true },
);

watch(
  () => route.query.searchText,
  (newSearchText) => {
    if (typeof newSearchText === "string") {
      searchText.value = newSearchText;
      fetchContractDiff(
        currentPage.value,
        route.query.sortField as string || "ID",
        route.query.sortOrder as string || "ASCENDING",
        newSearchText
      );
    }
  },
  { immediate: true },
);

function handleSearch() {
  router.push({ 
    query: { 
      ...route.query,
      searchText: searchText.value,
      page: '1'
    } 
  });
  
  fetchContractDiff(
    1,
    route.query.sortField as string || "ID",
    route.query.sortOrder as string || "ASCENDING",
    searchText.value
  );
}

onMounted(() => {
  fetchContractDiff(1);
});

onUnmounted(() => {
  router.push({ query: { undefined } });
});
</script>

<template>
  <div>
    <div class="mb-2 mt-2 flex items-center space-x-2">
      <input
        v-model="searchText"
        type="text"
        placeholder="Поиск..."
        class="rounded-sm border-2 border-foreground px-4 py-1"
        @keyup.enter="handleSearch"
      />
      <Button class="border-2 border-foreground" variant="outline" @click="handleSearch">Поиск</Button>
    </div>
    <table
      v-if="contractDiffs"
      class="w-[67.85vw] border-2 border-foreground text-xs"
    >
      <thead>
        <tr class="bg-background">
          <th
            class="w-[6vw] cursor-pointer border border-foreground p-2"
            @click="setSort('ID')"
          >
            ID
          </th>
          <th
            class="w-[6vw] cursor-pointer border border-foreground p-2"
            @click="setSort('LAST_ID')"
          >
            Last ID
          </th>
          <th
            class="w-[6vw] cursor-pointer border border-foreground p-2"
            @click="setSort('FIRST_ID')"
          >
            First ID
          </th>
          <th
            class="w-[10vw] cursor-pointer border border-foreground p-2"
            @click="setSort('CONTRACT_SUM_DIFF_PERCENT')"
          >
            Сумма контрактов (%)
          </th>
          <th
            class="w-[10vw] cursor-pointer border border-foreground p-2"
            @click="setSort('FAKT_SUM_DIFF_PERCENT')"
          >
            Фактическая сумма (%)
          </th>
          <th
            class="w-[8vw] cursor-pointer border border-foreground p-2"
            @click="setSort('CALCULATED_AT')"
          >
            Дата расчета
          </th>
          <th class="w-[15vw] border border-foreground p-2">BIN Заказчика</th>
          <th class="w-[15vw] border border-foreground p-2">BIN Исполнителя</th>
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
            <Link :to="handleContractLink(diff.lastId)" hover>
              {{ diff.lastId }}
            </Link>
          </td>
          <td class="border p-2">
            <Link :to="handleContractLink(diff.firstId)" hover>{{
              diff.firstId
            }}</Link>
          </td>
          <td class="border p-2">
            {{ formatPercentage(diff.contractSumDiffPercent) }}
          </td>
          <td class="border p-2">
            {{ formatPercentage(diff.faktSumDiffPercent) }}
          </td>
          <td class="border p-2">
            {{ formatDate(diff.calculatedAt, "extraShortDate") }}
          </td>
          <td class="border p-2">
            <Link :to="handleCompanyLink(diff.customer.pid)" hover>
              {{ diff.customer.bin }}
            </Link>
          </td>
          <td class="border p-2">
            <Link :to="handleCompanyLink(diff.supplier.pid)" hover>
              {{ diff.supplier.bin }}
            </Link>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-if="totalPages!=1" class="mt-4 flex items-center justify-center space-x-2">
      <div class="my-4 flex items-center justify-between gap-4">
        <Button
          variant="outline"
          :disabled="currentPage === 1"
          @click="() => goToPage(currentPage - 1)"
        >
          Предыдущая
        </Button>
        <span class="text-lg">
          Страница {{ currentPage }} (всего : {{ totalPages }})
        </span>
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
</template>
