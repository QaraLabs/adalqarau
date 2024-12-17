import { ref } from "vue";
import { useUserStore } from "@/shared/stores/user";

const pairs = ref<CustomerSupplierPair[] | null>(null);
const totalPages = ref<number>(1);
const contractDiffs = ref<ContractDiff[] | null>(null);

type Company = {
  pid: string;
  bin: string;
  name: string;
  fullName: string;
};

type CustomerSupplierPair = {
  id: string;
  customerBin: string;
  supplierBin: string;
  count: number;
  customerPercentage: number;
  supplierPercentage: number;
  customer: Company;
  supplier: Company;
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

const isFetching = ref(false);

// createasyncprocess
export function useDaca() {
  const userStore = useUserStore();

  async function fetchPairs(
    page: number = 1,
    sortField: string = "ID",
    sortOrder: string = "ASCENDING",
  ) {
    if (isFetching.value) return;
    isFetching.value = true;
    try {
      const response = await fetch(
        `https://daca-api.romanv.dev/v1/customer_supplier_pair?page=${page}&sortField=${sortField}&sortOrder=${sortOrder}`,
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${userStore.token.trim()}`,
          },
        },
      );
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data = await response.json();

      pairs.value = data.pairs || null;
      totalPages.value = data.page?.totalPages || 1;
      contractDiffs.value = null;
    } catch (error) {
      console.error("Fetch error:", error);
    } finally {
      isFetching.value = false;
    }
  }

  // createasyncprocess
  async function fetchContractDiff() {
    try {
      const response = await fetch(
        "https://daca-api.romanv.dev/v1/contract_diff",
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${userStore.token.trim()}`,
          },
        },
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

  return {
    pairs,
    totalPages,
    contractDiffs,
    fetchPairs,
    fetchContractDiff,
  };
}
