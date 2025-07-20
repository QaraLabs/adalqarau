import createClient, { type Middleware } from "openapi-fetch";
import { useUserStore } from "@/shared/stores/user";
import { API } from "../config";
import type { paths } from "./schema";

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

export * from "./models";
