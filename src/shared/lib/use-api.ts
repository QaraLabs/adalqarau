import ky, { type KyRequest } from "ky";
import { useUserStore } from "@/shared/stores/user";
import { useLogout } from "@/shared/lib/use-logout";
import { SERVER_URL } from "@/shared/config";

const api = ky.create({
  prefixUrl: SERVER_URL,
  headers: {
    Accept: "application/json",
    "Content-Type": "application/json",
  },
});

const setAuthHeader = (request: KyRequest, token: string) => {
  request.headers.set("Authorization", `Bearer ${token}`);
};

const usersApi = api.extend({
  hooks: {
    beforeRequest: [
      (request) => {
        const userStore = useUserStore();

        setAuthHeader(request, userStore.accessToken);
      },
    ],
    afterResponse: [
      async (request, options, response) => {
        if (response.status === 401) {
          const userStore = useUserStore();

          try {
            const response = await api
              .post<{
                accessToken: string;
                refreshToken: string;
                expiresIn: string;
                regions: number[];
              }>("v1/auth/refresh", {
                json: { refreshToken: userStore.refreshToken },
              })
              .json();

            setAuthHeader(request, response.accessToken);

            userStore.setTokens(response.accessToken, response.refreshToken);

            return ky(request);
          } catch (error) {
            console.log(error);
            
            const { logout } = useLogout();

            logout();
          }
        }
      },
    ],
  },
});

export const useApi = () => {
  const login = async (username: string, password: string) => {
    return api
      .post<{
        accessToken: string;
        refreshToken: string;
        expiresIn: string;
        regions: number[];
      }>("v1/auth/login", {
        json: {
          username,
          password,
        },
      })
      .json();
  };

  const fetchContractDiff = async (options: {
    page: string;
    searchText?: string;
    year?: string;
    faktTradeMethod?: string;
    sortCriteria?: {
      sortField: string;
      sortOrder: string;
      indicator: string;
    }[];
  }) => {
    return usersApi
      .post<{
        contractDiffs: ContractDiff[];
        page: {
          totalPages: number;
        };
      }>("v1/contract_diffs", {
        json: options,
      })
      .json();
  };
  const fetchContractDiffTradeMethods = async () => {
    return usersApi
      .get<{
        faktTradeMethods: string[];
      }>("v1/contract_diff/fakt_trade_methods")
      .json();
  };
  const updateContractDiff = async (options: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return usersApi
      .post<"OK">("v1/contract_diff/update", {
        json: options,
      })
      .json();
  };

  const fetchPairs = async (options: {
    page: string;
    searchText?: string;
    year?: string;
    sortCriteria?: {
      sortField: string;
      sortOrder: string;
      indicator: string;
    }[];
  }) => {
    return usersApi
      .post<{
        pairs: CustomerSupplierPair[];
        page: {
          totalPages: number;
        };
      }>("v1/customer_supplier_pairs", {
        json: options,
      })
      .json();
  };
  const updatePairs = async (options: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return usersApi
      .post<"OK">("v1/customer_supplier_pair/update", {
        json: options,
      })
      .json();
  };

  const fetchProblematicContracts = async (options: {
    page: string;
    searchText?: string;
    year?: string;
    faktTradeMethod?: string;
    sortCriteria?: {
      sortField: string;
      sortOrder: string;
      indicator: string;
    }[];
  }) => {
    return usersApi
      .post<{
        contracts: ProblematicContract[];
        page: {
          totalPages: number;
        };
      }>("v1/problematic_contracts", {
        json: options,
      })
      .json();
  };
  const updateProblematicContract = async (options: {
    id: string;
    status: IndicatorStatus;
    reason?: string;
  }) => {
    return usersApi
      .post<"OK">("v1/problematic_contract/update", {
        json: options,
      })
      .json();
  };

  const createUnload = async (options: {
    author: string;
    priority: UnloadPriority;
    indicator: UnloadIndicator;
    isFetchAll: boolean;
    searchText: string;
    page?: number;
    limit?: number;
  }) => {
    return usersApi
      .post<{
        unloadId: string;
      }>("v1/unload", {
        json: {
          priority: options.priority,
          indicator: options.indicator,
          author: options.author,
          request: {
            page: options.page,
            limit: options.limit,
            isFetchAll: options.isFetchAll,
            searchText: options.searchText,
          },
        },
      })
      .json();
  };
  const getAllUnloads = async (author: string) => {
    return usersApi
      .get<{
        unloads: Unload[];
      }>(`v1/unload/${author}`)
      .json();
  };
  const getUnload = async (unloadId: string) => {
    return usersApi
      .get<{
        url: string;
      }>(`v1/unload/download/${unloadId}`)
      .json();
  };
  const cancelUnload = async (unloadId: string) => {
    return usersApi
      .post<{
        unloadId: string;
      }>(`v1/unload/${unloadId}/cancel`)
      .json();
  };

  return {
    login,
    fetchContractDiff,
    fetchContractDiffTradeMethods,
    updateContractDiff,
    fetchPairs,
    updatePairs,
    fetchProblematicContracts,
    updateProblematicContract,
    createUnload,
    getAllUnloads,
    getUnload,
    cancelUnload,
  };
};

export type Company = {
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
  customerBin: string;
  supplierBin: string;
  customer: Company;
  supplier: Company;
  contractCount: number;
  faktTradeMethod: string;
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
  faktTradeMethod: string;
};

export type IndicatorStatus =
  | "IN_REVIEW"
  | "IN_PROGRESS"
  | "DONE"
  | "CANCELLED";

export type UnloadPriority =
  | "PRIORITY_UNKNOWN"
  | "PRIORITY_LOW"
  | "PRIORITY_MEDIUM"
  | "PRIORITY_HIGH";

export type UnloadIndicator =
  | "INDICATOR_CONTRACT_DIFFS"
  | "INDICATOR_CUSTOMER_SUPPLIER_PAIRS"
  | "INDICATOR_PROBLEMATIC_CONTRACTS";

export type SortIndicator =
  | "CONTRACT_DIFF"
  | "CUSTOMER_SUPPLIER_PAIR"
  | "PROBLEMATIC_CONTRACT";

export type UnloadStatus =
  | "UNLOAD_STATUS_UNKNOWN"
  | "UNLOAD_STATUS_CREATED"
  | "UNLOAD_STATUS_IN_PROGRESS"
  | "UNLOAD_STATUS_COMPLETED"
  | "UNLOAD_STATUS_FAILED"
  | "UNLOAD_STATUS_CANCELLED";

export type Unload = {
  unloadId: string;
  author: string;
  indicator: UnloadIndicator;
  priority: UnloadPriority;
  request: {
    page: number;
    limit: number;
    isFetchAll: boolean;
    searchText: string;
  };
  status: UnloadStatus;
  createdAt: string;
  updatedAt: string;
};
