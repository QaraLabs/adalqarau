import { createClient } from "@connectrpc/connect";
import { useQuery } from "@tanstack/react-query";
import { SuspiciousContractsService } from "@/gen/suspicious_contracts/v1/suspicious_contracts_pb";
import type {
  GetSuspiciousContractsRequest,
  SuspiciousContract,
} from "@/gen/suspicious_contracts/v1/suspicious_contracts_pb";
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
