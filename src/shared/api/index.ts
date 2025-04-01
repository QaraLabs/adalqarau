import createClient, { type Middleware } from "openapi-fetch";
import { useUserStore } from "@/shared/stores/user";
import { useLogout } from "@/shared/lib/use-logout";
import { getServerURL } from "../lib/helpers";
import type { components, paths } from "./schema";

const client = createClient<paths>({
  baseUrl: getServerURL(),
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

      const { logout } = useLogout();

      const { data, error } = await client.POST("/v1/auth/refresh", {
        body: { refreshToken: userStore.refreshToken },
      });

      if (error) {
        logout();
        throw error;
      }

      userStore.setTokens(data.accessToken, data.refreshToken);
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

export type Company =
  | components["schemas"]["Customer"]
  | components["schemas"]["Supplier"];

export type Contract = components["schemas"]["Contract"];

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
  | "INDICATOR_ALL"
  | "INDICATOR_UNKNOWN"
  | "INDICATOR_CONTRACT_DIFFS"
  | "INDICATOR_CUSTOMER_SUPPLIER_PAIRS"
  | "INDICATOR_PROBLEMATIC_CONTRACTS";

export type SortIndicator =
  | "CONTRACT_DIFF"
  | "CUSTOMER_SUPPLIER_PAIR"
  | "PROBLEMATIC_CONTRACT"
  | "ALL"
  | "UNDEFINED";

export type SortOrder = "ASC" | "DESC";

export type UnloadStatus =
  | "UNLOAD_STATUS_UNKNOWN"
  | "UNLOAD_STATUS_CREATED"
  | "UNLOAD_STATUS_IN_PROGRESS"
  | "UNLOAD_STATUS_COMPLETED"
  | "UNLOAD_STATUS_FAILED"
  | "UNLOAD_STATUS_CANCELLED";
