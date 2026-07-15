import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import {
  ContractVerdict,
  IndicatorVerdict,
} from "@/lib/api/suspicious-contracts";

export const QUEUE_MODES = ["risk", "review", "fresh", "amount"] as const;
export type QueueMode = (typeof QUEUE_MODES)[number];

export const CONTRACT_STATUS_OPTIONS = [
  { value: "active", statusIds: [190, 290, 310] },
  { value: "changed", statusIds: [455] },
  { value: "extra_agreement", statusIds: [450] },
  { value: "termination_pending", statusIds: [345] },
] as const;

export type SuspiciousContractsSearch = {
  page?: number;
  pageSize?: number;
  regionId?: number;
  riskLevel?: string;
  minScore?: string;
  fromDate?: string;
  toDate?: string;
  customerBin?: string;
  supplierBin?: string;
  sortBy?: string;
  sortOrder?: "asc" | "desc";
  contractStatus?: string;
  faktTradeMethod?: string;
  queueMode?: QueueMode;
};

export type SuspiciousContractsSearchPatch = Partial<SuspiciousContractsSearch>;

export function applySuspiciousContractsSearchPatch(
  search: SuspiciousContractsSearch,
  patch: SuspiciousContractsSearchPatch,
  resetPage = true,
): SuspiciousContractsSearch {
  return {
    ...search,
    ...patch,
    ...(resetPage ? { page: undefined } : {}),
  };
}

export function getQueueModeConfig(mode: QueueMode) {
  if (mode === "review") {
    return { sortBy: "score", sortOrder: "desc" as const, minScore: "60" };
  }
  if (mode === "fresh") {
    return {
      sortBy: "lastUpdateDate",
      sortOrder: "desc" as const,
      minScore: undefined,
    };
  }
  if (mode === "amount") {
    return {
      sortBy: "contractSum",
      sortOrder: "desc" as const,
      minScore: undefined,
    };
  }
  return { sortBy: "score", sortOrder: "desc" as const, minScore: undefined };
}

export function isPendingReview(contract: SuspiciousContract) {
  return (
    contract.contractVerdict === ContractVerdict.UNSPECIFIED ||
    contract.contractVerdict === ContractVerdict.IN_REVIEW
  );
}

export function filterQueueItems(
  items: SuspiciousContract[],
  isViewer: boolean,
  queueMode: QueueMode,
) {
  return isViewer || queueMode === "review"
    ? items.filter(isPendingReview)
    : items;
}

export function buildVerdictPayload(
  contract: SuspiciousContract,
  verdict: ContractVerdict,
  comment: string,
  selection: Record<string, boolean>,
) {
  return {
    contractId: contract.contractId,
    verdict,
    comment: comment.trim(),
    indicatorVerdicts: contract.factorBreakdowns
      .filter((factor) => factor.value > 0 || factor.contribution > 0)
      .map((factor) => ({
        indicatorId: factor.factor,
        verdict: selection[factor.factor]
          ? IndicatorVerdict.CONFIRMED
          : IndicatorVerdict.IRRELEVANT,
        precision: factor.precision,
      })),
  };
}
