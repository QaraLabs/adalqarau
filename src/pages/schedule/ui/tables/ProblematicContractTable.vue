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

const { problematicContracts, fetchProblematicContracts, totalPages } =
  useDaca();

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

watch(
  () => route.query.page,
  (newPage) => {
    const page = parseInt(newPage as string, 10) || 1;
    currentPage.value = page;
    fetchProblematicContracts(page);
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
    fetchProblematicContracts(currentPage.value, sortField, sortOrder);
  },
  { immediate: true },
);

watch(
  () => route.query.sortOrder,
  (newSortOrder) => {
    currentSort.value = `${route.query.sortField || "ID"}_${newSortOrder}`;
    fetchProblematicContracts(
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
      fetchProblematicContracts(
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
  
  fetchProblematicContracts(
    1,
    route.query.sortField as string || "ID",
    route.query.sortOrder as string || "ASCENDING",
    searchText.value
  );
}

onMounted(() => {
  fetchProblematicContracts(1);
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
      v-if="problematicContracts"
      class="w-[67.9vw] border-2 border-foreground text-xs"
    >
      <thead>
        <tr class="bg-background">
          <th
            class="w-[8vw] cursor-pointer border border-foreground p-2"
            @click="setSort('ID')"
          >
            ID
          </th>
          <th
            class="w-[12vw] cursor-pointer border border-foreground p-2"
            @click="setSort('CONTRACT_NUMBER_SYS')"
          >
            Номер контракта
          </th>
          <th
            class="w-[10vw] cursor-pointer border border-foreground p-2"
            @click="setSort('CRDATE')"
          >
            Дата создания
          </th>
          <th
            class="w-[10vw] cursor-pointer border border-foreground p-2"
            @click="setSort('PAY_DATE')"
          >
            Дата оплаты
          </th>
          <th
            class="w-[10vw] cursor-pointer border border-foreground p-2"
            @click="setSort('PAY_SUM')"
          >
            Сумма оплаты
          </th>
          <th class="w-[15vw] border border-foreground p-2">Типы актов</th>
          <th class="w-[15vw] border border-foreground p-2">BIN Заказчика</th>
          <th class="w-[15vw] border border-foreground p-2">BIN Исполнителя</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="contract in problematicContracts"
          :key="contract.id"
          class="even:bg-background"
        >
          <td class="border p-2">{{ contract.id }}</td>
          <td class="border p-2">
            <Link :to="handleContractLink(contract.id)" hover>
              {{ contract.contractNumberSys }}
            </Link>
          </td>
          <td class="border p-2">
            {{ formatDate(contract.crdate, "extraShortDate") }}
          </td>
          <td class="border p-2">
            {{ formatDate(contract.payDate, "extraShortDate") }}
          </td>
          <td class="border p-2">{{ contract.paySum }}</td>
          <td class="border p-2">{{ contract.actTypes.join(", ") }}</td>
          <td v-if="contract.customer" class="border p-2">
            <Link :to="handleCompanyLink(contract.customer.pid)" hover>
              {{ contract.customer.bin }}
            </Link>
          </td>
          <td v-if="contract.supplier" class="border p-2">
            <Link :to="handleCompanyLink(contract.supplier.pid)" hover>
              {{ contract.supplier.bin }}
            </Link>
          </td>
        </tr>
      </tbody>
    </table>

    <div class="mt-4 flex items-center justify-center space-x-2">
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
