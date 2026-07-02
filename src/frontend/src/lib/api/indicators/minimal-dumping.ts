import { MinimalDumpingService } from "@proto/minimal_dumping/v1/minimal_dumping_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";

const QK = "minimal-dumping";

export type MinimalDumpingFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
  faktTradeMethod?: string;
};

export const getMinimalDumpingContractsFn = createServerFn({ method: "POST" })
  .inputValidator((data: MinimalDumpingFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(MinimalDumpingService);
    return client.getMinimalDumpingContracts(data);
  });

export function useMinimalDumpingContracts(req: MinimalDumpingFilters | null) {
  const getMinimalDumpingContracts = useServerFn(getMinimalDumpingContractsFn);
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => getMinimalDumpingContracts({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getMinimalDumpingFaktTradeMethodsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(MinimalDumpingService);
  return client.getMinimalDumpingFaktTradeMethods({});
});

export function useMinimalDumpingFaktTradeMethods() {
  const getMinimalDumpingFaktTradeMethods = useServerFn(
    getMinimalDumpingFaktTradeMethodsFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "fakt-trade-methods"),
    queryFn: () => getMinimalDumpingFaktTradeMethods(),
    staleTime: Infinity,
  });
}

export const getMinimalDumpingYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(MinimalDumpingService);
  return client.getMinimalDumpingYears({});
});

export function useMinimalDumpingYears() {
  const getMinimalDumpingYears = useServerFn(getMinimalDumpingYearsFn);
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => getMinimalDumpingYears(),
    staleTime: Infinity,
  });
}

export const updateMinimalDumpingFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { id: bigint; status: number; reason?: string }) => data,
  )
  .handler(async ({ data }) => {
    const client = createGoClient(MinimalDumpingService);
    return client.updateMinimalDumping(data);
  });

export function useUpdateMinimalDumping() {
  const qc = useQueryClient();
  const updateMinimalDumping = useServerFn(updateMinimalDumpingFn);
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      updateMinimalDumping({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
