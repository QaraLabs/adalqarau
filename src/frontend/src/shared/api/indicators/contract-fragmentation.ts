import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { ContractFragmentationService } from "@/gen/contract_fragmentation/v1/contract_fragmentation_pb";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { transport } from "../transport";

const client = createClient(ContractFragmentationService, transport);
const QK = "contract-fragmentation";

export type ContractFragmentationFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  faktTradeMethod?: string;
  truCode?: string;
  sortCriteria?: SortCriteriaInput[];
};

export function useContractFragmentations(req: ContractFragmentationFilters) {
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => client.getContractFragmentations(req),
    placeholderData: (prev) => prev,
  });
}

export function useContractFragmentationYears() {
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => client.getContractFragmentationYears({}),
    staleTime: Infinity,
  });
}

export function useContractFragmentationFaktTradeMethods(enabled = true) {
  return useQuery({
    queryKey: privateKey(QK, "fakt-trade-methods"),
    queryFn: () => client.getContractFragmentationFaktTradeMethods({}),
    enabled,
    staleTime: Infinity,
  });
}

export function useUpdateContractFragmentation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      client.updateContractFragmentation({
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
