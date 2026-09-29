export const QUEUE_MODES = ["risk", "fresh", "amount"] as const;
export type QueueMode = (typeof QUEUE_MODES)[number];

export const CONTRACT_STATUS_OPTIONS = [
  { value: "active", statusIds: [190, 290, 310] },
  { value: "changed", statusIds: [455] },
  { value: "extra_agreement", statusIds: [450] },
  { value: "termination_pending", statusIds: [345] },
] as const;

export function buildSuspiciousContractsDateStatusFilters(
  fromDate: string,
  toDate: string,
  contractStatus: string,
) {
  const status = CONTRACT_STATUS_OPTIONS.find(
    (option) => option.value === contractStatus,
  );
  return {
    updatedFrom: fromDate || undefined,
    updatedThrough: toDate || undefined,
    contractStatusIds: status?.statusIds.map(BigInt),
  };
}

export type SuspiciousContractsSearch = {
  page?: number;
  pageSize?: number;
  regionId?: number;
  riskLevel?: string;
  minScore?: string;
  maxScore?: string;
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
