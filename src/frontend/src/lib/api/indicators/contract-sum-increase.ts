import { ContractSumIncreaseService } from "@proto/contract_sum_increase/v1/contract_sum_increase_pb";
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

const QK = "contract-sum-increase";

export type ContractSumIncreaseFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
  faktTradeMethod?: string;
};

export const getContractSumIncreasesFn = createServerFn({ method: "POST" })
  .inputValidator((data: ContractSumIncreaseFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(ContractSumIncreaseService);
    return client.getContractSumIncreases(data);
  });

export function useContractSumIncreases(
  req: ContractSumIncreaseFilters | null,
) {
  const getContractSumIncreases = useServerFn(getContractSumIncreasesFn);
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => getContractSumIncreases({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getContractSumIncreaseFaktTradeMethodsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(ContractSumIncreaseService);
  return client.getContractSumIncreaseFaktTradeMethods({});
});

export function useContractSumIncreaseFaktTradeMethods() {
  const getContractSumIncreaseFaktTradeMethods = useServerFn(
    getContractSumIncreaseFaktTradeMethodsFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "fakt-trade-methods"),
    queryFn: () => getContractSumIncreaseFaktTradeMethods(),
    staleTime: Infinity,
  });
}

export const getContractSumIncreaseYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(ContractSumIncreaseService);
  return client.getContractSumIncreaseYears({});
});

export function useContractSumIncreaseYears() {
  const getContractSumIncreaseYears = useServerFn(
    getContractSumIncreaseYearsFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => getContractSumIncreaseYears(),
    staleTime: Infinity,
  });
}

export const getContractSumIncreaseHistoryFn = createServerFn({
  method: "POST",
})
  .inputValidator((data: { rootContractId: bigint }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(ContractSumIncreaseService);
    return client.getContractSumIncreasesByRootContractIds({
      rootContractIds: [data.rootContractId],
    });
  });

export function useContractSumIncreaseHistory(
  rootContractId: bigint,
  enabled = true,
) {
  const getContractSumIncreaseHistory = useServerFn(
    getContractSumIncreaseHistoryFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "history", String(rootContractId)),
    queryFn: () => getContractSumIncreaseHistory({ data: { rootContractId } }),
    enabled: enabled && rootContractId > 0n,
  });
}

export const updateContractSumIncreaseFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { id: bigint; status: number; reason?: string }) => data,
  )
  .handler(async ({ data }) => {
    const client = createGoClient(ContractSumIncreaseService);
    return client.updateContractSumIncrease(data);
  });

export function useUpdateContractSumIncrease() {
  const qc = useQueryClient();
  const updateContractSumIncrease = useServerFn(updateContractSumIncreaseFn);
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      updateContractSumIncrease({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
