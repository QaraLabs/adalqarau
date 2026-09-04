import { ActiveTendersService } from "@proto/active_tenders/v1/active_tenders_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { z } from "zod";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";

const requestSchema = z.object({
  pageSize: z.number().int().min(1).max(100).default(25),
  afterId: z.bigint().min(0n).default(0n),
});

export const listActiveTendersFn = createServerFn({ method: "POST" })
  .validator(requestSchema)
  .handler(async ({ data }) => {
    return createGoClient(ActiveTendersService).listActiveTenders(data);
  });

export function useActiveTenders(afterId: bigint) {
  const list = useServerFn(listActiveTendersFn);
  return useQuery({
    queryKey: privateKey("active-tenders", afterId.toString()),
    queryFn: () => list({ data: { pageSize: 25, afterId } }),
  });
}
