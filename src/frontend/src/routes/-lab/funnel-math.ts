// Funnel plot and empirical-Bayes helpers for the M2 concept page. The formulas
// follow the research paper (section M2) and its figure script, so the page
// reproduces the paper figures from the same synthetic fixture.

/** z for the two-sided 95% limit. */
export const Z_95 = 1.96;
/** z for the two-sided 99.8% limit. */
export const Z_998 = 3.09;

export type RateUnit = { id: string; n: number; k: number };

export type FunnelStatus = "above998" | "above95" | "within" | "below95";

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

/** Pooled proportion: all flags divided by all contracts. */
export function pooledRate(units: readonly RateUnit[]): number {
  const totalN = units.reduce((sum, unit) => sum + unit.n, 0);
  if (totalN === 0) return 0;
  return units.reduce((sum, unit) => sum + unit.k, 0) / totalN;
}

/**
 * Normal approximation to the binomial: p0 ± z·sqrt(p0(1−p0)/n). The lower
 * limit is not clamped; callers clamp when drawing.
 */
export function controlLimits(p0: number, n: number, z: number) {
  const half = z * Math.sqrt((p0 * (1 - p0)) / n);
  return { lower: p0 - half, upper: p0 + half };
}

/** Beta-binomial posterior mean (k + α) / (n + α + β). */
export function shrunkRate(k: number, n: number, alpha: number, beta: number) {
  return (k + alpha) / (n + alpha + beta);
}

export function funnelStatus(unit: RateUnit, p0: number): FunnelStatus {
  const raw = unit.k / unit.n;
  if (raw > controlLimits(p0, unit.n, Z_998).upper) return "above998";
  if (raw > controlLimits(p0, unit.n, Z_95).upper) return "above95";
  if (raw < controlLimits(p0, unit.n, Z_95).lower) return "below95";
  return "within";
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

/**
 * Points of one control-limit curve on a log-spaced n grid, as [n, rate per
 * 1,000] pairs clamped to [0, maxPerThousand].
 */
export function limitCurve(
  p0: number,
  z: number,
  side: "upper" | "lower",
  nMin: number,
  nMax: number,
  maxPerThousand: number,
  steps = 120,
): Array<[number, number]> {
  const logMin = Math.log10(nMin);
  const logMax = Math.log10(nMax);
  return Array.from({ length: steps + 1 }, (_, step) => {
    const n = 10 ** (logMin + ((logMax - logMin) * step) / steps);
    const limit = controlLimits(p0, n, z)[side] * 1000;
    return [n, Math.min(Math.max(limit, 0), maxPerThousand)];
  });
}
