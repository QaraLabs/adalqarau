import type { DescService } from "@bufbuild/protobuf";
import type { Client, Interceptor } from "@connectrpc/connect";
import { Code, ConnectError, createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { getCookie } from "@tanstack/react-start/server";
import { AuthService } from "@/gen/auth/v1/auth_pb";
import { API_BASE_URL } from "@/shared/config";
import type { AppSessionData } from "./session";
import { APP_SESSION_ENDPOINT, AUTHULA_SESSION_COOKIE } from "./session";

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

function appSessionInterceptor(isPrivate: boolean): Interceptor {
  return (next) => async (req) => {
    if (!isPrivate) {
      return next(req);
    }

    const session = await getAppSessionFromAuthula();
    const header = new Headers(req.header);
    if (session.accessToken) {
      header.set("Authorization", `Bearer ${session.accessToken}`);
    }

    try {
      return await next({ ...req, header });
    } catch (error) {
      if (
        !(error instanceof ConnectError) ||
        error.code !== Code.Unauthenticated ||
        !session.refreshToken
      ) {
        throw error;
      }

      const refreshTransport = createConnectTransport({
        baseUrl: API_BASE_URL,
        fetch: workerSafeFetch,
      });
      const auth = createClient(AuthService, refreshTransport);
      const refreshed = await auth.refreshToken({
        refreshToken: session.refreshToken,
      });

      const retryHeader = new Headers(req.header);
      retryHeader.set("Authorization", `Bearer ${refreshed.accessToken}`);
      return next({ ...req, header: retryHeader });
    }
  };
}

async function getAppSessionFromAuthula(): Promise<AppSessionData> {
  const authulaSession = getCookie(AUTHULA_SESSION_COOKIE);
  if (!authulaSession) {
    return {};
  }

  try {
    const response = await workerSafeFetch(
      new URL(APP_SESSION_ENDPOINT, API_BASE_URL),
      {
        headers: {
          Accept: "application/json",
          Cookie: `${AUTHULA_SESSION_COOKIE}=${authulaSession}`,
        },
        cache: "no-store",
      },
    );

    if (response.status === 401 || !response.ok) {
      return {};
    }

    const session = (await response.json()) as Partial<AppSessionData>;
    return {
      accessToken: session.accessToken ?? null,
      refreshToken: session.refreshToken ?? null,
      user: session.user ?? null,
    };
  } catch {
    return {};
  }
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
      interceptors: [appSessionInterceptor(isPrivate)],
    }),
  );
}
