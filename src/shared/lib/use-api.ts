import qs from "query-string";
import { useUserStore } from "@/shared/stores/user";

export const useApi = () => {
  const API_URL = "https://daca-api.romanv.dev";

  const userStore = useUserStore();

  const fetchContractDiff = async (options: {
    page: string;
    sortField: string;
    sortOrder: string;
    searchText?: string;
    year?: string;
  }) => {
    const response = await fetch(
      `${API_URL}/v1/contract_diff?` + qs.stringify(options),
      {
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${userStore.accessToken.trim()}`,
        },
      },
    );

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    return (await response.json()) as {
      contractDiffs: ContractDiff[];
      page: {
        totalPages: number;
      };
    };
  };

  const fetchPairs = async (options: {
    page: string;
    sortField: string;
    sortOrder: string;
    searchText?: string;
    year?: string;
  }) => {
    const response = await fetch(
      `${API_URL}/v1/customer_supplier_pair?` + qs.stringify(options),
      {
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${userStore.accessToken.trim()}`,
        },
      },
    );

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    return (await response.json()) as {
      pairs: CustomerSupplierPair[];
      page: {
        totalPages: number;
      };
    };
  };

  const fetchProblematicContracts = async (options: {
    page: string;
    sortField: string;
    sortOrder: string;
    searchText?: string;
    year?: string;
  }) => {
    const response = await fetch(
      `${API_URL}/v1/problematic_contract?` + qs.stringify(options),
      {
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${userStore.accessToken.trim()}`,
        },
      },
    );

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    return (await response.json()) as {
      contracts: ProblematicContract[];
      page: {
        totalPages: number;
      };
    };
  };

  const login = async (username: string, password: string) => {
    const response = await fetch(`${API_URL}/v1/auth/login`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        username,
        password,
      }),
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    return (await response.json()) as {
      accessToken: string;
      refreshToken: string;
    };
  };

  return {
    fetchContractDiff,
    fetchPairs,
    fetchProblematicContracts,
    login,
  };
};

type Company = {
  name: string;
  fullName: string;
  bin?: string;
  pid?: string;
};

export type ContractDiff = {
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
