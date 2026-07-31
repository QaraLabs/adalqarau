import type { DescService } from "@bufbuild/protobuf";
import type { Client, Interceptor } from "@connectrpc/connect";
import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { env } from "@/env";
import { getValidAccessToken } from "./session";

const workerSafeFetch: typeof fetch = (input, init) => {
  const safeInit =
    init?.redirect === "error"
      ? { ...init, redirect: "manual" as const }
      : init;

  if (
    typeof Request !== "undefined" &&
    input instanceof Request &&
    input.redirect === "error"
  ) {
    return fetch(new Request(input, { ...safeInit, redirect: "manual" }));
  }

  return fetch(input, safeInit);
};

function accessTokenInterceptor(
  isPrivate: boolean,
  explicitAccessToken?: string,
): Interceptor {
  return (next) => async (req) => {
    if (!isPrivate) {
      return next(req);
    }

    const accessToken = explicitAccessToken ?? (await getValidAccessToken());
    if (accessToken) {
      req.header.set("Authorization", `Bearer ${accessToken}`);
    }

    return next(req);
  };
}

export function createGoClient<T extends DescService>(
  service: T,
  opts?: { private?: boolean; accessToken?: string },
): Client<T> {
  const isPrivate = opts?.private ?? true;
  return createClient(
    service,
    createConnectTransport({
      baseUrl: env.API_BASE_URL,
      fetch: workerSafeFetch,
      interceptors: [accessTokenInterceptor(isPrivate, opts?.accessToken)],
    }),
  );
}
