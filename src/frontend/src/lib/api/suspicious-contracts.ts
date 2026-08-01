import type { SuspiciousContract } from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { SuspiciousContractsService } from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "./proto";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";

export type SuspiciousContractsParams = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  minRiskScore?: number;
  maxRiskScore?: number;
  sort?: SortCriteriaInput;
};
export type { SuspiciousContract };

export const getSuspiciousContractsFn = createServerFn({ method: "POST" })
  .inputValidator((data: SuspiciousContractsParams) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(SuspiciousContractsService);
    return client.getSuspiciousContracts(data);
  });

export function useSuspiciousContracts(
  params: SuspiciousContractsParams | null,
) {
  const getSuspiciousContracts = useServerFn(getSuspiciousContractsFn);
  return useQuery({
    queryKey: privateKey("suspicious-contracts", params),
    queryFn: () => getSuspiciousContracts({ data: params! }),
    enabled: !!params,
    placeholderData: (prev) => prev,
  });
}

export const getSuspiciousContractsFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(SuspiciousContractsService);
  return client.getFilterOptions({});
});

export function useSuspiciousContractsFilterOptions() {
  const getFilterOptions = useServerFn(getSuspiciousContractsFilterOptionsFn);
  return useQuery({
    queryKey: privateKey("suspicious-contracts", "filter-options"),
    queryFn: () => getFilterOptions(),
    staleTime: Infinity,
  });
}

export const getSuspiciousContractHistoryFn = createServerFn({ method: "POST" })
  .inputValidator((data: { contractId: bigint }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(SuspiciousContractsService);
    return client.getSuspiciousContractScoreHistory(data);
  });

export function useSuspiciousContractHistory(contractId: bigint | null) {
  const getSuspiciousContractHistory = useServerFn(
    getSuspiciousContractHistoryFn,
  );
  return useQuery({
    queryKey: privateKey("suspicious-contracts", "history", String(contractId)),
    queryFn: () =>
      getSuspiciousContractHistory({ data: { contractId: contractId! } }),
    enabled: !!contractId,
  });
}
