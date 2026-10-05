// Indicator co-occurrence helpers and a seeded synthetic generator for the M4
// concept page. The generator only produces plausible-looking membership so the
// UpSet layout can be reviewed; its rates are invented and describe nothing.

import type { IndicatorAnalyticsKey } from "@/lib/product-catalog";

export type Membership<TKey extends string = string> = {
  contractId: string;
  indicators: readonly TKey[];
};

export type Intersection<TKey extends string = string> = {
  /** Indicators in the exact combination, in the fixed indicator order. */
  indicators: TKey[];
  /** Contracts with exactly this combination and no other indicator. */
  contractIds: string[];
};

/** The six contract-level indicators shown in the lab, in catalog order. */
export const LAB_INDICATORS = [
  "CONTRACT_SUM_INCREASE",
  "SUPER_DUMPING",
  "MINIMAL_DUMPING",
  "ANOMALOUS_PRICES",
  "CONTRACT_FRAGMENTATION",
  "ACCELERATED_PAYMENTS",
] as const satisfies readonly IndicatorAnalyticsKey[];

export type LabIndicator = (typeof LAB_INDICATORS)[number];

export const SYNTHETIC_CONTRACT_COUNT = 2000;
export const SYNTHETIC_SEED = 20260929;

/** Mulberry32: small deterministic PRNG returning values in [0, 1). */
export function seededRandom(seed: number): () => number {
  let state = seed >>> 0;
  return () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let t = state;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

/**
 * Generates synthetic contract membership. Two latent patterns create
 * deliberate dependence: dumping followed by a sum increase, and fragmentation
 * with accelerated payments. Everything else is independent noise.
 */
export function generateMembership(
  count = SYNTHETIC_CONTRACT_COUNT,
  seed = SYNTHETIC_SEED,
): Membership<LabIndicator>[] {
  const random = seededRandom(seed);
  const base: Record<LabIndicator, number> = {
    CONTRACT_SUM_INCREASE: 0.07,
    SUPER_DUMPING: 0.05,
    MINIMAL_DUMPING: 0.06,
    ANOMALOUS_PRICES: 0.08,
    CONTRACT_FRAGMENTATION: 0.05,
    ACCELERATED_PAYMENTS: 0.04,
  };
  return Array.from({ length: count }, (_, index) => {
    const dumpingPattern = random() < 0.03;
    const splittingPattern = random() < 0.025;
    const indicators = LAB_INDICATORS.filter((indicator) => {
      let p = base[indicator];
      if (dumpingPattern && indicator === "SUPER_DUMPING") p = 0.7;
      if (dumpingPattern && indicator === "CONTRACT_SUM_INCREASE") p = 0.6;
      if (splittingPattern && indicator === "CONTRACT_FRAGMENTATION") p = 0.75;
      if (splittingPattern && indicator === "ACCELERATED_PAYMENTS") p = 0.5;
      return random() < p;
    });
    return {
      contractId: `SYN-${String(index + 1).padStart(6, "0")}`,
      indicators,
    };
  });
}

/**
 * Exact intersections: each contract with at least one indicator belongs to
 * exactly one combination, so intersection sizes can be added. Sorted by size
 * descending, then by the fixed indicator order of the combination.
 */
export function exactIntersections<TKey extends string>(
  memberships: readonly Membership<TKey>[],
  order: readonly TKey[],
): Intersection<TKey>[] {
  const groups = new Map<string, Intersection<TKey>>();
  for (const membership of memberships) {
    const indicators = order.filter((key) =>
      membership.indicators.includes(key),
    );
    if (indicators.length === 0) continue;
    const id = indicators.join("+");
    const group = groups.get(id) ?? { indicators, contractIds: [] };
    group.contractIds.push(membership.contractId);
    groups.set(id, group);
  }
  const position = (group: Intersection<TKey>) =>
    group.indicators.map((key) => String(order.indexOf(key)).padStart(2, "0"));
  return [...groups.values()].sort(
    (a, b) =>
      b.contractIds.length - a.contractIds.length ||
      a.indicators.length - b.indicators.length ||
      position(a).join().localeCompare(position(b).join()),
  );
}

/** Contracts that have every indicator in `set`, possibly with others. */
export function inclusiveCount<TKey extends string>(
  memberships: readonly Membership<TKey>[],
  set: readonly TKey[],
): number {
  return memberships.filter((membership) =>
    set.every((key) => membership.indicators.includes(key)),
  ).length;
}

/**
 * lift(S) = P(∩ A_i) / Π P(A_i) over the whole population, including
 * contracts without flags. Returns null when a marginal is zero or the set
 * has fewer than two indicators, because lift is then undefined.
 */
export function lift<TKey extends string>(
  memberships: readonly Membership<TKey>[],
  set: readonly TKey[],
): number | null {
  const total = memberships.length;
  if (set.length < 2 || total === 0) return null;
  let expected = 1;
  for (const key of set) {
    const marginal = inclusiveCount(memberships, [key]) / total;
    if (marginal === 0) return null;
    expected *= marginal;
  }
  return inclusiveCount(memberships, set) / total / expected;
}

/** All unordered pairs in the fixed order. */
export function pairs<TKey extends string>(
  order: readonly TKey[],
): Array<[TKey, TKey]> {
  return order.flatMap((a, index) =>
    order.slice(index + 1).map((b): [TKey, TKey] => [a, b]),
  );
}
