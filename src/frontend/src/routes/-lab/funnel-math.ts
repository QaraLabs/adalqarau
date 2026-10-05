// Empirical-Bayes helpers for the M2 concept page. The funnel itself lives in
// `@/lib/funnel`, shared with the product. The formulas follow the research
// paper (section M2) and its figure script, so the page reproduces the paper
// figures from the same synthetic fixture.

import type { FunnelStatus, RateUnit } from "@/lib/funnel";
import { funnelStatus, pooledRate } from "@/lib/funnel";

export type { FunnelStatus, RateUnit } from "@/lib/funnel";
export {
  controlLimits,
  funnelStatus,
  limitCurve,
  pooledRate,
  Z_95,
  Z_998,
} from "@/lib/funnel";

export type RankedUnit = RateUnit & {
  /** Raw rate as a proportion. */
  raw: number;
  /** Shrunk rate as a proportion. */
  shrunk: number;
  status: FunnelStatus;
  rankByCount: number;
  rankByRaw: number;
  rankByShrunk: number;
};

/** Beta-binomial posterior mean (k + α) / (n + α + β). */
export function shrunkRate(k: number, n: number, alpha: number, beta: number) {
  return (k + alpha) / (n + alpha + beta);
}

/**
 * 1-based descending ranks. Ties keep input order, matching the stable sort in
 * the paper figure script.
 */
export function rankDescending<T extends { id: string }>(
  items: readonly T[],
  value: (item: T) => number,
): Map<string, number> {
  const order = [...items].sort((a, b) => value(b) - value(a));
  return new Map(order.map((item, index) => [item.id, index + 1]));
}

export function rankUnits(
  units: readonly RateUnit[],
  prior: { alpha: number; beta: number },
): RankedUnit[] {
  const p0 = pooledRate(units);
  const enriched = units.map((unit) => ({
    ...unit,
    raw: unit.k / unit.n,
    shrunk: shrunkRate(unit.k, unit.n, prior.alpha, prior.beta),
    status: funnelStatus(unit, p0),
  }));
  const byCount = rankDescending(enriched, (unit) => unit.k);
  const byRaw = rankDescending(enriched, (unit) => unit.raw);
  const byShrunk = rankDescending(enriched, (unit) => unit.shrunk);
  return enriched.map((unit) => ({
    ...unit,
    rankByCount: byCount.get(unit.id) ?? 0,
    rankByRaw: byRaw.get(unit.id) ?? 0,
    rankByShrunk: byShrunk.get(unit.id) ?? 0,
  }));
}
