import { z } from "zod";
import { SortIndicator } from "@/lib/api/proto";
import type { SuspiciousContractsParams } from "@/lib/api/suspicious-contracts";
import type { UnloadRequestInput } from "@/lib/api/unloads";
import type { RiskBand } from "@/lib/risk-band";
import {
  parseRiskBand,
  RISK_BANDS,
  RISK_BAND_THRESHOLDS,
} from "@/lib/risk-band";

export const QUEUE_MODES = ["risk", "fresh", "amount"] as const;
export type QueueMode = (typeof QUEUE_MODES)[number];

export const CONTRACT_STATUS_OPTIONS = [
  { value: "active", statusIds: [190, 290, 310] },
  { value: "changed", statusIds: [455] },
  { value: "extra_agreement", statusIds: [450] },
  { value: "termination_pending", statusIds: [345] },
] as const;

/** Calendar date as sent to the API (YYYY-MM-DD). */
const isoDate = z
  .string()
  .regex(/^\d{4}-\d{2}-\d{2}$/)
  .optional()
  .catch(undefined);

/**
 * URL state of the queue. Everything needed to restore the analyst's view
 * lives here, including the open contract, so a copied link or a sign-in
 * redirect reopens the same view.
 */
export const suspiciousContractsSearchSchema = z.object({
  page: z.number().int().positive().optional().catch(undefined),
  pageSize: z.number().int().positive().optional().catch(undefined),
  regionId: z.number().optional().catch(undefined),
  riskLevel: z.enum(RISK_BANDS).optional().catch(undefined),
  minScore: z.coerce.string().optional(),
  maxScore: z.coerce.string().optional(),
  fromDate: isoDate,
  toDate: isoDate,
  contractStatus: z.coerce.string().optional(),
  customerBin: z.coerce.string().optional(),
  supplierBin: z.coerce.string().optional(),
  sortBy: z.coerce.string().optional(),
  sortOrder: z.enum(["asc", "desc"]).optional().catch(undefined),
  faktTradeMethod: z.coerce.string().optional(),
  queueMode: z.enum(QUEUE_MODES).optional().catch(undefined),
  /** Contract ID of the open detail panel, kept as a string to fit int64. */
  contract: z.coerce
    .string()
    .regex(/^[1-9]\d*$/)
    .optional()
    .catch(undefined),
});

export type SuspiciousContractsSearch = z.infer<
  typeof suspiciousContractsSearchSchema
>;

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

/** Whole-number score range that the server gives each risk level. */
const RISK_BAND_SCORES: Record<RiskBand, { min: number; max: number }> = {
  high: { min: RISK_BAND_THRESHOLDS.high, max: 100 },
  medium: {
    min: RISK_BAND_THRESHOLDS.medium,
    max: RISK_BAND_THRESHOLDS.high - 1,
  },
  low: { min: 0, max: RISK_BAND_THRESHOLDS.medium - 1 },
};

/**
 * Export of everything the queue shows. The export contract has no risk
 * level, so the level becomes the score range that defines it, and its sort
 * must name the suspicious contracts table.
 */
export function buildSuspiciousContractsExportRequest(
  list: SuspiciousContractsParams,
): UnloadRequestInput {
  const band = parseRiskBand(list.priorityLevel);
  const scores = band ? RISK_BAND_SCORES[band] : undefined;
  return {
    isFetchAll: true,
    commonFilters: list.commonFilters,
    minRiskScore: scores
      ? Math.max(scores.min, list.minRiskScore ?? scores.min)
      : list.minRiskScore,
    maxRiskScore: scores
      ? Math.min(scores.max, list.maxRiskScore ?? scores.max)
      : list.maxRiskScore,
    suspiciousUpdatedFrom: list.updatedFrom,
    suspiciousUpdatedThrough: list.updatedThrough,
    suspiciousContractStatusIds: list.contractStatusIds,
    sort: list.sort && {
      ...list.sort,
      indicator: SortIndicator.SUSPICIOUS_CONTRACTS,
    },
  };
}

export type SuspiciousContractsSearchPatch = Partial<SuspiciousContractsSearch>;

/**
 * Applies a filter or navigation change. Filter changes return to the first
 * page and close the detail panel, because the open contract may no longer
 * be in the results.
 */
export function applySuspiciousContractsSearchPatch(
  search: SuspiciousContractsSearch,
  patch: SuspiciousContractsSearchPatch,
  resetPage = true,
): SuspiciousContractsSearch {
  return {
    ...search,
    ...(resetPage ? { page: undefined, contract: undefined } : {}),
    ...patch,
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
