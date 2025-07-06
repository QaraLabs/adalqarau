import createClient, { type Middleware } from "openapi-fetch";
import { useUserStore } from "@/shared/stores/user";
import { API } from "../config";
import type { components, paths } from "./schema";

declare module "@tanstack/vue-query" {
  interface Register {
    defaultError: {
      code: number;
      message: string;
    };
  }
}

const client = createClient<paths>({
  baseUrl: API.url,
});

const authenticate: Middleware = {
  async onRequest({ request }) {
    const userStore = useUserStore();

    if (userStore.authorized) {
      request.headers.set("Authorization", `Bearer ${userStore.accessToken}`);
    }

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
  async onError({ error }) {
    console.log(error);

    return new Error("Oops, fetch failed");
  },
};

client.use(authenticate);

export { client };

export type User = components["schemas"]["auth.v1.User"];

export type Company =
  | components["schemas"]["shared.v1.Customer"]
  | components["schemas"]["shared.v1.Supplier"];

export type Contract = components["schemas"]["shared.v1.Contract"];

export type IndicatorStatus =
  components["schemas"]["contract_diff.v1.UpdateContractDiffRequest"]["status"];

export type Indicator =
  components["schemas"]["shared.v1.SortCriteria"]["indicator"];

export type SortOrder =
  components["schemas"]["shared.v1.SortCriteria"]["sortOrder"];

export type SortOptions = keyof components["schemas"]["shared.v1.SortOptions"];

export type UnloadPriority =
  components["schemas"]["unload_excel.v1.UnloadInfo"]["priority"];

export type UnloadIndicator =
  components["schemas"]["unload_excel.v1.UnloadInfo"]["indicator"];

export type UnloadStatus =
  components["schemas"]["unload_excel.v1.UnloadInfo"]["status"];

export type SortField =
  // shared
  | "ID"
  //
  | "FIRST_ID"
  | "LAST_ID"
  | "CONTRACT_SUM_DIFF_PERCENT"
  | "FAKT_SUM_DIFF_PERCENT"
  | "FAKT_TRADE_NAME"
  //
  | "CUSTOMER_PERCENTAGE"
  | "SUPPLIER_PERCENTAGE"
  | "COUNT"
  | "CUSTOMER_BIN"
  | "SUPPLIER_BIN"
  //
  | "CONTRACT_NUMBER_SYS"
  | "CRDATE"
  | "PAY_DATE"
  | "PAY_SUM"
  //
  | "DUMPING_PERCENTAGE"
  | "TOTAL_PLANNED_SUM"
  | "TOTAL_CONTRACT_SUM";
