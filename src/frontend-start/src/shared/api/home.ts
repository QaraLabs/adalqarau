import { createClient } from "@connectrpc/connect";
import { useQuery } from "@tanstack/react-query";
import { HomeService } from "@/gen/home/v1/home_pb";
import { transport } from "./transport";

const client = createClient(HomeService, transport);

export function useMyTasks(limit = 10) {
  return useQuery({
    queryKey: ["home", "my-tasks", limit],
    queryFn: () => client.getMyTasks({ limit }),
  });
}

export function useMyActivity(limit = 20) {
  return useQuery({
    queryKey: ["home", "my-activity", limit],
    queryFn: () => client.getMyActivity({ limit }),
  });
}

export function useRecentDecisions(limit = 10) {
  return useQuery({
    queryKey: ["home", "recent-decisions", limit],
    queryFn: () => client.getRecentDecisions({ limit }),
  });
}
