import type { ReactNode } from "react";
import { Code, ConnectError } from "@connectrpc/connect";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useRouter } from "@tanstack/react-router";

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

function createContext(): QueryContext {
  return {
    queryClient: new QueryClient({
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
    }),
  };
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
