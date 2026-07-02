import type {
  GetSuspiciousContractsRequest,
  IndicatorWeightInfo,
  SuspiciousContract,
} from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import {
  SuspiciousContractsService,
  ContractVerdict as ContractVerdictEnum,
  IndicatorLearningPhase as IndicatorLearningPhaseEnum,
  IndicatorVerdict as IndicatorVerdictEnum,
  IndicatorWeightTrend as IndicatorWeightTrendEnum,
} from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { m } from "@/paraglide/messages.js";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";

export type SuspiciousContractsParams = Pick<
  GetSuspiciousContractsRequest,
  "page" | "pageSize"
> &
  Partial<
    Pick<
      GetSuspiciousContractsRequest,
      | "regionId"
      | "fromDate"
      | "toDate"
      | "minScore"
      | "riskLevel"
      | "customerBin"
      | "supplierBin"
      | "sortBy"
      | "sortOrder"
      | "faktTradeMethod"
      | "statusIds"
    >
  >;
export type { SuspiciousContract };
export {
  ContractVerdictEnum as ContractVerdict,
  IndicatorLearningPhaseEnum as IndicatorLearningPhase,
  IndicatorVerdictEnum as IndicatorVerdict,
  IndicatorWeightTrendEnum as IndicatorWeightTrend,
};
export type { IndicatorWeightInfo };

type SetContractVerdictPayload = {
  contractId: bigint;
  verdict: ContractVerdictEnum;
  comment: string;
  indicatorVerdicts: Array<{
    indicatorId: string;
    verdict: IndicatorVerdictEnum;
    precision: number;
  }>;
};

export const getSuspiciousContractsFn = createServerFn({ method: "POST" })
  .inputValidator((data: SuspiciousContractsParams) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(SuspiciousContractsService);
    return client.getSuspiciousContracts(data);
  });

export function useSuspiciousContracts(params: SuspiciousContractsParams) {
  const getSuspiciousContracts = useServerFn(getSuspiciousContractsFn);
  return useQuery({
    queryKey: privateKey("suspicious-contracts", params),
    queryFn: () => getSuspiciousContracts({ data: params }),
    placeholderData: (prev) => prev,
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

export const setContractVerdictFn = createServerFn({ method: "POST" })
  .inputValidator((data: SetContractVerdictPayload) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(SuspiciousContractsService);
    return client.setContractVerdict(data);
  });

export function useSetContractVerdict() {
  const qc = useQueryClient();
  const setContractVerdict = useServerFn(setContractVerdictFn);

  return useMutation({
    mutationFn: (payload: SetContractVerdictPayload) =>
      setContractVerdict({ data: payload }),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: privateKey("suspicious-contracts") });
      qc.invalidateQueries({
        queryKey: privateKey(
          "suspicious-contracts",
          "history",
          String(vars.contractId),
        ),
      });
      qc.invalidateQueries({
        queryKey: privateKey("suspicious-contracts", "weights"),
      });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const getIndicatorWeightsFn = createServerFn({ method: "GET" }).handler(
  async () => {
    const client = createGoClient(SuspiciousContractsService);
    return client.getIndicatorWeights({});
  },
);

export function useIndicatorWeights() {
  const getIndicatorWeights = useServerFn(getIndicatorWeightsFn);
  return useQuery({
    queryKey: privateKey("suspicious-contracts", "weights"),
    queryFn: () => getIndicatorWeights(),
  });
}

export const resetIndicatorWeightFn = createServerFn({ method: "POST" })
  .inputValidator((data: { indicatorId: string }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(SuspiciousContractsService);
    return client.resetIndicatorWeight(data);
  });

export function useResetIndicatorWeight() {
  const qc = useQueryClient();
  const resetIndicatorWeight = useServerFn(resetIndicatorWeightFn);

  return useMutation({
    mutationFn: (indicatorId: string) =>
      resetIndicatorWeight({ data: { indicatorId } }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: privateKey("suspicious-contracts", "weights"),
      });
      qc.invalidateQueries({ queryKey: privateKey("suspicious-contracts") });
      toast.success(m.toast_indicator_weight_reset());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
