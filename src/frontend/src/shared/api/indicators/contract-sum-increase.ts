import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { ContractSumIncreaseService } from "@/gen/contract_sum_increase/v1/contract_sum_increase_pb";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { transport } from "../transport";

const client = createClient(ContractSumIncreaseService, transport);
const QK = "contract-sum-increase";

export type ContractSumIncreaseFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
  faktTradeMethod?: string;
};

export function useContractSumIncreases(req: ContractSumIncreaseFilters) {
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => client.getContractSumIncreases(req),
    placeholderData: (prev) => prev,
  });
}

export function useContractSumIncreaseFaktTradeMethods() {
  return useQuery({
    queryKey: privateKey(QK, "fakt-trade-methods"),
    queryFn: () => client.getContractSumIncreaseFaktTradeMethods({}),
    staleTime: Infinity,
  });
}

export function useContractSumIncreaseYears() {
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => client.getContractSumIncreaseYears({}),
    staleTime: Infinity,
  });
}

export function useContractSumIncreaseHistory(
  rootContractId: bigint,
  enabled = true,
) {
  return useQuery({
    queryKey: privateKey(QK, "history", String(rootContractId)),
    queryFn: () =>
      client.getContractSumIncreasesByRootContractIds({
        rootContractIds: [rootContractId],
      }),
    enabled: enabled && rootContractId > 0n,
  });
}

export function useUpdateContractSumIncrease() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      client.updateContractSumIncrease({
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
