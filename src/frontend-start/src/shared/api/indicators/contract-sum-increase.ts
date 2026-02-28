import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { ContractSumIncreaseService } from "@/gen/contract_sum_increase/v1/contract_sum_increase_pb";
import { transport } from "../transport";

const client = createClient(ContractSumIncreaseService, transport);
const QK = "contract-sum-increase";

export function useContractSumIncreases(req: {
  pagination: { page: number; limit: number };
  searchText?: any;
  year: number;
  status?: number;
  sortCriteria?: any[];
  faktTradeMethod?: string;
}) {
  return useQuery({
    queryKey: [QK, req],
    queryFn: () => client.getContractSumIncreases(req),
    placeholderData: (prev) => prev,
  });
}

export function useContractSumIncreaseFaktTradeMethods() {
  return useQuery({
    queryKey: [QK, "fakt-trade-methods"],
    queryFn: () => client.getContractSumIncreaseFaktTradeMethods({}),
    staleTime: Infinity,
  });
}

export function useContractSumIncreaseYears() {
  return useQuery({
    queryKey: [QK, "years"],
    queryFn: () => client.getContractSumIncreaseYears({}),
    staleTime: Infinity,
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
      qc.invalidateQueries({ queryKey: [QK] });
      toast.success("Статус обновлён");
    },
    onError: (e: any) => toast.error(e?.message ?? "Ошибка"),
  });
}
