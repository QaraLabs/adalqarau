import type { Interceptor } from "@connectrpc/connect";
import { Code, ConnectError, createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { authRef } from "@/lib/auth-context";
import { AuthService } from "./proto";

const API_BASE_URL = "https://api.adalqarau.kz";

export const publicTransport = createConnectTransport({
  baseUrl: API_BASE_URL,
});

const authInterceptor: Interceptor = (next) => async (req) => {
  const {
    accessToken,
    refreshToken: storedRefresh,
    setTokens,
    logout,
  } = authRef;
  if (accessToken) req.header.set("Authorization", `Bearer ${accessToken}`);
  try {
    return await next(req);
  } catch (err) {
    if (
      err instanceof ConnectError &&
      err.code === Code.Unauthenticated &&
      storedRefresh
    ) {
      try {
        const res = await createClient(
          AuthService,
          publicTransport,
        ).refreshToken({ refreshToken: storedRefresh });
        setTokens(res.accessToken, res.refreshToken, res.user!);
        req.header.set("Authorization", `Bearer ${res.accessToken}`);
        return await next(req);
      } catch {
        logout();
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
