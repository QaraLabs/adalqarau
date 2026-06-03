import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { MinimalDumpingService } from "@/gen/minimal_dumping/v1/minimal_dumping_pb";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { transport } from "../transport";

const client = createClient(MinimalDumpingService, transport);
const QK = "minimal-dumping";

export type MinimalDumpingFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
  faktTradeMethod?: string;
};

export function useMinimalDumpingContracts(req: MinimalDumpingFilters) {
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => client.getMinimalDumpingContracts(req),
    placeholderData: (prev) => prev,
  });
}

export function useMinimalDumpingFaktTradeMethods() {
  return useQuery({
    queryKey: privateKey(QK, "fakt-trade-methods"),
    queryFn: () => client.getMinimalDumpingFaktTradeMethods({}),
    staleTime: Infinity,
  });
}

export function useMinimalDumpingYears() {
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => client.getMinimalDumpingYears({}),
    staleTime: Infinity,
  });
}

export function useUpdateMinimalDumping() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      client.updateMinimalDumping({
        id: vars.id,
        status: vars.status,
        reason: vars.reason,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
