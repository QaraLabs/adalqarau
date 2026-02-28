import { createClient } from "@connectrpc/connect";
import { useQuery } from "@tanstack/react-query";
import { SuspiciousContractsService } from "@/gen/suspicious_contracts/v1/suspicious_contracts_pb";
import { transport } from "./transport";

const client = createClient(SuspiciousContractsService, transport);

export function useSuspiciousContracts(params: {
  page: number;
  pageSize: number;
  regionId?: number;
  fromDate?: string;
  toDate?: string;
  minScore?: number;
  riskLevel?: string;
  customerBin?: string;
  supplierBin?: string;
  sortBy?: string;
  sortOrder?: string;
}) {
  return useQuery({
    queryKey: ["suspicious-contracts", params],
    queryFn: () => client.getSuspiciousContracts(params),
    placeholderData: (prev) => prev,
  });
}

export function useSuspiciousContractHistory(contractId: bigint | null) {
  return useQuery({
    queryKey: ["suspicious-contracts", "history", String(contractId)],
    queryFn: () =>
      client.getSuspiciousContractScoreHistory({ contractId: contractId! }),
    enabled: !!contractId,
  });
}
