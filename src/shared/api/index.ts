import createClient from "openapi-fetch";
import { useUserStore } from "@/shared/stores/user";
import { API } from "../config";
import type { paths, components } from "./schema";
import type { APIError } from "./models";

export class HTTPException extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

class APIClient {
  private client;

  constructor() {
    this.client = createClient<paths>({ baseUrl: API.url });

    this.client.use({
      async onRequest({ request }) {
        const userStore = useUserStore();

        if (userStore.authorized) {
          request.headers.set(
            "Authorization",
            `Bearer ${userStore.accessToken}`,
          );
        }

        request.headers.set("Content-Type", "application/json");

        return request;
      },
      async onResponse({ response }) {
        if (response.status === 401) {
          const userStore = useUserStore();

          if (userStore.authorized) {
            userStore.logout();
            return;
          }
        }

        return response;
      },
    });
  }

  private async request<T>(
    apiCall: Promise<{ data?: T; error?: unknown; response: Response }>,
  ) {
    const { data, error, response } = await apiCall;

    if (error || !response.ok) {
      const err = error as APIError;

      throw new HTTPException(
        err.data?.humanReadable || err.error,
        response.status,
      );
    }

    return data as T;
  }

  authLogin(
    body: paths["/v1/auth/login"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/auth/login", { body }));
  }

  authValidate(
    body: paths["/v1/auth/validate"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/auth/validate", { body }));
  }

  authRegister(
    body: paths["/v1/auth/register"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/auth/register", { body }));
  }

  getUnloadsByLogin(
    params: paths["/v1/unload/{login}"]["get"]["parameters"]["path"],
  ) {
    return this.request(
      this.client.GET("/v1/unload/{login}", { params: { path: params } }),
    );
  }

  downloadUnload(
    params: paths["/v1/unload/download/{unloadId}"]["get"]["parameters"]["path"],
  ) {
    return this.request(
      this.client.GET("/v1/unload/download/{unloadId}", {
        params: { path: params },
      }),
    );
  }

  createUnload(
    body: paths["/v1/unload"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/unload", { body }));
  }

  cancelUnload(
    params: paths["/v1/unload/{unloadId}/cancel"]["post"]["parameters"]["path"],
  ) {
    return this.request(
      this.client.POST("/v1/unload/{unloadId}/cancel", {
        params: { path: params },
        body: params,
      }),
    );
  }

  getContractDiffs(
    body: paths["/v1/contract_diffs"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/contract_diffs", { body }));
  }

  updateContractDiff(
    body: components["schemas"]["contract_diff.v1.UpdateContractDiffRequest"],
  ) {
    return this.request(this.client.POST("/v1/contract_diff/update", { body }));
  }

  getContractDiffByRootIds(
    params: paths["/v1/contract_diff/root_contract_ids"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/contract_diff/root_contract_ids", {
        params: { query: params },
      }),
    );
  }

  getFaktTradeMethods() {
    return this.request(
      this.client.GET("/v1/contract_diff/fakt_trade_methods"),
    );
  }

  health() {
    return this.request<{
      component: {
        name: string;
        version: string;
      };
      failures: Record<string, string>;
      status: string;
      system: string | null;
      timestamp: string;
    }>(
      // @ts-expect-error /health endpoint not in OpenAPI schema
      this.client.request("get", "/health", {
        params: { query: {} },
      }) as Promise<{
        data?: {
          component: {
            name: string;
            version: string;
          };
          failures: Record<string, string>;
          status: string;
          system: string | null;
          timestamp: string;
        };
        error?: unknown;
        response: Response;
      }>,
    );
  }

  getDumpingContracts(
    body: paths["/v1/contract_diffs"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/dumping_contracts", { body }));
  }

  updateDumpingContract(
    body: components["schemas"]["contract_diff.v1.UpdateContractDiffRequest"],
  ) {
    return this.request(
      this.client.POST("/v1/dumping_contract/update", { body }),
    );
  }

  getMinimalDumpingContracts(
    body: paths["/v1/contract_diffs"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(
      this.client.POST("/v1/minimal_dumping_contracts", { body }),
    );
  }

  updateMinimalDumpingContract(
    body: components["schemas"]["contract_diff.v1.UpdateContractDiffRequest"],
  ) {
    return this.request(
      this.client.POST("/v1/minimal_dumping_contract/update", { body }),
    );
  }

  getProblematicContracts(
    body: paths["/v1/contract_diffs"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(
      this.client.POST("/v1/problematic_contracts", { body }),
    );
  }

  updateProblematicContract(
    body: components["schemas"]["contract_diff.v1.UpdateContractDiffRequest"],
  ) {
    return this.request(
      this.client.POST("/v1/problematic_contract/update", { body }),
    );
  }

  getCustomerSupplierPairs(
    body: paths["/v1/contract_diffs"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(
      this.client.POST("/v1/customer_supplier_pairs", { body }),
    );
  }

  updateCustomerSupplierPair(
    body: components["schemas"]["contract_diff.v1.UpdateContractDiffRequest"],
  ) {
    return this.request(
      this.client.POST("/v1/customer_supplier_pair/update", { body }),
    );
  }

  connectTelegram(body: components["schemas"]["telegram.v1.ConnectRequest"]) {
    return this.request(
      this.client.POST("/v1/telegram/auth/connect", { body }),
    );
  }

  getCompanyIndicators(
    params: paths["/v1/company_indicators/{bin}"]["get"]["parameters"]["path"],
    query?: paths["/v1/company_indicators/{bin}"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/company_indicators/{bin}", {
        params: { path: params, query: query || {} },
      }),
    );
  }

  getCompanyIndicatorsSummary(
    params: paths["/v1/company_indicators/{bin}/summary"]["get"]["parameters"]["path"],
    query?: paths["/v1/company_indicators/{bin}/summary"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/company_indicators/{bin}/summary", {
        params: { path: params, query: query || {} },
      }),
    );
  }

  getFrequentCobidders(
    body: paths["/v1/frequent_cobidders"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/frequent_cobidders", { body }));
  }

  updateFrequentCobidder(
    body: components["schemas"]["frequent_cobidders.v1.UpdateFrequentCobidderRequest"],
  ) {
    return this.request(
      this.client.POST("/v1/frequent_cobidders/update", { body }),
    );
  }

  getUsers() {
    return this.request(this.client.GET("/v1/auth/users"));
  }

  adminChangePassword(username: string, newPassword: string) {
    return this.request(
      this.client.PUT("/v1/auth/users/{username}/password", {
        params: { path: { username } },
        body: { username, newPassword },
      }),
    );
  }

  deleteUser(username: string) {
    return this.request(
      this.client.DELETE("/v1/auth/users/{username}", {
        params: { path: { username } },
      }),
    );
  }

  updateUserRoles(
    username: string,
    roles: paths["/v1/auth/users/{username}/roles"]["put"]["requestBody"]["content"]["application/json"]["roles"],
  ) {
    return this.request(
      this.client.PUT("/v1/auth/users/{username}/roles", {
        params: { path: { username } },
        body: { username, roles },
      }),
    );
  }

  updateUserRegions(
    username: string,
    regions: paths["/v1/auth/users/{username}/regions"]["put"]["requestBody"]["content"]["application/json"]["regions"],
  ) {
    return this.request(
      this.client.PUT("/v1/auth/users/{username}/regions", {
        params: { path: { username } },
        body: { username, regions },
      }),
    );
  }

  updateUserName(username: string, name: string) {
    return this.request(
      this.client.PUT("/v1/auth/users/{username}/name", {
        params: { path: { username } },
        body: { username, name },
      }),
    );
  }

  searchUsers(
    params: paths["/v1/auth/users/search"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/auth/users/search", {
        params: { query: params },
      }),
    );
  }

  getTableStats() {
    return this.request(this.client.GET("/v1/admin/tables/stats"));
  }

  // Note: Requires schema regeneration (npm run openapi-local)
  getRecentUserActions(
    params?: paths["/v1/admin/user-actions"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/admin/user-actions", {
        params: { query: params || {} },
      }),
    );
  }

  // Home Service
  getIndicatorsSummary(
    params?: paths["/v1/home/indicators-summary"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/indicators-summary", {
        params: { query: params || {} },
      }),
    );
  }

  getMyTasks(
    params?: paths["/v1/home/my-tasks"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/my-tasks", {
        params: { query: params || {} },
      }),
    );
  }

  getMyActivity(
    params?: paths["/v1/home/my-activity"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/my-activity", {
        params: { query: params || {} },
      }),
    );
  }

  getRecentDecisions(
    params?: paths["/v1/home/recent-decisions"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/recent-decisions", {
        params: { query: params || {} },
      }),
    );
  }

  getAllTasks(
    params?: paths["/v1/home/all-tasks"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/all-tasks", {
        params: { query: params || {} },
      }),
    );
  }

  getTeamActivity(
    params?: paths["/v1/home/team-activity"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/team-activity", {
        params: { query: params || {} },
      }),
    );
  }

  getIndicatorsByYear(
    params?: paths["/v1/home/indicators-by-year"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/indicators-by-year", {
        params: { query: params || {} },
      }),
    );
  }

  getIndicatorsByRegion(
    params?: paths["/v1/home/indicators-by-region"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/indicators-by-region", {
        params: { query: params || {} },
      }),
    );
  }

  // Anomalous Prices
  getAnomalousPrices(
    body: paths["/v1/anomalous_prices"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/anomalous_prices", { body }));
  }

  updateAnomalousPrice(
    body: components["schemas"]["anomalous_prices.v1.UpdateAnomalousPriceRequest"],
  ) {
    return this.request(
      this.client.POST("/v1/anomalous_prices/update", { body }),
    );
  }

  getAnomalousPricesYears() {
    return this.request(this.client.GET("/v1/anomalous_prices/years"));
  }

  // === Унифицированный метод для получения годов индикаторов ===
  getIndicatorYears(
    indicator:
      | "CONTRACT_DIFF"
      | "DUMPING_CONTRACT"
      | "MINIMAL_DUMPING_CONTRACT"
      | "PROBLEMATIC_CONTRACT"
      | "FREQUENT_COBIDDERS",
  ) {
    const paths = {
      CONTRACT_DIFF: "/v1/contract_diff/years",
      DUMPING_CONTRACT: "/v1/dumping_contract/years",
      MINIMAL_DUMPING_CONTRACT: "/v1/minimal_dumping_contract/years",
      PROBLEMATIC_CONTRACT: "/v1/problematic_contract/years",
      FREQUENT_COBIDDERS: "/v1/frequent_cobidders/years",
    } as const;
    return this.request(this.client.GET(paths[indicator]));
  }

  // === Home Service Analytics ===
  getMarketStatsByYear(
    params?: paths["/v1/home/market-stats-by-year"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/market-stats-by-year", {
        params: { query: params || {} },
      }),
    );
  }

  getTenderCompetitionByYear(
    params?: paths["/v1/home/tender-competition-by-year"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/tender-competition-by-year", {
        params: { query: params || {} },
      }),
    );
  }

  getTenderParticipantDistribution(
    params?: paths["/v1/home/tender-participant-distribution"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/tender-participant-distribution", {
        params: { query: params || {} },
      }),
    );
  }

  getHighRiskCobiddersByYear(
    params?: paths["/v1/home/high-risk-cobidders-by-year"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/high-risk-cobidders-by-year", {
        params: { query: params || {} },
      }),
    );
  }

  getPartnershipByTradeMethod(
    params?: paths["/v1/home/partnership-by-trade-method"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/home/partnership-by-trade-method", {
        params: { query: params || {} },
      }),
    );
  }

  // === Unload All (Admin) ===
  getUnloadsAll() {
    return this.request(this.client.GET("/v1/unload/all"));
  }
}

export const api = new APIClient();

export * from "./models";

declare module "@tanstack/vue-query" {
  interface Register {
    defaultError: HTTPException;
  }
}
