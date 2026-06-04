import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery } from "@tanstack/react-query";
import { HomeService } from "@/gen/home/v1/home_pb";
import { privateKey } from "./query-keys";
import { transport } from "./transport";

const client = createClient(HomeService, transport);

export function useMyTasksProbe() {
  return useMutation({
    mutationFn: (limit: number) => client.getMyTasks({ limit }),
  });
}

export function useMyTasks(limit = 10) {
  return useQuery({
    queryKey: privateKey("home", "my-tasks", limit),
    queryFn: () => client.getMyTasks({ limit }),
  });
}

export function useMyActivity(limit = 20) {
  return useQuery({
    queryKey: privateKey("home", "my-activity", limit),
    queryFn: () => client.getMyActivity({ limit }),
  });
}

export function useRecentDecisions(limit = 10) {
  return useQuery({
    queryKey: privateKey("home", "recent-decisions", limit),
    queryFn: () => client.getRecentDecisions({ limit }),
  });
}
