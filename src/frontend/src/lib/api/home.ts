import { HomeService } from "@proto/home/v1/home_pb";
import { useMutation, useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";
import { useRoleVaryingQueryAuthorization } from "./viewer-authorization";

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
  const authorization = useRoleVaryingQueryAuthorization();
  return useMutation({
    mutationFn: (limit: number) => {
      if (!authorization.ready) {
        throw new Error("Indicator access is not verified");
      }
      return getMyTasks({ data: { limit } });
    },
  });
}

export function useMyTasks(limit = 10) {
  const getMyTasks = useServerFn(getMyTasksFn);
  const authorization = useRoleVaryingQueryAuthorization();
  return useQuery({
    queryKey: privateKey("home", "my-tasks", limit, authorization.scope),
    queryFn: () => getMyTasks({ data: { limit } }),
    enabled: authorization.ready,
  });
}

export function useMyActivity(limit = 20) {
  const getMyActivity = useServerFn(getMyActivityFn);
  const authorization = useRoleVaryingQueryAuthorization();
  return useQuery({
    queryKey: privateKey("home", "my-activity", limit, authorization.scope),
    queryFn: () => getMyActivity({ data: { limit } }),
    enabled: authorization.ready,
  });
}

export function useRecentDecisions(limit = 10) {
  const getRecentDecisions = useServerFn(getRecentDecisionsFn);
  const authorization = useRoleVaryingQueryAuthorization();
  return useQuery({
    queryKey: privateKey(
      "home",
      "recent-decisions",
      limit,
      authorization.scope,
    ),
    queryFn: () => getRecentDecisions({ data: { limit } }),
    enabled: authorization.ready,
  });
}
