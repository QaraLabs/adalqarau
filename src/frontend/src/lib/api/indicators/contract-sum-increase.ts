import { ContractSumIncreaseService } from "@proto/indicators/v1/contract_sum_increase_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { z } from "zod";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";
import {
  indicatorListFiltersSchema,
  positiveBigIntSchema,
} from "../validation";

const QK = "contract-sum-increase";

export type ContractSumIncreaseFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
};

export const getContractSumIncreasesFn = createServerFn({ method: "POST" })
  .validator(indicatorListFiltersSchema)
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

export const getContractSumIncreaseFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(ContractSumIncreaseService);
  return client.getFilterOptions({});
});

export function useContractSumIncreaseFilterOptions() {
  const getFilterOptions = useServerFn(getContractSumIncreaseFilterOptionsFn);
  return useQuery({
    queryKey: privateKey(QK, "filter-options"),
    queryFn: () => getFilterOptions(),
    staleTime: Infinity,
  });
}

export const getContractSumIncreaseHistoryFn = createServerFn({
  method: "POST",
})
  .validator(z.object({ rootContractId: positiveBigIntSchema }))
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
