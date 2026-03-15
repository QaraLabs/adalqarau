import type { Interceptor } from "@connectrpc/connect";
import { Code, ConnectError, createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { authSession } from "@/lib/auth-context";
import { API_BASE_URL } from "@/shared/config";
import { AuthService } from "./proto";

export const publicTransport = createConnectTransport({
  baseUrl: API_BASE_URL,
});

// Deduplicate concurrent refresh calls — only one in-flight at a time.
let refreshPromise: Promise<void> | null = null;

const authInterceptor: Interceptor = (next) => async (req) => {
  if (authSession.accessToken)
    req.header.set("Authorization", `Bearer ${authSession.accessToken}`);
  try {
    return await next(req);
  } catch (err) {
    if (
      err instanceof ConnectError &&
      err.code === Code.Unauthenticated &&
      authSession.refreshToken
    ) {
      try {
        if (!refreshPromise) {
          const rt = authSession.refreshToken;
          refreshPromise = createClient(AuthService, publicTransport)
            .refreshToken({ refreshToken: rt })
            .then((res) => {
              authSession.accessToken = res.accessToken;
              authSession.refreshToken = res.refreshToken;
              authSession.user = res.user ?? null;
            })
            .finally(() => {
              refreshPromise = null;
            });
        }
        await refreshPromise;
        req.header.set("Authorization", `Bearer ${authSession.accessToken!}`);
        return await next(req);
      } catch {
        authSession.accessToken = null;
        authSession.refreshToken = null;
        authSession.user = null;
        // Full reload resets React state and redirects to login via beforeLoad.
        if (typeof window !== "undefined") window.location.replace("/login");
      }
    }
    throw err;
  }
};

export const transport = createConnectTransport({
  baseUrl: API_BASE_URL,
  interceptors: [authInterceptor],
});

export const publicAuth = createClient(AuthService, publicTransport);
