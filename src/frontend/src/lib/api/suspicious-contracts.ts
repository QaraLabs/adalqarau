import type {
  ContractExecutionDetails,
  SuspiciousContract,
} from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { SuspiciousContractsService } from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { z } from "zod";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "./proto";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";
import { positiveBigIntSchema } from "./validation";

export type SuspiciousContractsParams = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  priorityLevel?: string;
  updatedFrom?: string;
  updatedThrough?: string;
  contractStatusIds?: bigint[];
  minRiskScore?: number;
  maxRiskScore?: number;
  sort?: SortCriteriaInput;
};
export type { ContractExecutionDetails, SuspiciousContract };

export function suspiciousContractsQueryKey(
  params: SuspiciousContractsParams | null,
) {
  const queryParams = params
    ? {
        ...params,
        contractStatusIds: params.contractStatusIds?.map(String),
      }
    : null;
  return privateKey("suspicious-contracts", queryParams);
}

export const getSuspiciousContractsFn = createServerFn({ method: "POST" })
  .validator((data: SuspiciousContractsParams) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(SuspiciousContractsService);
    return client.getSuspiciousContracts(data);
  });

export function useSuspiciousContracts(
  params: SuspiciousContractsParams | null,
) {
  const getSuspiciousContracts = useServerFn(getSuspiciousContractsFn);
  return useQuery({
    queryKey: suspiciousContractsQueryKey(params),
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
  .validator(z.object({ contractId: positiveBigIntSchema }))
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

export const getContractExecutionDetailsFn = createServerFn({ method: "POST" })
  .validator(z.object({ contractId: positiveBigIntSchema }))
  .handler(async ({ data }) => {
    const client = createGoClient(SuspiciousContractsService);
    return client.getContractExecutionDetails(data);
  });

export function useContractExecutionDetails(contractId: bigint | null) {
  const getContractExecutionDetails = useServerFn(
    getContractExecutionDetailsFn,
  );
  return useQuery({
    queryKey: privateKey(
      "suspicious-contracts",
      "execution",
      String(contractId),
    ),
    queryFn: () =>
      getContractExecutionDetails({ data: { contractId: contractId! } }),
    enabled: !!contractId,
  });
}
