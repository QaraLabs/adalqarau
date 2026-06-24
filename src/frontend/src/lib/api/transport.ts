import type { DescService } from "@bufbuild/protobuf";
import type { Client, Interceptor } from "@connectrpc/connect";
import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { getCookie } from "@tanstack/react-start/server";
import { API_BASE_URL } from "@/shared/config";
import { AUTHULA_SESSION_COOKIE } from "./session";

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

function authulaCookieInterceptor(isPrivate: boolean): Interceptor {
  return (next) => async (req) => {
    if (!isPrivate) {
      return next(req);
    }

    const header = new Headers(req.header);
    const sessionCookie = getCookie(AUTHULA_SESSION_COOKIE);
    if (sessionCookie) {
      header.set("Cookie", `${AUTHULA_SESSION_COOKIE}=${sessionCookie}`);
    }

    return next({ ...req, header });
  };
}

export function createGoClient<T extends DescService>(
  service: T,
  opts?: { private?: boolean },
): Client<T> {
  const isPrivate = opts?.private ?? true;
  return createClient(
    service,
    createConnectTransport({
      baseUrl: API_BASE_URL,
      fetch: workerSafeFetch,
      interceptors: [authulaCookieInterceptor(isPrivate)],
    }),
  );
}
