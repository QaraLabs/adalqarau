import ky, { type KyRequest } from "ky";
import qs from "query-string";
import { useUserStore } from "@/shared/stores/user";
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

            userStore.logout();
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
    sortField: string;
    sortOrder: string;
    searchText?: string;
    year?: string;
  }) => {
    return usersApi
      .get<{
        contractDiffs: ContractDiff[];
        page: {
          totalPages: number;
        };
      }>("v1/contract_diff", {
        searchParams: qs.stringify(options),
      })
      .json();
  };

  const fetchPairs = async (options: {
    page: string;
    sortField: string;
    sortOrder: string;
    searchText?: string;
    year?: string;
  }) => {
    return usersApi
      .get<{
        pairs: CustomerSupplierPair[];
        page: {
          totalPages: number;
        };
      }>("v1/customer_supplier_pair", {
        searchParams: qs.stringify(options),
      })
      .json();
  };

  const fetchProblematicContracts = async (options: {
    page: string;
    sortField: string;
    sortOrder: string;
    searchText?: string;
    year?: string;
  }) => {
    return usersApi
      .get<{
        contracts: ProblematicContract[];
        page: {
          totalPages: number;
        };
      }>("v1/problematic_contract", {
        searchParams: qs.stringify(options),
      })
      .json();
  };

  return {
    login,
    fetchContractDiff,
    fetchPairs,
    fetchProblematicContracts,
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
  faktTradeMethod: string;
};
