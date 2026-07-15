import type { IndicatorSummaryStat } from "@/lib/api/company-indicators";
import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import { timestampToDate } from "@/lib/formatters";

export type CompanySuspiciousContract = {
  contract: SuspiciousContract;
  isCustomer: boolean;
  isSupplier: boolean;
};

export function mergeCompanySuspiciousContracts(
  customerContracts: SuspiciousContract[],
  supplierContracts: SuspiciousContract[],
  limit = 20,
): CompanySuspiciousContract[] {
  const merged = new Map<string, CompanySuspiciousContract>();
  for (const contract of customerContracts) {
    merged.set(String(contract.contractId), {
      contract,
      isCustomer: true,
      isSupplier: false,
    });
  }
  for (const contract of supplierContracts) {
    const key = String(contract.contractId);
    const existing = merged.get(key);
    if (existing) {
      existing.isSupplier = true;
    } else {
      merged.set(key, {
        contract,
        isCustomer: false,
        isSupplier: true,
      });
    }
  }

  return [...merged.values()]
    .sort(
      (a, b) =>
        (timestampToDate(b.contract.lastUpdateDate)?.getTime() ?? 0) -
        (timestampToDate(a.contract.lastUpdateDate)?.getTime() ?? 0),
    )
    .slice(0, limit);
}

export function findCompanySummaryStat(
  stats: IndicatorSummaryStat[],
  indicator: number,
) {
  return stats.find((stat) => stat.indicatorType === indicator);
}

export function getCompanySummaryCount(
  stat: IndicatorSummaryStat | undefined,
  fallbackCount: number,
  year?: number,
) {
  return year
    ? (stat?.selectedYearCount ?? fallbackCount)
    : (stat?.totalCount ?? fallbackCount);
}
