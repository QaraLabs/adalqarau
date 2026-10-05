import type { IndicatorAnalyticsKey } from "@/lib/product-catalog";

/**
 * Rate contract for dashboard indicator aggregates.
 *
 * A rate divides indicator findings by an exposure base. It is only honest
 * when the findings are a subset of the base: the same kind of entity, the
 * same financial-year assignment, and the same region assignment. This table
 * is the single source for every rate the dashboard shows. An indicator whose
 * findings have no validated base is counts-only, and its rate is rendered as
 * unavailable rather than as zero.
 */

/** What one counted finding is in the visualization aggregates. */
export type FindingUnit =
  | "contract"
  | "planLine"
  | "duplicatePlanGroup"
  | "contractGroup"
  | "customerSupplierPair"
  | "supplierPairMonth"
  | "paymentGroup"
  | "categoryRelationship"
  | "contactSignal";

/**
 * Exposure bases the visualization API returns per financial year and region.
 * All are counted from contract records by `fin_year` and contract region.
 */
export type RateBase = "contracts10m" | "items100k" | "uniquePairs";

/** Why an indicator has no rate. */
export type RateUnavailableReason =
  /** The API returns no count of the population the indicator checks. */
  | "noBase"
  /** The closest base counts a different kind of record than the findings. */
  | "unitMismatch"
  /** The closest base has the same unit but excludes some flagged records. */
  | "populationMismatch"
  /** Findings are assigned to years by a different date than the base. */
  | "yearMismatch";

/** A property of the counts themselves that limits aggregation. */
export type CountCaveat =
  /** One finding can be counted in several regions. */
  | "multiRegion"
  /** One finding can be counted in several years and regions. */
  | "multiYearRegion";

type ContractFields = {
  findingUnit: FindingUnit;
  countCaveat?: CountCaveat;
};

export type RateContract =
  | (ContractFields & { status: "available"; base: RateBase })
  | (ContractFields & {
      status: "unavailable";
      base: null;
      reasons: readonly RateUnavailableReason[];
    });

/** Rates are expressed per this many base units. */
export const RATE_SCALE = 1000;

/**
 * Verified against the aggregate queries in src/backend/queries/analytics.sql
 * and the indicator refresh queries. An available base is one whose records
 * include every counted finding for the same financial year and region.
 */
export const INDICATOR_RATE_CONTRACTS = {
  // Root contracts with sum >= 10M by fin_year; the base counts every
  // contract record with contract or actual sum >= 10M.
  CONTRACT_SUM_INCREASE: {
    status: "available",
    findingUnit: "contract",
    base: "contracts10m",
  },
  SUPER_DUMPING: {
    status: "available",
    findingUnit: "contract",
    base: "contracts10m",
  },
  MINIMAL_DUMPING: {
    status: "available",
    findingUnit: "contract",
    base: "contracts10m",
  },
  // Plan lines priced >= 100K; the base counts the same lines.
  ANOMALOUS_PRICES: {
    status: "available",
    findingUnit: "planLine",
    base: "items100k",
  },
  // Plan lines of any price, so the 100K line base misses some findings.
  UNIT_QUANTITY_ANOMALIES: {
    status: "unavailable",
    findingUnit: "planLine",
    base: null,
    reasons: ["populationMismatch"],
  },
  // Groups of contracts assigned to a year by creation date, while the
  // direct-award base counts single contracts by financial year.
  CONTRACT_FRAGMENTATION: {
    status: "unavailable",
    findingUnit: "contractGroup",
    base: null,
    reasons: ["unitMismatch", "yearMismatch"],
  },
  DUPLICATE_PLAN_COSTS: {
    status: "unavailable",
    findingUnit: "duplicatePlanGroup",
    base: null,
    reasons: ["noBase"],
  },
  REPEATED_NEED: {
    status: "unavailable",
    findingUnit: "planLine",
    base: null,
    reasons: ["noBase"],
  },
  // 30-day contract windows assigned to a year by creation date.
  MULTI_SUPPLIER_FRAGMENTATION: {
    status: "unavailable",
    findingUnit: "contractGroup",
    base: null,
    reasons: ["noBase", "yearMismatch"],
  },
  // Customer-supplier pairs by fin_year; the pair's region always holds one
  // of its contracts, so it is inside that region's pair base.
  PARTNERSHIP_INTENSITY: {
    status: "available",
    findingUnit: "customerSupplierPair",
    base: "uniquePairs",
  },
  // Supplier-supplier pairs counted once per month; the pair base counts
  // customer-supplier pairs, a different entity.
  JOINT_BIDDERS: {
    status: "unavailable",
    findingUnit: "supplierPairMonth",
    base: null,
    reasons: ["unitMismatch"],
  },
  DIRECT_AWARD_CONCENTRATION: {
    status: "unavailable",
    findingUnit: "categoryRelationship",
    base: null,
    reasons: ["noBase"],
    countCaveat: "multiRegion",
  },
  SHARED_SUPPLIER_CONTACTS: {
    status: "unavailable",
    findingUnit: "contactSignal",
    base: null,
    reasons: ["noBase", "yearMismatch"],
    countCaveat: "multiYearRegion",
  },
  ACCELERATED_PAYMENTS: {
    status: "available",
    findingUnit: "contract",
    base: "contracts10m",
  },
  // Customer-supplier payment groups assigned to the payment year.
  SEASONAL_YEAR_END_SPIKE: {
    status: "unavailable",
    findingUnit: "paymentGroup",
    base: null,
    reasons: ["noBase", "yearMismatch"],
  },
  // Root contracts with contract sum >= 10M by fin_year.
  PAYMENT_WITHOUT_ACT: {
    status: "available",
    findingUnit: "contract",
    base: "contracts10m",
  },
  // Plan lines of any price, so the 100K line base misses some findings.
  ANOMALOUS_PREPAYMENT: {
    status: "unavailable",
    findingUnit: "planLine",
    base: null,
    reasons: ["populationMismatch"],
  },
} as const satisfies Record<IndicatorAnalyticsKey, RateContract>;

export function getRateContract(
  indicator: IndicatorAnalyticsKey,
): RateContract {
  return INDICATOR_RATE_CONTRACTS[indicator];
}

/** Base counts for one year or region, keyed by rate base. */
export type BaseCounts = Partial<Record<RateBase, number>>;

/**
 * Findings per RATE_SCALE base units, or null when no valid rate exists.
 * A missing, zero, or smaller-than-numerator base returns null so it is never
 * drawn as a zero rate: findings are a subset of their base, so a base below
 * the count means the two do not describe the same population.
 */
export function computeRate(
  count: number | null | undefined,
  base: number | null | undefined,
): number | null {
  if (count == null || base == null) return null;
  if (!Number.isFinite(count) || !Number.isFinite(base)) return null;
  if (base <= 0 || count < 0 || count > base) return null;
  return (count / base) * RATE_SCALE;
}

export type RateRow = {
  /** Category the row belongs to: a year or a region id. */
  key: number;
  /** Findings, or null when the aggregate has no row for this key. */
  count: number | null;
  /** Exposure base, or null when the indicator has no base or none was returned. */
  base: number | null;
  /** Findings per RATE_SCALE base units, or null when unavailable. */
  rate: number | null;
};

/**
 * Joins findings and bases for one indicator under its rate contract. Keys
 * with no findings row keep a null count so a gap is not read as zero.
 */
export function buildRateRows(
  contract: RateContract,
  keys: readonly number[],
  counts: ReadonlyMap<number, number>,
  bases: ReadonlyMap<number, BaseCounts>,
): RateRow[] {
  return keys.map((key) => {
    const count = counts.get(key) ?? null;
    if (contract.status === "unavailable") {
      return { key, count, base: null, rate: null };
    }
    const base = bases.get(key)?.[contract.base] ?? null;
    return { key, count, base, rate: computeRate(count, base) };
  });
}
