import type { ReactNode } from "react";
import { Code, ConnectError } from "@connectrpc/connect";
import {
  QueryCache,
  QueryClient,
  QueryClientProvider,
} from "@tanstack/react-query";
import { useRouter } from "@tanstack/react-router";
import { currentSessionQueryOptions, refreshTokenFn } from "@/lib/api/auth";
import { protectPrivateQueryCache } from "@/lib/api/query-keys";

const RETRYABLE_CODES = new Set<Code>([
  Code.DeadlineExceeded,
  Code.ResourceExhausted,
  Code.Aborted,
  Code.Unavailable,
]);

type QueryContext = {
  queryClient: QueryClient;
};

let browserContext: QueryContext | undefined;
let refreshPromise: Promise<void> | undefined;

function refreshSession() {
  refreshPromise ??= (async () => {
    const refreshed = await refreshTokenFn();
    if (!refreshed) {
      throw new Error("authentication session expired");
    }
  })().finally(() => {
    refreshPromise = undefined;
  });
  return refreshPromise;
}

function createContext(): QueryContext {
  const queryClient = new QueryClient({
    queryCache: new QueryCache({
      onError: async (error, query) => {
        if (
          typeof window === "undefined" ||
          ConnectError.from(error).code !== Code.Unauthenticated
        ) {
          return;
        }
        try {
          await refreshSession();
          await queryClient.fetchQuery({
            ...currentSessionQueryOptions(),
            staleTime: 0,
          });
          // A changed session removes the old query; its new observer refetches.
          if (queryClient.getQueryCache().get(query.queryHash) === query) {
            await query.fetch();
          }
        } catch {
          window.location.assign("/login");
        }
      },
    }),
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        gcTime: 5 * 60_000,
        retry: (failureCount, error) => {
          const connectError = ConnectError.from(error);
          return failureCount < 2 && RETRYABLE_CODES.has(connectError.code);
        },
        refetchOnWindowFocus: false,
        refetchOnReconnect: true,
      },
      mutations: {
        retry: false,
      },
    },
  });
  protectPrivateQueryCache(queryClient);
  return { queryClient };
}

export function getContext(): QueryContext {
  if (typeof window === "undefined") {
    return createContext();
  }

  browserContext ??= createContext();
  return browserContext;
}

export function Provider({ children }: { children: ReactNode }) {
  const router = useRouter();

  return (
    <QueryClientProvider client={router.options.context.queryClient}>
      {children}
    </QueryClientProvider>
  );
}
