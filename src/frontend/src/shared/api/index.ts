import createClient from "openapi-fetch";
import { useUserStore } from "@/shared/stores/user";
import router from "@/app/router";
import { RouteName } from "@/shared/router/pages";
import { API } from "../config";
import type { paths, components } from "./schema";
import type {
  APIError,
  ContractFragmentationFaktTradeMethodsResponse,
  ContractFragmentationRequest,
  ContractFragmentationYearsResponse,
  ContractFragmentationsResponse,
  SortIndicator,
  UpdateContractFragmentationRequest,
} from "./models";

export class HTTPException extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

class APIClient {
  private client;
  private refreshPromise: Promise<boolean> | null = null;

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

        const method = request.method.toUpperCase();
        if (method !== "GET" && method !== "HEAD") {
          request.headers.set("Content-Type", "application/json");
        }

        return request;
      },
      onResponse: async ({ request, response }) => {
        const userStore = useUserStore();

        if (response.status === 401) {
          const requestURL = request.url;
          const isRefreshRequest = requestURL.includes("/v1/auth/refresh");
          const alreadyRetried = request.headers.get("x-auth-retried") === "1";

          if (userStore.authorized && !isRefreshRequest && !alreadyRetried) {
            const refreshed = await this.refreshAccessToken();
            if (refreshed) {
              const retryHeaders = new Headers(request.headers);
              retryHeaders.set(
                "Authorization",
                `Bearer ${useUserStore().accessToken}`,
              );
              retryHeaders.set("x-auth-retried", "1");

              const retriedRequest = new Request(request, {
                headers: retryHeaders,
              });

              return fetch(retriedRequest);
            }
          }

          if (userStore.authorized) {
            userStore.logout();
            router.push({ name: RouteName.Login });
          }

          return response;
        }

        // Check for token expiration error in response body
        if (!response.ok && userStore.authorized) {
          try {
            const clonedResponse = response.clone();
            const body = await clonedResponse.json();
            if (
              body?.message?.includes("token is expired") ||
              body?.message?.includes("token has invalid claims")
            ) {
              userStore.logout();
              router.push({ name: RouteName.Login });
            }
          } catch {
            // Not JSON or parse error - ignore
          }
        }

        return response;
      },
    });
  }

  private async refreshAccessToken(): Promise<boolean> {
    if (this.refreshPromise) {
      return this.refreshPromise;
    }

    this.refreshPromise = (async () => {
      const userStore = useUserStore();

      if (!userStore.refreshToken) {
        return false;
      }

      const { data, error, response } = await this.client.POST(
        "/v1/auth/refresh",
        {
          body: {
            refreshToken: userStore.refreshToken,
          },
        },
      );

      if (
        error ||
        !response.ok ||
        !data?.accessToken ||
        !data?.refreshToken ||
        !data?.user
      ) {
        return false;
      }

      userStore.login(data.accessToken, data.refreshToken, data.user);
      return true;
    })();

    try {
      return await this.refreshPromise;
    } finally {
      this.refreshPromise = null;
    }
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

  authRefresh(
    body: paths["/v1/auth/refresh"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/auth/refresh", { body }));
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

  getContractSumIncreases(
    body: paths["/v1/contract_sum_increase"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(
      this.client.POST("/v1/contract_sum_increase", { body }),
    );
  }

  updateContractSumIncrease(
    body: components["schemas"]["contract_sum_increase.v1.UpdateContractSumIncreaseRequest"],
  ) {
    return this.request(
      this.client.POST("/v1/contract_sum_increase/update", { body }),
    );
  }

  getContractSumIncreaseByRootIds(
    params: paths["/v1/contract_sum_increase/root_contract_ids"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/contract_sum_increase/root_contract_ids", {
        params: { query: params },
      }),
    );
  }

  getFaktTradeMethods() {
    return this.request(
      this.client.GET("/v1/contract_sum_increase/fakt_trade_methods"),
    );
  }

  getContractFragmentations(body: ContractFragmentationRequest) {
    return this.request<ContractFragmentationsResponse>(
      this.client.POST("/v1/contract_fragmentation", { body }),
    );
  }

  updateContractFragmentation(body: UpdateContractFragmentationRequest) {
    return this.request(
      this.client.POST("/v1/contract_fragmentation/update", { body }),
    );
  }

  getContractFragmentationFaktTradeMethods() {
    return this.request<ContractFragmentationFaktTradeMethodsResponse>(
      this.client.GET("/v1/contract_fragmentation/fakt_trade_methods"),
    );
  }

  getContractFragmentationYears() {
    return this.request<ContractFragmentationYearsResponse>(
      this.client.GET("/v1/contract_fragmentation/years"),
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

  createCompanyReport(bin: string, indicators: SortIndicator[] = []) {
    return this.request<{ url: string }>(
      this.client.POST("/v1/company_indicators/{bin}/report", {
        params: { path: { bin } },
        body: { indicators },
      }),
    );
  }

  getSuperDumpingContracts(
    body: paths["/v1/super_dumping"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/super_dumping", { body }));
  }

  updateSuperDumping(
    body: components["schemas"]["super_dumping.v1.UpdateSuperDumpingRequest"],
  ) {
    return this.request(this.client.POST("/v1/super_dumping/update", { body }));
  }

  getMinimalDumpingContracts(
    body: paths["/v1/minimal_dumping"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/minimal_dumping", { body }));
  }

  updateMinimalDumping(
    body: components["schemas"]["minimal_dumping.v1.UpdateMinimalDumpingRequest"],
  ) {
    return this.request(
      this.client.POST("/v1/minimal_dumping/update", { body }),
    );
  }

  getAcceleratedPayments(
    body: paths["/v1/accelerated_payments"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/accelerated_payments", { body }));
  }

  updateAcceleratedPayment(
    body: components["schemas"]["accelerated_payments.v1.UpdateAcceleratedPaymentRequest"],
  ) {
    return this.request(
      this.client.POST("/v1/accelerated_payments/update", { body }),
    );
  }

  getPartnershipIntensities(
    body: paths["/v1/partnership_intensity"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(
      this.client.POST("/v1/partnership_intensity", { body }),
    );
  }

  updatePartnershipIntensity(
    body: components["schemas"]["partnership_intensity.v1.UpdatePartnershipIntensityRequest"],
  ) {
    return this.request(
      this.client.POST("/v1/partnership_intensity/update", { body }),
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

  searchCompanies(
    query: paths["/v1/company_indicators/search"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/company_indicators/search", {
        params: { query: query || {} },
      }),
    );
  }

  getJointBidders(
    body: paths["/v1/joint_bidders"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(this.client.POST("/v1/joint_bidders", { body }));
  }

  updateJointBidder(
    body: components["schemas"]["joint_bidders.v1.UpdateJointBidderRequest"],
  ) {
    return this.request(this.client.POST("/v1/joint_bidders/update", { body }));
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

  getCompanyReports(
    params?: paths["/v1/admin/company-reports"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/admin/company-reports", {
        params: { query: params || {} },
      }),
    );
  }

  deleteCompanyReport(id: string) {
    return this.request(
      this.client.DELETE("/v1/admin/company-reports/{id}", {
        params: { path: { id } },
      }),
    );
  }

  getUnloads(
    params?: paths["/v1/admin/unloads"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/admin/unloads", {
        params: { query: params || {} },
      }),
    );
  }

  deleteUnload(id: string) {
    return this.request(
      this.client.DELETE("/v1/admin/unloads/{id}", {
        params: { path: { id } },
      }),
    );
  }

  clearAllExports() {
    return this.request(
      this.client.POST("/v1/admin/exports/clear", { body: {} }),
    );
  }

  getRefreshStatuses() {
    return this.request(this.client.GET("/v1/admin/refresh/statuses"));
  }

  triggerRefresh(
    target: paths["/v1/admin/refresh/{target}"]["post"]["parameters"]["path"]["target"],
  ) {
    return this.request(
      this.client.POST("/v1/admin/refresh/{target}", {
        params: { path: { target } },
        body: { target },
      }),
    );
  }

  // Home Service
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
  // === Унифицированный метод для получения годов индикаторов ===
  getIndicatorYears(
    indicator:
      | "CONTRACT_SUM_INCREASE"
      | "CONTRACT_FRAGMENTATION"
      | "SUPER_DUMPING"
      | "MINIMAL_DUMPING"
      | "ACCELERATED_PAYMENTS"
      | "JOINT_BIDDERS",
  ) {
    const paths = {
      CONTRACT_SUM_INCREASE: "/v1/contract_sum_increase/years",
      CONTRACT_FRAGMENTATION: "/v1/contract_fragmentation/years",
      SUPER_DUMPING: "/v1/super_dumping/years",
      MINIMAL_DUMPING: "/v1/minimal_dumping/years",
      ACCELERATED_PAYMENTS: "/v1/accelerated_payments/years",
      JOINT_BIDDERS: "/v1/joint_bidders/years",
    } as const;
    return this.request(this.client.GET(paths[indicator]));
  }

  // === Visualization API ===
  getMarketStats(
    params?: paths["/v1/visualization/market-stats"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/visualization/market-stats", {
        params: { query: params || {} },
      }),
    );
  }

  getTenderCompetition(
    params?: paths["/v1/visualization/tender-competition"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/visualization/tender-competition", {
        params: { query: params || {} },
      }),
    );
  }

  getTenderDistribution(
    params?: paths["/v1/visualization/tender-distribution"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/visualization/tender-distribution", {
        params: { query: params || {} },
      }),
    );
  }

  getIndicatorsByRegion(
    params?: paths["/v1/visualization/indicators-by-region"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/visualization/indicators-by-region", {
        params: { query: params || {} },
      }),
    );
  }

  getIndicatorsByYear(
    params?: paths["/v1/visualization/indicators-by-year"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/visualization/indicators-by-year", {
        params: { query: params || {} },
      }),
    );
  }

  getRegionalTrends(
    params: paths["/v1/visualization/regional-trends"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/visualization/regional-trends", {
        params: { query: params },
      }),
    );
  }

  getProcurementByTradeMethod(
    params?: paths["/v1/visualization/procurement-by-trade-method"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/visualization/procurement-by-trade-method", {
        params: { query: params || {} },
      }),
    );
  }

  getHighRiskCobidders(
    params?: paths["/v1/visualization/high-risk-cobidders"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/visualization/high-risk-cobidders", {
        params: { query: params || {} },
      }),
    );
  }

  getIndicatorStatusDistribution(
    params?: paths["/v1/visualization/indicator-status-distribution"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/v1/visualization/indicator-status-distribution", {
        params: { query: params || {} },
      }),
    );
  }

  // Suspicious Contracts
  getSuspiciousContracts(
    params?: paths["/private/suspicious-contracts"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET("/private/suspicious-contracts", {
        params: { query: params || {} },
      }),
    );
  }

  getSuspiciousContractScoreHistory(
    path: paths["/private/suspicious-contracts/{contractId}/score-history"]["get"]["parameters"]["path"],
    query?: paths["/private/suspicious-contracts/{contractId}/score-history"]["get"]["parameters"]["query"],
  ) {
    return this.request(
      this.client.GET(
        "/private/suspicious-contracts/{contractId}/score-history",
        {
          params: { path, query: query || {} },
        },
      ),
    );
  }

  getCompanyGraph(
    body: paths["/v1/visualization/company-graph"]["post"]["requestBody"]["content"]["application/json"],
  ) {
    return this.request(
      this.client.POST("/v1/visualization/company-graph", { body }),
    );
  }
}

export const api = new APIClient();

export * from "./models";

declare module "@tanstack/vue-query" {
  interface Register {
    defaultError: HTTPException;
  }
}
