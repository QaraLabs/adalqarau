import { QueryClient, QueryCache, MutationCache } from "@tanstack/vue-query";
import { useToast } from "@/shared/ui/toast/use-toast";
import type { HTTPException } from "@/shared/api";

const handleError = (error: HTTPException) => {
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
