import { Code, ConnectError, createClient } from "@connectrpc/connect";
import type { Client, Interceptor } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-node";
import type { DescService } from "@bufbuild/protobuf";
import { AuthService } from "@/gen/auth/v1/auth_pb";
import { API_BASE_URL } from "@/shared/config";
import { useAppSession } from "./session";

function appSessionInterceptor(isPrivate: boolean): Interceptor {
  return (next) => async (req) => {
    if (!isPrivate) {
      return next(req);
    }

    const session = await useAppSession();
    const header = new Headers(req.header);
    if (session.data.accessToken) {
      header.set("Authorization", `Bearer ${session.data.accessToken}`);
    }

    try {
      return await next({ ...req, header });
    } catch (error) {
      if (
        !(error instanceof ConnectError) ||
        error.code !== Code.Unauthenticated ||
        !session.data.refreshToken
      ) {
        throw error;
      }

      const refreshTransport = createConnectTransport({
        baseUrl: API_BASE_URL,
        httpVersion: "1.1",
      });
      const auth = createClient(AuthService, refreshTransport);
      const refreshed = await auth.refreshToken({
        refreshToken: session.data.refreshToken,
      });

      await session.update({
        ...session.data,
        accessToken: refreshed.accessToken,
        refreshToken: refreshed.refreshToken,
        user: refreshed.user ?? session.data.user ?? null,
      });

      const retryHeader = new Headers(req.header);
      retryHeader.set("Authorization", `Bearer ${refreshed.accessToken}`);
      return next({ ...req, header: retryHeader });
    }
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
      httpVersion: "1.1",
      interceptors: [appSessionInterceptor(isPrivate)],
    }),
  );
}
