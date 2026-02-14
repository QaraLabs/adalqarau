import { QueryClient, QueryCache, MutationCache } from "@tanstack/vue-query";
import { useToast } from "@/shared/ui/toast/use-toast";
import type { HTTPException } from "@/shared/api";

const ERROR_THROTTLE_MS = 3000;
let lastErrorMessage = "";
let lastErrorTime = 0;

const handleError = (error: HTTPException) => {
  const now = Date.now();
  if (
    error.message === lastErrorMessage &&
    now - lastErrorTime < ERROR_THROTTLE_MS
  ) {
    return;
  }
  lastErrorMessage = error.message;
  lastErrorTime = now;

  const { toast } = useToast();

  toast({
    title: "Ошибка запроса",
    description: error.message,
    duration: 5000,
  });
};

const queryCache = new QueryCache({
  onError: (error) => {
    handleError(error);
  },
});

const mutationCache = new MutationCache({
  onError: (error) => {
    handleError(error);
  },
});

export const queryClient = new QueryClient({
  queryCache,
  mutationCache,
  defaultOptions: {
    queries: {
      staleTime: 5 * 60 * 1000, // 5 minutes - data considered fresh
      gcTime: 10 * 60 * 1000, // 10 minutes - keep in memory after inactive
      refetchOnWindowFocus: false,
      retry(failureCount, error) {
        if ([401, 403, 404, 500].includes(error.status)) {
          return failureCount < 1;
        }

        return failureCount < 2;
      },
    },
  },
});
