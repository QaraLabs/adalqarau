import { ref } from "vue";
import { useUserStore } from "@/shared/stores/user";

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
  faktSumDiffPercent: number;
  calculatedAt: string;
  customerBin: string;
  supplierBin: string;
  customer: Company;
  supplier: Company;
  contractCount: number;
};

type ProblematicContract = {
  id: string;
  contractNumberSys: string;
  crdate: string;
  payDate: string;
  actTypes: string[];
  paySum: number;
  customer?: Company;
  supplier?: Company;
};

const pairs = ref<CustomerSupplierPair[] | null>(null);
const totalPages = ref<number>(1);
const contractDiffs = ref<ContractDiff[] | null>(null);
const problematicContracts = ref<ProblematicContract[] | null>(null);

const isFetching = ref(false);

// createasyncprocess
export function useDaca() {
  const userStore = useUserStore();

  async function fetchPairs(
    page: number = 1,
    sortField: string = "ID",
    sortOrder: string = "ASCENDING",
    searchText: string = ""
  ) {
    if (isFetching.value) return;
    isFetching.value = true;
    try {
      const response = await fetch(
        `https://daca-api.romanv.dev/v1/customer_supplier_pair?page=${page}&sortField=${sortField}&sortOrder=${sortOrder}&searchText=${searchText}`,
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${userStore.accessToken.trim()}`,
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
      problematicContracts.value = null;
    } catch (error) {
      console.error("Fetch error:", error);
    } finally {
      isFetching.value = false;
    }
  }

  // createasyncprocess
  const isFetchingDiffs = ref(false);

  async function fetchContractDiff(
    page: number = 1,
    sortField: string = "ID",
    sortOrder: string = "ASCENDING",
    searchText: string = "",
  ) {
    if (isFetchingDiffs.value) return;
    isFetchingDiffs.value = true;

    try {
      const response = await fetch(
        `https://daca-api.romanv.dev/v1/contract_diff?page=${page}&sortField=${sortField}&sortOrder=${sortOrder}&searchText=${searchText}`,
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${userStore.accessToken.trim()}`,
          },
        },
      );
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data = await response.json();
      contractDiffs.value = data.contractDiffs || null;
      totalPages.value = data.page?.totalPages || 1;
      pairs.value = null;
      problematicContracts.value = null;
    } catch (error) {
      console.error("Fetch error:", error);
    } finally {
      isFetchingDiffs.value = false;
    }
  }

  const isFetchingContracts = ref(false);
  async function fetchProblematicContracts(
    page: number = 1,
    sortField: string = "ID",
    sortOrder: string = "ASCENDING",
    searchText: string = ""
  ) {
    if (isFetchingContracts.value) return;
    isFetchingContracts.value = true;

    try {
      const response = await fetch(
        `https://daca-api.romanv.dev/v1/problematic_contract?page=${page}&sortField=${sortField}&sortOrder=${sortOrder}&searchText=${searchText}`,
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${userStore.accessToken.trim()}`,
          },
        },
      );
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data = await response.json();
      problematicContracts.value = data.contracts || null;
      totalPages.value = data.page?.totalPages || 1;
      pairs.value = null;
      contractDiffs.value = null;
    } catch (error) {
      console.error("Fetch error:", error);
    } finally {
      isFetchingContracts.value = false;
    }
  }

  return {
    fetchPairs,
    pairs,

    fetchContractDiff,
    contractDiffs,

    fetchProblematicContracts,
    problematicContracts,

    totalPages,
  };
}
