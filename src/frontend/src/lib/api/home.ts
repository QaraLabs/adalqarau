import { HomeService } from "@proto/home/v1/home_pb";
import { useMutation, useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";

export const getMyTasksFn = createServerFn({ method: "POST" })
  .inputValidator((data: { limit: number }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(HomeService);
    return client.getMyTasks({ limit: data.limit });
  });

export const getMyActivityFn = createServerFn({ method: "POST" })
  .inputValidator((data: { limit: number }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(HomeService);
    return client.getMyActivity({ limit: data.limit });
  });

export const getRecentDecisionsFn = createServerFn({ method: "POST" })
  .inputValidator((data: { limit: number }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(HomeService);
    return client.getRecentDecisions({ limit: data.limit });
  });

export function useMyTasksProbe() {
  const getMyTasks = useServerFn(getMyTasksFn);
  return useMutation({
    mutationFn: (limit: number) => getMyTasks({ data: { limit } }),
  });
}

export function useMyTasks(limit = 10) {
  const getMyTasks = useServerFn(getMyTasksFn);
  return useQuery({
    queryKey: privateKey("home", "my-tasks", limit),
    queryFn: () => getMyTasks({ data: { limit } }),
  });
}

export function useMyActivity(limit = 20) {
  const getMyActivity = useServerFn(getMyActivityFn);
  return useQuery({
    queryKey: privateKey("home", "my-activity", limit),
    queryFn: () => getMyActivity({ data: { limit } }),
  });
}

export function useRecentDecisions(limit = 10) {
  const getRecentDecisions = useServerFn(getRecentDecisionsFn);
  return useQuery({
    queryKey: privateKey("home", "recent-decisions", limit),
    queryFn: () => getRecentDecisions({ data: { limit } }),
  });
}
