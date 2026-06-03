import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { SuperDumpingService } from "@/gen/super_dumping/v1/super_dumping_pb";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { transport } from "../transport";

const client = createClient(SuperDumpingService, transport);
const QK = "super-dumping";

export type SuperDumpingFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
  faktTradeMethod?: string;
};

export function useSuperDumpingContracts(req: SuperDumpingFilters) {
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => client.getSuperDumpingContracts(req),
    placeholderData: (prev) => prev,
  });
}

export function useSuperDumpingFaktTradeMethods() {
  return useQuery({
    queryKey: privateKey(QK, "fakt-trade-methods"),
    queryFn: () => client.getSuperDumpingFaktTradeMethods({}),
    staleTime: Infinity,
  });
}

export function useSuperDumpingYears() {
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => client.getSuperDumpingYears({}),
    staleTime: Infinity,
  });
}

export function useUpdateSuperDumping() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      client.updateSuperDumping({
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
