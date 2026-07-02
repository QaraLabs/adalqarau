import { SuperDumpingService } from "@proto/super_dumping/v1/super_dumping_pb";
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

const QK = "super-dumping";

export type SuperDumpingFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
  faktTradeMethod?: string;
};

export const getSuperDumpingContractsFn = createServerFn({ method: "POST" })
  .inputValidator((data: SuperDumpingFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(SuperDumpingService);
    return client.getSuperDumpingContracts(data);
  });

export function useSuperDumpingContracts(req: SuperDumpingFilters | null) {
  const getSuperDumpingContracts = useServerFn(getSuperDumpingContractsFn);
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => getSuperDumpingContracts({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getSuperDumpingFaktTradeMethodsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(SuperDumpingService);
  return client.getSuperDumpingFaktTradeMethods({});
});

export function useSuperDumpingFaktTradeMethods() {
  const getSuperDumpingFaktTradeMethods = useServerFn(
    getSuperDumpingFaktTradeMethodsFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "fakt-trade-methods"),
    queryFn: () => getSuperDumpingFaktTradeMethods(),
    staleTime: Infinity,
  });
}

export const getSuperDumpingYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(SuperDumpingService);
  return client.getSuperDumpingYears({});
});

export function useSuperDumpingYears() {
  const getSuperDumpingYears = useServerFn(getSuperDumpingYearsFn);
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => getSuperDumpingYears(),
    staleTime: Infinity,
  });
}

export const updateSuperDumpingFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { id: bigint; status: number; reason?: string }) => data,
  )
  .handler(async ({ data }) => {
    const client = createGoClient(SuperDumpingService);
    return client.updateSuperDumping(data);
  });

export function useUpdateSuperDumping() {
  const qc = useQueryClient();
  const updateSuperDumping = useServerFn(updateSuperDumpingFn);
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      updateSuperDumping({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
