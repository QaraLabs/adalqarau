import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { SuspiciousContractsService } from "@/gen/suspicious_contracts/v1/suspicious_contracts_pb";
import type {
  GetSuspiciousContractsRequest,
  IndicatorWeightInfo,
  SuspiciousContract,
} from "@/gen/suspicious_contracts/v1/suspicious_contracts_pb";
import {
  ContractVerdict as ContractVerdictEnum,
  IndicatorLearningPhase as IndicatorLearningPhaseEnum,
  IndicatorVerdict as IndicatorVerdictEnum,
  IndicatorWeightTrend as IndicatorWeightTrendEnum,
} from "@/gen/suspicious_contracts/v1/suspicious_contracts_pb";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import { transport } from "./transport";

const client = createClient(SuspiciousContractsService, transport);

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
export type {
  IndicatorWeightInfo,
};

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

export function useSuspiciousContracts(params: SuspiciousContractsParams) {
  return useQuery({
    queryKey: privateKey("suspicious-contracts", params),
    queryFn: () => client.getSuspiciousContracts(params),
    placeholderData: (prev) => prev,
  });
}

export function useSuspiciousContractHistory(contractId: bigint | null) {
  return useQuery({
    queryKey: privateKey("suspicious-contracts", "history", String(contractId)),
    queryFn: () =>
      client.getSuspiciousContractScoreHistory({ contractId: contractId! }),
    enabled: !!contractId,
  });
}

export function useSetContractVerdict() {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: (payload: SetContractVerdictPayload) =>
      client.setContractVerdict(payload),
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
      toast.success("Вердикт сохранён");
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function useIndicatorWeights() {
  return useQuery({
    queryKey: privateKey("suspicious-contracts", "weights"),
    queryFn: () => client.getIndicatorWeights({}),
  });
}

export function useResetIndicatorWeight() {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: (indicatorId: string) =>
      client.resetIndicatorWeight({ indicatorId }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: privateKey("suspicious-contracts", "weights"),
      });
      qc.invalidateQueries({ queryKey: privateKey("suspicious-contracts") });
      toast.success("Вес индикатора сброшен");
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
