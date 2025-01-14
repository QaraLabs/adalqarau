<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Link } from "@/shared/ui/link";
import { Button } from "@/shared/ui/button";
import { handleCompanyLink } from "@/shared/lib/helpers";
import { useDaca } from "../lib/use-daca";

const { pairs, fetchPairs, totalPages } = useDaca();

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

watch(
  () => route.query.searchText,
  (newSearchText) => {
    if (typeof newSearchText === "string") {
      searchText.value = newSearchText;
      fetchPairs(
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
  fetchPairs(
    1,
    route.query.sortField as string || "ID",
    route.query.sortOrder as string || "ASCENDING",
    searchText.value
  );
}

onMounted(() => {
  fetchPairs(1);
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
    <table v-if="pairs" class="w-[67.85vw] border-2 border-foreground">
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
        <tr v-for="pair in pairs" :key="pair.id" class="even:bg-background">
          <td class="border p-2">{{ pair.id }}</td>
          <td class="border p-2">
            <Link :to="handleCompanyLink(pair.customer.pid)" hover>
              {{ pair.customer.bin }}
            </Link>
          </td>
          <td class="border p-2">
            <Link :to="handleCompanyLink(pair.supplier.pid)" hover>
              {{ pair.supplier.bin }}
            </Link>
          </td>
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
